package repository

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/glebarez/sqlite" // registers the "sqlite" database/sql driver (pure Go)
	"golang.org/x/crypto/bcrypt"
	"visha/config"
	"visha/models"
)

// Open opens the SQLite database file and runs the schema migration.
// SQLite is the primary (OLTP) store; analytical queries run against a
// separate DuckDB replica produced by scripts/sync-analytics.py.
func Open(cfg *config.Config) (*sql.DB, error) {
	db, err := sql.Open("sqlite", cfg.DBPath+"?_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	if err := migrate(db); err != nil {
		db.Close()
		return nil, err
	}
	seedAdmin(db, cfg)
	return db, nil
}

func migrate(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id BIGINT PRIMARY KEY,
			name VARCHAR NOT NULL UNIQUE,
			display_name VARCHAR NOT NULL DEFAULT '',
			password_hash VARCHAR NOT NULL,
			role VARCHAR NOT NULL DEFAULT 'user',
			icon_path VARCHAR NOT NULL DEFAULT '',
			created_at TIMESTAMP NOT NULL,
			updated_at TIMESTAMP NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS api_keys (
			id BIGINT PRIMARY KEY,
			user_id BIGINT NOT NULL,
			name VARCHAR NOT NULL,
			key_hash VARCHAR NOT NULL UNIQUE,
			enabled INTEGER NOT NULL DEFAULT 1,
			created_at TIMESTAMP NOT NULL,
			last_used_at TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS tickets (
			id BIGINT PRIMARY KEY,
			title VARCHAR NOT NULL,
			customer VARCHAR NOT NULL DEFAULT '',
			source VARCHAR NOT NULL DEFAULT '',
			status VARCHAR NOT NULL,
			priority VARCHAR NOT NULL,
			deadline VARCHAR NOT NULL DEFAULT '',
			assignee_id BIGINT,
			creator_id BIGINT NOT NULL,
			description VARCHAR,
			tags VARCHAR NOT NULL DEFAULT '',
			template_id BIGINT,
			template_ver BIGINT NOT NULL DEFAULT 0,
			created_at TIMESTAMP NOT NULL,
			updated_at TIMESTAMP NOT NULL,
			closed_at TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS ticket_histories (
			id BIGINT PRIMARY KEY,
			ticket_id BIGINT NOT NULL,
			title VARCHAR NOT NULL,
			customer VARCHAR NOT NULL DEFAULT '',
			source VARCHAR NOT NULL DEFAULT '',
			status VARCHAR NOT NULL,
			priority VARCHAR NOT NULL,
			deadline VARCHAR NOT NULL DEFAULT '',
			assignee_id BIGINT,
			description VARCHAR,
			tags VARCHAR NOT NULL DEFAULT '',
			stakeholder_ids VARCHAR NOT NULL DEFAULT '',
			editor_id BIGINT NOT NULL,
			created_at TIMESTAMP NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS ticket_comments (
			id BIGINT PRIMARY KEY,
			ticket_id BIGINT NOT NULL,
			author_id BIGINT NOT NULL,
			body VARCHAR NOT NULL,
			created_at TIMESTAMP NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS ticket_timers (
			id BIGINT PRIMARY KEY,
			ticket_id BIGINT NOT NULL,
			assignee_id BIGINT NOT NULL,
			start_at TIMESTAMP NOT NULL,
			end_at TIMESTAMP,
			note VARCHAR NOT NULL DEFAULT ''
		)`,
		`CREATE TABLE IF NOT EXISTS ticket_stakeholders (
			ticket_id BIGINT NOT NULL,
			user_id BIGINT NOT NULL,
			PRIMARY KEY (ticket_id, user_id)
		)`,
		`CREATE TABLE IF NOT EXISTS knowledge_articles (
			id BIGINT PRIMARY KEY,
			title VARCHAR NOT NULL,
			body VARCHAR,
			tags VARCHAR NOT NULL DEFAULT '',
			author_id BIGINT NOT NULL,
			created_at TIMESTAMP NOT NULL,
			updated_at TIMESTAMP NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS ticket_templates (
			id BIGINT PRIMARY KEY,
			name VARCHAR NOT NULL,
			title VARCHAR NOT NULL DEFAULT '',
			body VARCHAR,
			tags VARCHAR NOT NULL DEFAULT '',
			version BIGINT NOT NULL DEFAULT 1,
			created_at TIMESTAMP NOT NULL,
			updated_at TIMESTAMP NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS template_versions (
			id BIGINT PRIMARY KEY,
			template_id BIGINT NOT NULL,
			version BIGINT NOT NULL,
			name VARCHAR NOT NULL,
			title VARCHAR NOT NULL DEFAULT '',
			body VARCHAR,
			tags VARCHAR NOT NULL DEFAULT '',
			created_at TIMESTAMP NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_tickets_status ON tickets (status)`,
		`CREATE INDEX IF NOT EXISTS idx_tickets_assignee ON tickets (assignee_id)`,
		`CREATE INDEX IF NOT EXISTS idx_comments_ticket ON ticket_comments (ticket_id)`,
		`CREATE INDEX IF NOT EXISTS idx_timers_ticket ON ticket_timers (ticket_id)`,
		`CREATE INDEX IF NOT EXISTS idx_histories_ticket ON ticket_histories (ticket_id)`,
		`CREATE INDEX IF NOT EXISTS idx_api_keys_user ON api_keys (user_id)`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return fmt.Errorf("migrate: %w (%s)", err, firstLine(s))
		}
	}
	return nil
}

func firstLine(s string) string {
	for i, r := range s {
		if r == '\n' {
			return s[:i]
		}
	}
	return s
}

func seedAdmin(db *sql.DB, cfg *config.Config) {
	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM users").Scan(&n); err != nil || n > 0 {
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(cfg.AdminPassword), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("hash admin password failed: %v", err)
	}
	now := time.Now().UTC()
	if _, err := db.Exec(
		`INSERT INTO users (id, name, display_name, password_hash, role, icon_path, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, '', ?, ?)`,
		1, cfg.AdminName, "管理者", string(hash), models.RoleAdmin, now, now,
	); err != nil {
		log.Fatalf("create admin failed: %v", err)
	}
	log.Printf("[INFO] created initial admin user '%s' (password from ADMIN_PASSWORD, default: admin123). CHANGE IT!", cfg.AdminName)
}

// nextID returns the next id for a table (single-writer app: MAX+1).
func nextID(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, table string) (uint, error) {
	var max sql.NullInt64
	if err := q.QueryRowContext(ctx, fmt.Sprintf("SELECT COALESCE(MAX(id), 0) FROM %s", table)).Scan(&max); err != nil {
		return 0, err
	}
	return uint(max.Int64) + 1, nil
}
