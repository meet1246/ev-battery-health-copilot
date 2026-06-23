// Package storage persists saved analysis reports in SQLite using the pure-Go
// modernc.org/sqlite driver (no CGO required).
package storage

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// Repository provides CRUD access to saved reports.
type Repository struct {
	db *sql.DB
}

// Open opens (or creates) the SQLite database at path, ensures the schema
// exists, and returns a Repository. It creates the parent directory if needed.
// Callers should fail gracefully (not crash) if this returns an error.
func Open(path string) (*Repository, error) {
	if path == "" {
		return nil, fmt.Errorf("database path is empty")
	}

	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("could not create database directory %q: %w", dir, err)
		}
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("could not open database: %w", err)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("could not connect to database: %w", err)
	}
	if err := migrate(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("could not initialize schema: %w", err)
	}

	return &Repository{db: db}, nil
}

// Close releases the database connection. Safe to call on a nil Repository.
func (r *Repository) Close() error {
	if r == nil || r.db == nil {
		return nil
	}
	return r.db.Close()
}
