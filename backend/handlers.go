package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type application struct {
	cfg config
	db  *pgxpool.Pool
}

func (a *application) routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/health", a.handleHealth)

	mux.HandleFunc("POST /api/auth/login", a.handleLogin)
	mux.HandleFunc("POST /api/auth/logout", a.requireAuth(a.handleLogout))
	mux.HandleFunc("GET /api/auth/me", a.requireAuth(a.handleMe))

	mux.HandleFunc("GET /api/topics", a.requireAuth(a.handleListTopics))
	mux.HandleFunc("GET /api/topics/{id}", a.requireAuth(a.handleGetTopic))
	mux.HandleFunc("PATCH /api/topics/{id}/progress", a.requireAuth(a.handleUpdateProgress))

	// Admin: content management + uploads.
	mux.HandleFunc("POST /api/topics", a.requireAdmin(a.handleCreateTopic))
	mux.HandleFunc("PUT /api/topics/{id}", a.requireAdmin(a.handleUpdateTopic))
	mux.HandleFunc("POST /api/topics/{id}/steps", a.requireAdmin(a.handleCreateStep))
	mux.HandleFunc("POST /api/topics/{id}/uploads", a.requireAdmin(a.handleUpload))
	mux.HandleFunc("GET /api/files/{id}", a.requireAuth(a.handleServeFile))
}

// --- JSON helpers ---

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func readJSON(r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

func pathID(r *http.Request) (int64, error) {
	return strconv.ParseInt(r.PathValue("id"), 10, 64)
}

// --- Health ---

func (a *application) handleHealth(w http.ResponseWriter, r *http.Request) {
	if err := a.db.Ping(r.Context()); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "db unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// --- Auth ---

func (a *application) handleLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := readJSON(r, &body); err != nil || body.Username == "" || body.Password == "" {
		writeError(w, http.StatusBadRequest, "username and password are required")
		return
	}
	var u user
	var passwordHash string
	err := a.db.QueryRow(r.Context(),
		`SELECT id, username, role, password_hash FROM users WHERE username = $1`,
		body.Username).Scan(&u.ID, &u.Username, &u.Role, &passwordHash)
	if err != nil || !verifyPassword(body.Password, passwordHash) {
		writeError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}
	token, tokenHash, err := newSessionToken()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create session")
		return
	}
	_, err = a.db.Exec(r.Context(),
		`INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)`,
		tokenHash, u.ID, time.Now().Add(a.cfg.sessionTTL))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create session")
		return
	}
	a.setSessionCookie(w, token)
	writeJSON(w, http.StatusOK, u)
}

func (a *application) handleLogout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookieName); err == nil {
		_, _ = a.db.Exec(r.Context(), `DELETE FROM sessions WHERE token_hash = $1`, hashToken(cookie.Value))
	}
	a.clearSessionCookie(w)
	writeJSON(w, http.StatusOK, map[string]string{"status": "logged out"})
}

func (a *application) handleMe(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, userFromContext(r.Context()))
}

// --- Topics & progress ---

type progress struct {
	WatchedDemo       bool      `json:"watchedDemo"`
	CompletedPractice bool      `json:"completedPractice"`
	Attempts          int       `json:"attempts"`
	Errors            int       `json:"errors"`
	LastStep          int       `json:"lastStep"`
	UpdatedAt         time.Time `json:"updatedAt,omitempty"`
}

