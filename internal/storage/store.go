// Package storage persists core.Events and core.Alerts to an embedded
// SQLite database (via the pure-Go modernc.org/sqlite driver — no cgo, so
// the whole project keeps building everywhere without a C toolchain).
package storage

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// Store wraps a SQLite connection with the events/alerts schema this
// package expects.
type Store struct {
	db *sql.DB
}

const schema = `
CREATE TABLE IF NOT EXISTS events (
	id         TEXT PRIMARY KEY,
	timestamp  INTEGER NOT NULL,
	source     TEXT NOT NULL,
	type       TEXT NOT NULL,
	severity   TEXT NOT NULL,
	source_ip  TEXT,
	dest_ip    TEXT,
	metadata   TEXT
);
CREATE INDEX IF NOT EXISTS idx_events_timestamp ON events(timestamp);
CREATE INDEX IF NOT EXISTS idx_events_source_ip ON events(source_ip);

CREATE TABLE IF NOT EXISTS alerts (
	id             TEXT PRIMARY KEY,
	timestamp      INTEGER NOT NULL,
	title          TEXT NOT NULL,
	description    TEXT,
	severity       TEXT NOT NULL,
	score          REAL,
	source_ip      TEXT,
	category       TEXT,
	rule_id        TEXT,
	correlation_id TEXT,
	event_ids      TEXT
);
CREATE INDEX IF NOT EXISTS idx_alerts_timestamp ON alerts(timestamp);
CREATE INDEX IF NOT EXISTS idx_alerts_source_ip ON alerts(source_ip);
`

// Open opens (creating if necessary) a SQLite database at path, in WAL mode
// (so readers never block on a writer, and a crash mid-write can't corrupt
// already-committed data — see md/09-STORAGE.md's "veri kaybı yok" gate),
// and ensures the schema exists.
func Open(path string) (*Store, error) {
	if dir := filepath.Dir(path); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("storage: creating directory %q: %w", dir, err)
		}
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("storage: opening %q: %w", path, err)
	}

	if _, err := db.Exec(`PRAGMA journal_mode=WAL;`); err != nil {
		db.Close()
		return nil, fmt.Errorf("storage: enabling WAL: %w", err)
	}
	if _, err := db.Exec(`PRAGMA foreign_keys=ON;`); err != nil {
		db.Close()
		return nil, fmt.Errorf("storage: enabling foreign keys: %w", err)
	}
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("storage: creating schema: %w", err)
	}

	return &Store{db: db}, nil
}

// Ping checks the database connection is alive — used to back a /readyz
// check without idsd needing to know anything about SQLite itself.
func (s *Store) Ping() error {
	return s.db.Ping()
}

// Close releases the underlying database connection.
func (s *Store) Close() error {
	return s.db.Close()
}
