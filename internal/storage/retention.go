package storage

import (
	"fmt"
	"time"
)

// DeleteEventsOlderThan removes every Event with a timestamp before cutoff,
// returning how many rows were deleted.
func (s *Store) DeleteEventsOlderThan(cutoff time.Time) (int64, error) {
	res, err := s.db.Exec(`DELETE FROM events WHERE timestamp < ?`, cutoff.UnixNano())
	if err != nil {
		return 0, fmt.Errorf("storage: deleting old events: %w", err)
	}
	return res.RowsAffected()
}

// DeleteAlertsOlderThan removes every Alert with a timestamp before cutoff,
// returning how many rows were deleted.
func (s *Store) DeleteAlertsOlderThan(cutoff time.Time) (int64, error) {
	res, err := s.db.Exec(`DELETE FROM alerts WHERE timestamp < ?`, cutoff.UnixNano())
	if err != nil {
		return 0, fmt.Errorf("storage: deleting old alerts: %w", err)
	}
	return res.RowsAffected()
}

// RunRetention deletes Events and Alerts older than retentionDays, as
// configured by storage.retention_days. Intended to be called periodically
// (e.g. once a day) by whatever wires the Store into idsd.
func (s *Store) RunRetention(retentionDays int) (eventsDeleted, alertsDeleted int64, err error) {
	cutoff := time.Now().AddDate(0, 0, -retentionDays)

	eventsDeleted, err = s.DeleteEventsOlderThan(cutoff)
	if err != nil {
		return 0, 0, err
	}
	alertsDeleted, err = s.DeleteAlertsOlderThan(cutoff)
	if err != nil {
		return eventsDeleted, 0, err
	}
	return eventsDeleted, alertsDeleted, nil
}
