package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func connectDB(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}
	// Postgres may still be starting when the app container boots.
	deadline := time.Now().Add(60 * time.Second)
	for {
		pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		err = pool.Ping(pingCtx)
		cancel()
		if err == nil {
			return pool, nil
		}
		if time.Now().After(deadline) {
			pool.Close()
			return nil, fmt.Errorf("database not reachable after 60s: %w", err)
		}
		log.Printf("waiting for database: %v", err)
		time.Sleep(2 * time.Second)
	}
}

const schemaSQL = `
CREATE TABLE IF NOT EXISTS users (
	id            BIGSERIAL PRIMARY KEY,
	username      TEXT NOT NULL UNIQUE,
	password_hash TEXT NOT NULL,
	role          TEXT NOT NULL DEFAULT 'trainee' CHECK (role IN ('admin', 'trainee')),
	created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS sessions (
	token_hash TEXT PRIMARY KEY,
	user_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	expires_at TIMESTAMPTZ NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_sessions_user ON sessions(user_id);

CREATE TABLE IF NOT EXISTS topics (
	id           BIGSERIAL PRIMARY KEY,
	slug         TEXT NOT NULL UNIQUE,
	title        TEXT NOT NULL,
	description  TEXT NOT NULL DEFAULT '',
	sort_order   INTEGER NOT NULL DEFAULT 0,
	is_published BOOLEAN NOT NULL DEFAULT false,
	created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
	updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- One row per simulator step inside a topic.
-- target describes what the simulator highlights/clicks for this step
-- (element id, coordinates, expected value, ...); its exact shape is
-- defined when the real simulator component is built.
CREATE TABLE IF NOT EXISTS steps (
	id             BIGSERIAL PRIMARY KEY,
	topic_id       BIGINT NOT NULL REFERENCES topics(id) ON DELETE CASCADE,
	sort_order     INTEGER NOT NULL,
	title          TEXT NOT NULL DEFAULT '',
	instruction    TEXT NOT NULL DEFAULT '',
	narration_text TEXT NOT NULL DEFAULT '',
	audio_file_id  BIGINT,
	image_file_id  BIGINT,
	target         JSONB NOT NULL DEFAULT '{}'::jsonb,
	created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
	UNIQUE (topic_id, sort_order)
);

-- Uploaded narration audio / screenshots, stored on local filesystem
-- under UPLOAD_DIR (/app/data/uploads). stored_name is relative to it.
CREATE TABLE IF NOT EXISTS files (
	id            BIGSERIAL PRIMARY KEY,
	topic_id      BIGINT REFERENCES topics(id) ON DELETE SET NULL,
	step_id       BIGINT REFERENCES steps(id) ON DELETE SET NULL,
	kind          TEXT NOT NULL CHECK (kind IN ('audio', 'image')),
	original_name TEXT NOT NULL,
	stored_name   TEXT NOT NULL UNIQUE,
	mime_type     TEXT NOT NULL DEFAULT 'application/octet-stream',
	size_bytes    BIGINT NOT NULL DEFAULT 0,
	uploaded_by   BIGINT REFERENCES users(id) ON DELETE SET NULL,
	created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE steps
	ADD CONSTRAINT steps_audio_file_fk
	FOREIGN KEY (audio_file_id) REFERENCES files(id) ON DELETE SET NULL;
ALTER TABLE steps
	ADD CONSTRAINT steps_image_file_fk
	FOREIGN KEY (image_file_id) REFERENCES files(id) ON DELETE SET NULL;

-- Trainee progress per topic: watched the demo, finished the practice,
-- plus attempt/error counters reported by the simulator.
CREATE TABLE IF NOT EXISTS progress (
	user_id            BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	topic_id           BIGINT NOT NULL REFERENCES topics(id) ON DELETE CASCADE,
	watched_demo       BOOLEAN NOT NULL DEFAULT false,
	completed_practice BOOLEAN NOT NULL DEFAULT false,
	attempts           INTEGER NOT NULL DEFAULT 0,
	errors             INTEGER NOT NULL DEFAULT 0,
	last_step          INTEGER NOT NULL DEFAULT 0,
	updated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
	PRIMARY KEY (user_id, topic_id)
);
`

func migrate(ctx context.Context, pool *pgxpool.Pool) error {
	// The two ALTER TABLE statements fail on re-run once the constraints
	// exist, so run the schema in a way that tolerates that: check first.
	var constraintsExist bool
	err := pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM pg_constraint WHERE conname = 'steps_audio_file_fk'
		)`).Scan(&constraintsExist)
	if err != nil {
		return err
	}
	if !constraintsExist {
		if _, err := pool.Exec(ctx, schemaSQL); err != nil {
			return err
		}
	}
	// Guarded additions for databases created by earlier builds.
	_, err = pool.Exec(ctx, `
		ALTER TABLE topics ADD COLUMN IF NOT EXISTS group_name TEXT NOT NULL DEFAULT '';
		ALTER TABLE topics ADD COLUMN IF NOT EXISTS icon TEXT NOT NULL DEFAULT '';`)
	return err
}

func seedAdmin(ctx context.Context, pool *pgxpool.Pool, cfg config) error {
	if cfg.adminUsername == "" || cfg.adminPassword == "" {
		var count int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM users WHERE role = 'admin'`).Scan(&count); err != nil {
			return err
		}
		if count == 0 {
			log.Printf("WARNING: ADMIN_USERNAME/ADMIN_PASSWORD not set and no admin exists; nobody can log in")
		}
		return nil
	}
	hash, err := hashPassword(cfg.adminPassword)
	if err != nil {
		return err
	}
	tag, err := pool.Exec(ctx, `
		INSERT INTO users (username, password_hash, role)
		VALUES ($1, $2, 'admin')
		ON CONFLICT (username) DO NOTHING`, cfg.adminUsername, hash)
	if err != nil {
		return err
	}
	if tag.RowsAffected() > 0 {
		log.Printf("created admin user %q from environment", cfg.adminUsername)
	}
	return nil
}
