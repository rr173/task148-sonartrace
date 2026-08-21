package store

import (
	"context"
	"time"
)

type Statistics struct {
	Arrays            int        `json:"arrays"`
	Observations      int        `json:"observations"`
	Tracks            int        `json:"tracks"`
	ActiveTracks      int        `json:"active_tracks"`
	Anomalies         int        `json:"anomalies"`
	Reviews           int        `json:"reviews"`
	OldestObservation *time.Time `json:"oldest_observation,omitempty"`
	NewestObservation *time.Time `json:"newest_observation,omitempty"`
}

func (s *Store) Statistics(ctx context.Context, arrayID string) (Statistics, error) {
	var result Statistics
	var err error
	result.Arrays, err = s.CountArrays(ctx)
	if err != nil {
		return result, err
	}
	query := "SELECT COUNT(*) FROM observations"
	args := []any{}
	if arrayID != "" {
		query += " WHERE array_id=?"
		args = append(args, arrayID)
	}
	if err = s.db.QueryRowContext(ctx, query, args...).Scan(&result.Observations); err != nil {
		return result, err
	}
	query = "SELECT COUNT(*) FROM tracks"
	args = nil
	if arrayID != "" {
		query += " WHERE array_id=?"
		args = append(args, arrayID)
	}
	if err = s.db.QueryRowContext(ctx, query, args...).Scan(&result.Tracks); err != nil {
		return result, err
	}
	query = "SELECT COUNT(*) FROM tracks WHERE status IN ('tentative','confirmed','lost')"
	args = nil
	if arrayID != "" {
		query += " AND array_id=?"
		args = append(args, arrayID)
	}
	if err = s.db.QueryRowContext(ctx, query, args...).Scan(&result.ActiveTracks); err != nil {
		return result, err
	}
	if err = s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM anomalies").Scan(&result.Anomalies); err != nil {
		return result, err
	}
	if err = s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM reviews").Scan(&result.Reviews); err != nil {
		return result, err
	}
	var oldest, newest string
	if err = s.db.QueryRowContext(ctx, `SELECT COALESCE(MIN(observed_at),''),COALESCE(MAX(observed_at),'') FROM observations`).Scan(&oldest, &newest); err != nil {
		return result, err
	}
	if oldest != "" {
		value, parseErr := parseText(oldest)
		if parseErr != nil {
			return result, parseErr
		}
		result.OldestObservation = &value
	}
	if newest != "" {
		value, parseErr := parseText(newest)
		if parseErr != nil {
			return result, parseErr
		}
		result.NewestObservation = &value
	}
	return result, nil
}

func (s *Store) PurgeClosedBefore(ctx context.Context, before time.Time) (int64, error) {
	result, err := s.db.ExecContext(ctx, `DELETE FROM tracks WHERE status='closed' AND last_seen<?`, nowText(before))
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func (s *Store) TrackStatusCounts(ctx context.Context, arrayID string) (map[string]int, error) {
	query := "SELECT status,COUNT(*) FROM tracks"
	args := []any{}
	if arrayID != "" {
		query += " WHERE array_id=?"
		args = append(args, arrayID)
	}
	query += " GROUP BY status"
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := map[string]int{}
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return nil, err
		}
		result[status] = count
	}
	return result, rows.Err()
}
