package storage

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Hakan/go-ids/internal/core"
)

// AlertFilter narrows AlertStore queries the same way core.EventFilter
// narrows event queries. There's no core.Storer-equivalent interface for
// Alerts yet (Faz 2 only defined one for Events), so this is local to the
// storage package for now.
type AlertFilter struct {
	Severity core.Severity
	SourceIP string
	RuleID   string
	From     sql.NullTime
	To       sql.NullTime
	Limit    int
	Offset   int
}

// SaveAlert persists a single Alert.
func (s *Store) SaveAlert(a core.Alert) error {
	return s.SaveAlertBatch([]core.Alert{a})
}

// SaveAlertBatch persists many Alerts in one transaction.
func (s *Store) SaveAlertBatch(alerts []core.Alert) error {
	if len(alerts) == 0 {
		return nil
	}

	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("storage: begin tx: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck

	stmt, err := tx.Prepare(`
		INSERT INTO alerts (id, timestamp, title, description, severity, score, source_ip, category, rule_id, correlation_id, event_ids)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			timestamp=excluded.timestamp, title=excluded.title, description=excluded.description,
			severity=excluded.severity, score=excluded.score, source_ip=excluded.source_ip,
			category=excluded.category, rule_id=excluded.rule_id,
			correlation_id=excluded.correlation_id, event_ids=excluded.event_ids
	`)
	if err != nil {
		return fmt.Errorf("storage: prepare alert insert: %w", err)
	}
	defer stmt.Close()

	for _, a := range alerts {
		eventIDs, err := json.Marshal(a.EventIDs)
		if err != nil {
			return fmt.Errorf("storage: marshaling event_ids for alert %q: %w", a.ID, err)
		}
		if _, err := stmt.Exec(a.ID, a.Timestamp.UnixNano(), a.Title, a.Description, string(a.Severity),
			a.Score, a.SourceIP, a.Category, a.RuleID, a.CorrelationID, string(eventIDs)); err != nil {
			return fmt.Errorf("storage: inserting alert %q: %w", a.ID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("storage: commit alert batch: %w", err)
	}
	return nil
}

// QueryAlerts returns Alerts matching filter, newest first.
func (s *Store) QueryAlerts(filter AlertFilter) ([]core.Alert, error) {
	var where []string
	var args []any

	if filter.Severity != "" {
		where = append(where, "severity = ?")
		args = append(args, string(filter.Severity))
	}
	if filter.SourceIP != "" {
		where = append(where, "source_ip = ?")
		args = append(args, filter.SourceIP)
	}
	if filter.RuleID != "" {
		where = append(where, "rule_id = ?")
		args = append(args, filter.RuleID)
	}
	if filter.From.Valid {
		where = append(where, "timestamp >= ?")
		args = append(args, filter.From.Time.UnixNano())
	}
	if filter.To.Valid {
		where = append(where, "timestamp <= ?")
		args = append(args, filter.To.Time.UnixNano())
	}

	query := "SELECT id, timestamp, title, description, severity, score, source_ip, category, rule_id, correlation_id, event_ids FROM alerts"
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
		return nil, fmt.Errorf("storage: querying alerts: %w", err)
	}
	defer rows.Close()

	var out []core.Alert
	for rows.Next() {
		a, err := scanAlert(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func scanAlert(row rowScanner) (core.Alert, error) {
	var (
		a             core.Alert
		ts            int64
		severity      string
		description   sql.NullString
		sourceIP      sql.NullString
		category      sql.NullString
		ruleID        sql.NullString
		correlationID sql.NullString
		eventIDsBlob  string
	)
	if err := row.Scan(&a.ID, &ts, &a.Title, &description, &severity, &a.Score,
		&sourceIP, &category, &ruleID, &correlationID, &eventIDsBlob); err != nil {
		return core.Alert{}, fmt.Errorf("storage: scanning alert row: %w", err)
	}

	a.Timestamp = unixNanoToTime(ts)
	a.Severity = core.Severity(severity)
	a.Description = description.String
	a.SourceIP = sourceIP.String
	a.Category = category.String
	a.RuleID = ruleID.String
	a.CorrelationID = correlationID.String
	if eventIDsBlob != "" {
		if err := json.Unmarshal([]byte(eventIDsBlob), &a.EventIDs); err != nil {
			return core.Alert{}, fmt.Errorf("storage: unmarshaling event_ids for alert %q: %w", a.ID, err)
		}
	}
	return a, nil
}
