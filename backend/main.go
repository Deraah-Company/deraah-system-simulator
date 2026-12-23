package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type config struct {
	port          string
	databaseURL   string
	uploadDir     string
	staticDir     string
	adminUsername string
	adminPassword string
	cookieSecure  bool
	sessionTTL    time.Duration
}

func loadConfig() config {
	ttlHours, err := strconv.Atoi(envOr("SESSION_TTL_HOURS", "168"))
	if err != nil || ttlHours <= 0 {
		ttlHours = 168
	}
	return config{
		port:          envOr("PORT", "8080"),
		databaseURL:   envOr("DATABASE_URL", "postgres://academy:academy@localhost:5432/academy?sslmode=disable"),
		uploadDir:     envOr("UPLOAD_DIR", "/app/data/uploads"),
		staticDir:     envOr("STATIC_DIR", "/app/frontend/dist"),
		adminUsername: os.Getenv("ADMIN_USERNAME"),
		adminPassword: os.Getenv("ADMIN_PASSWORD"),
		cookieSecure:  strings.EqualFold(os.Getenv("COOKIE_SECURE"), "true"),
		sessionTTL:    time.Duration(ttlHours) * time.Hour,
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	cfg := loadConfig()
	ctx := context.Background()

	if err := os.MkdirAll(cfg.uploadDir, 0o755); err != nil {
		log.Fatalf("create upload dir %s: %v", cfg.uploadDir, err)
	}

	pool, err := connectDB(ctx, cfg.databaseURL)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	defer pool.Close()

	if err := migrate(ctx, pool); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	if err := seedAdmin(ctx, pool, cfg); err != nil {
		log.Fatalf("seed admin: %v", err)
	}
	if err := seedTopics(ctx, pool, cfg.uploadDir); err != nil {
		log.Fatalf("seed topics: %v", err)
	}

	app := &application{cfg: cfg, db: pool}

	mux := http.NewServeMux()
	app.routes(mux)
	mux.Handle("/", app.staticHandler())

	server := &http.Server{
		Addr:              ":" + cfg.port,
		Handler:           logRequests(mux),
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Printf("academy simulator listening on :%s (uploads: %s)", cfg.port, cfg.uploadDir)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server: %v", err)
	}
}

// staticHandler serves the built React app with SPA fallback.
// API routes are registered before this handler and never fall back.
func (a *application) staticHandler() http.Handler {
	fileServer := http.FileServer(http.Dir(a.cfg.staticDir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		path := filepath.Join(a.cfg.staticDir, filepath.Clean("/"+r.URL.Path))
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			fileServer.ServeHTTP(w, r)
			return
		}
		index := filepath.Join(a.cfg.staticDir, "index.html")
		if _, err := os.Stat(index); err != nil {
			writeError(w, http.StatusNotFound, "frontend not built")
			return
		}
		http.ServeFile(w, r, index)
	})
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start).Round(time.Millisecond))
	})
}
