package sqlite

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(dbPath string) (*Repository, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	repo := &Repository{db: db}
	if err = repo.createTables(); err != nil {
		return nil, err
	}

	return repo, nil
}

func (r *Repository) createTables() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS ovens (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			temperature REAL DEFAULT 20.0,
			target_temp REAL DEFAULT 0.0,
			mode TEXT DEFAULT 'standby',
			remaining_time INTEGER DEFAULT 0,
			is_running BOOLEAN DEFAULT FALSE,
			error_message TEXT DEFAULT '',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			last_updated DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS logs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			timestamp DATETIME DEFAULT CURRENT_TIMESTAMP,
			level TEXT NOT NULL,
			event TEXT NOT NULL,
			message TEXT NOT NULL
		)`,
	}

	for _, query := range queries {
		if _, err := r.db.Exec(query); err != nil {
			return fmt.Errorf("failed to create table: %w", err)
		}
	}
	return nil
}

func (r *Repository) Close() error {
	return r.db.Close()
}