type topic struct {
	ID          int64     `json:"id"`
	Slug        string    `json:"slug"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Group       string    `json:"group"`
	Icon        string    `json:"icon"`
	SortOrder   int       `json:"sortOrder"`
	IsPublished bool      `json:"isPublished"`
	StepCount   int       `json:"stepCount"`
	Progress    *progress `json:"progress"`
}

type step struct {
	ID            int64           `json:"id"`
	TopicID       int64           `json:"topicId"`
	SortOrder     int             `json:"sortOrder"`
	Title         string          `json:"title"`
	Instruction   string          `json:"instruction"`
	NarrationText string          `json:"narrationText"`
	AudioFileID   *int64          `json:"audioFileId"`
	ImageFileID   *int64          `json:"imageFileId"`
	Target        json.RawMessage `json:"target"`
}

const topicSelect = `
	SELECT t.id, t.slug, t.title, t.description, t.group_name, t.icon, t.sort_order, t.is_published,
	       (SELECT count(*) FROM steps s WHERE s.topic_id = t.id),
	       p.watched_demo, p.completed_practice, p.attempts, p.errors, p.last_step, p.updated_at
	FROM topics t
	LEFT JOIN progress p ON p.topic_id = t.id AND p.user_id = $1`

func scanTopic(row pgx.Row) (*topic, error) {
	var t topic
	var watched, completed *bool
	var attempts, errs, lastStep *int
	var updatedAt *time.Time
	err := row.Scan(&t.ID, &t.Slug, &t.Title, &t.Description, &t.Group, &t.Icon, &t.SortOrder, &t.IsPublished,
		&t.StepCount, &watched, &completed, &attempts, &errs, &lastStep, &updatedAt)
	if err != nil {
		return nil, err
	}
	if watched != nil {
		t.Progress = &progress{
			WatchedDemo:       *watched,
			CompletedPractice: *completed,
			Attempts:          *attempts,
			Errors:            *errs,
			LastStep:          *lastStep,
			UpdatedAt:         *updatedAt,
		}
	}
	return &t, nil
}

func (a *application) handleListTopics(w http.ResponseWriter, r *http.Request) {
	u := userFromContext(r.Context())
	rows, err := a.db.Query(r.Context(),
		topicSelect+` WHERE t.is_published OR $2 = 'admin' ORDER BY t.sort_order, t.id`,
		u.ID, u.Role)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load topics")
		return
	}
	defer rows.Close()
	topics := []topic{}
	for rows.Next() {
		t, err := scanTopic(rows)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not load topics")
			return
		}
		topics = append(topics, *t)
	}
	writeJSON(w, http.StatusOK, topics)
}

func (a *application) handleGetTopic(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid topic id")
		return
	}
	u := userFromContext(r.Context())
	t, err := scanTopic(a.db.QueryRow(r.Context(),
		topicSelect+` WHERE t.id = $2 AND (t.is_published OR $3 = 'admin')`,
		u.ID, id, u.Role))
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "topic not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load topic")
		return
	}

	rows, err := a.db.Query(r.Context(), `
		SELECT id, topic_id, sort_order, title, instruction, narration_text,
		       audio_file_id, image_file_id, target
		FROM steps WHERE topic_id = $1 ORDER BY sort_order`, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load steps")
		return
	}
	defer rows.Close()
	steps := []step{}
	for rows.Next() {
		var s step
		if err := rows.Scan(&s.ID, &s.TopicID, &s.SortOrder, &s.Title, &s.Instruction,
			&s.NarrationText, &s.AudioFileID, &s.ImageFileID, &s.Target); err != nil {
			writeError(w, http.StatusInternalServerError, "could not load steps")
			return
		}
		steps = append(steps, s)
	}
	writeJSON(w, http.StatusOK, map[string]any{"topic": t, "steps": steps})
}

// handleUpdateProgress merges a partial progress report from the simulator.
// attempts/errors are sent as deltas (attemptsDelta/errorsDelta) so repeated
// reports accumulate instead of overwriting each other.
func (a *application) handleUpdateProgress(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid topic id")
		return
	}
	var body struct {
		WatchedDemo       *bool `json:"watchedDemo"`
		CompletedPractice *bool `json:"completedPractice"`
		AttemptsDelta     int   `json:"attemptsDelta"`
		ErrorsDelta       int   `json:"errorsDelta"`
		LastStep          *int  `json:"lastStep"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if body.AttemptsDelta < 0 || body.ErrorsDelta < 0 || (body.LastStep != nil && *body.LastStep < 0) {
		writeError(w, http.StatusBadRequest, "deltas and lastStep must be >= 0")
		return
	}
	u := userFromContext(r.Context())

	var exists bool
	if err := a.db.QueryRow(r.Context(),
		`SELECT EXISTS (SELECT 1 FROM topics WHERE id = $1 AND (is_published OR $2 = 'admin'))`,
		id, u.Role).Scan(&exists); err != nil || !exists {
		writeError(w, http.StatusNotFound, "topic not found")
		return
	}

	var p progress
	err = a.db.QueryRow(r.Context(), `
		INSERT INTO progress (user_id, topic_id, watched_demo, completed_practice, attempts, errors, last_step)
		VALUES ($1, $2, COALESCE($3, false), COALESCE($4, false), $5, $6, COALESCE($7, 0))
		ON CONFLICT (user_id, topic_id) DO UPDATE SET
			watched_demo       = progress.watched_demo OR COALESCE($3, false),
			completed_practice = progress.completed_practice OR COALESCE($4, false),
			attempts           = progress.attempts + $5,
			errors             = progress.errors + $6,
			last_step          = COALESCE($7, progress.last_step),
			updated_at         = now()
		RETURNING watched_demo, completed_practice, attempts, errors, last_step, updated_at`,
		u.ID, id, body.WatchedDemo, body.CompletedPractice,
		body.AttemptsDelta, body.ErrorsDelta, body.LastStep,
	).Scan(&p.WatchedDemo, &p.CompletedPractice, &p.Attempts, &p.Errors, &p.LastStep, &p.UpdatedAt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not save progress")
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// --- Admin: topics & steps ---

type topicInput struct {
	Slug        string `json:"slug"`
	Title       string `json:"title"`
	Description string `json:"description"`
	SortOrder   int    `json:"sortOrder"`
	IsPublished bool   `json:"isPublished"`
}

func (a *application) handleCreateTopic(w http.ResponseWriter, r *http.Request) {
	var in topicInput
	if err := readJSON(r, &in); err != nil || in.Slug == "" || in.Title == "" {
		writeError(w, http.StatusBadRequest, "slug and title are required")
		return
	}
	var id int64
	err := a.db.QueryRow(r.Context(), `
		INSERT INTO topics (slug, title, description, sort_order, is_published)
		VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		in.Slug, in.Title, in.Description, in.SortOrder, in.IsPublished).Scan(&id)
	if err != nil {
		writeError(w, http.StatusConflict, "could not create topic (slug may already exist)")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]int64{"id": id})
}

func (a *application) handleUpdateTopic(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid topic id")
		return
	}
	var in topicInput
	if err := readJSON(r, &in); err != nil || in.Title == "" {
		writeError(w, http.StatusBadRequest, "title is required")
		return
	}
	tag, err := a.db.Exec(r.Context(), `
		UPDATE topics SET title = $2, description = $3, sort_order = $4,
		                  is_published = $5, updated_at = now()
		WHERE id = $1`,
		id, in.Title, in.Description, in.SortOrder, in.IsPublished)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not update topic")
		return
	}
	if tag.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "topic not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

func (a *application) handleCreateStep(w http.ResponseWriter, r *http.Request) {
	topicID, err := pathID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid topic id")
		return
	}
	var in struct {
		SortOrder     int             `json:"sortOrder"`
		Title         string          `json:"title"`
		Instruction   string          `json:"instruction"`
		NarrationText string          `json:"narrationText"`
		Target        json.RawMessage `json:"target"`
	}
	if err := readJSON(r, &in); err != nil || in.SortOrder <= 0 {
		writeError(w, http.StatusBadRequest, "sortOrder (> 0) is required")
		return
	}
	if len(in.Target) == 0 {
		in.Target = json.RawMessage(`{}`)
	}
	var id int64
	err = a.db.QueryRow(r.Context(), `
		INSERT INTO steps (topic_id, sort_order, title, instruction, narration_text, target)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		topicID, in.SortOrder, in.Title, in.Instruction, in.NarrationText, in.Target).Scan(&id)
	if err != nil {
		writeError(w, http.StatusConflict, "could not create step (topic missing or sortOrder taken)")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]int64{"id": id})
}

// --- Uploads (narration audio / screenshots) ---

const maxUploadBytes = 50 << 20 // 50 MB

var allowedUploads = map[string]map[string]bool{
	"audio": {".mp3": true, ".wav": true, ".ogg": true, ".m4a": true},
	"image": {".png": true, ".jpg": true, ".jpeg": true, ".webp": true},
}

// POST /api/topics/{id}/uploads  (multipart: file, kind=audio|image, stepId optional)
// When stepId is given, the file is linked as that step's audio/image.
func (a *application) handleUpload(w http.ResponseWriter, r *http.Request) {
	topicID, err := pathID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid topic id")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes)
	if err := r.ParseMultipartForm(maxUploadBytes); err != nil {
		writeError(w, http.StatusBadRequest, "invalid multipart form or file too large (max 50MB)")
		return
	}
	kind := r.FormValue("kind")
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "file field is required")
		return
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if !allowedUploads[kind][ext] {
		writeError(w, http.StatusBadRequest, "kind must be audio|image with a matching file extension")
		return
	}

	var stepID *int64
	if raw := r.FormValue("stepId"); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid stepId")
			return
		}
		stepID = &parsed
	}

	random := make([]byte, 16)
	if _, err := rand.Read(random); err != nil {
		writeError(w, http.StatusInternalServerError, "could not store file")
		return
	}
	storedName := hex.EncodeToString(random) + ext
	diskPath := filepath.Join(a.cfg.uploadDir, storedName)
	out, err := os.Create(diskPath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not store file")
		return
	}
	size, copyErr := io.Copy(out, file)
	closeErr := out.Close()
	if copyErr != nil || closeErr != nil {
		_ = os.Remove(diskPath)
		writeError(w, http.StatusInternalServerError, "could not store file")
		return
	}

	mimeType := header.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	u := userFromContext(r.Context())
	var fileID int64
	err = a.db.QueryRow(r.Context(), `
		INSERT INTO files (topic_id, step_id, kind, original_name, stored_name, mime_type, size_bytes, uploaded_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`,
		topicID, stepID, kind, header.Filename, storedName, mimeType, size, u.ID).Scan(&fileID)
	if err != nil {
		_ = os.Remove(diskPath)
		writeError(w, http.StatusInternalServerError, "could not record file (topic/step may not exist)")
		return
	}

	if stepID != nil {
		column := "audio_file_id"
		if kind == "image" {
			column = "image_file_id"
		}
		// column comes from the fixed set above, never from user input.
		if _, err := a.db.Exec(r.Context(),
			`UPDATE steps SET `+column+` = $1 WHERE id = $2 AND topic_id = $3`,
			fileID, *stepID, topicID); err != nil {
			writeError(w, http.StatusInternalServerError, "file stored but could not link to step")
			return
		}
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"id": fileID, "kind": kind, "originalName": header.Filename, "sizeBytes": size,
		"url": "/api/files/" + strconv.FormatInt(fileID, 10),
	})
}

func (a *application) handleServeFile(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid file id")
		return
	}
	var storedName, mimeType, originalName string
	err = a.db.QueryRow(r.Context(),
		`SELECT stored_name, mime_type, original_name FROM files WHERE id = $1`, id).
		Scan(&storedName, &mimeType, &originalName)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "file not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load file")
		return
	}
	// storedName is server-generated (hex + extension); Base() is belt and braces.
	diskPath := filepath.Join(a.cfg.uploadDir, filepath.Base(storedName))
	w.Header().Set("Content-Type", mimeType)
	w.Header().Set("Content-Disposition", `inline; filename="`+filepath.Base(originalName)+`"`)
	http.ServeFile(w, r, diskPath)
}
