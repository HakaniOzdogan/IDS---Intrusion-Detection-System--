package storage

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Hakan/go-ids/internal/core"
)

// Save persists a single Event. Implements core.Storer.
func (s *Store) Save(e core.Event) error {
	return s.SaveBatch([]core.Event{e})
}

// SaveBatch persists many Events in one transaction — the batch-insert path
// md/09-STORAGE.md asks for, since committing once per event is the
// classic throughput bottleneck under high event volume.
func (s *Store) SaveBatch(events []core.Event) error {
	if len(events) == 0 {
		return nil
	}

	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("storage: begin tx: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck // no-op if Commit already succeeded

	stmt, err := tx.Prepare(`
		INSERT INTO events (id, timestamp, source, type, severity, source_ip, dest_ip, metadata)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			timestamp=excluded.timestamp, source=excluded.source, type=excluded.type,
			severity=excluded.severity, source_ip=excluded.source_ip, dest_ip=excluded.dest_ip,
			metadata=excluded.metadata
	`)
	if err != nil {
		return fmt.Errorf("storage: prepare event insert: %w", err)
	}
	defer stmt.Close()

	for _, e := range events {
		meta, err := json.Marshal(e.Metadata)
		if err != nil {
			return fmt.Errorf("storage: marshaling metadata for event %q: %w", e.ID, err)
		}
		if _, err := stmt.Exec(e.ID, e.Timestamp.UnixNano(), string(e.Source), e.Type, string(e.Severity), e.SourceIP, e.DestIP, string(meta)); err != nil {
			return fmt.Errorf("storage: inserting event %q: %w", e.ID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("storage: commit event batch: %w", err)
	}
	return nil
}

// Query returns Events matching filter, newest first, honoring
// filter.Limit/Offset for pagination. Implements core.Storer.
func (s *Store) Query(filter core.EventFilter) ([]core.Event, error) {
	var where []string
	var args []any

	if filter.Source != "" {
		where = append(where, "source = ?")
		args = append(args, string(filter.Source))
	}
	if filter.Type != "" {
		where = append(where, "type = ?")
		args = append(args, filter.Type)
	}
	if filter.Severity != "" {
		where = append(where, "severity = ?")
		args = append(args, string(filter.Severity))
	}
	if filter.SourceIP != "" {
		where = append(where, "source_ip = ?")
		args = append(args, filter.SourceIP)
	}
	if !filter.From.IsZero() {
		where = append(where, "timestamp >= ?")
		args = append(args, filter.From.UnixNano())
	}
	if !filter.To.IsZero() {
		where = append(where, "timestamp <= ?")
		args = append(args, filter.To.UnixNano())
	}

	query := "SELECT id, timestamp, source, type, severity, source_ip, dest_ip, metadata FROM events"
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}
	query += " ORDER BY timestamp DESC"
	if filter.Limit > 0 {
		query += " LIMIT ?"
		args = append(args, filter.Limit)
		if filter.Offset > 0 {
			query += " OFFSET ?"
			args = append(args, filter.Offset)
		}
	}

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("storage: querying events: %w", err)
	}
	defer rows.Close()

	var out []core.Event
	for rows.Next() {
		e, err := scanEvent(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanEvent(row rowScanner) (core.Event, error) {
	var (
		e        core.Event
		ts       int64
		source   string
		severity string
		metaBlob string
		sourceIP sql.NullString
		destIP   sql.NullString
	)
	if err := row.Scan(&e.ID, &ts, &source, &e.Type, &severity, &sourceIP, &destIP, &metaBlob); err != nil {
		return core.Event{}, fmt.Errorf("storage: scanning event row: %w", err)
	}

	e.Timestamp = unixNanoToTime(ts)
	e.Source = core.Source(source)
	e.Severity = core.Severity(severity)
	e.SourceIP = sourceIP.String
	e.DestIP = destIP.String
	if metaBlob != "" && metaBlob != "null" {
		if err := json.Unmarshal([]byte(metaBlob), &e.Metadata); err != nil {
			return core.Event{}, fmt.Errorf("storage: unmarshaling metadata for event %q: %w", e.ID, err)
		}
	}
	return e, nil
}
