package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"example.com/task148/sonartrace/internal/model"
)

func insertAnomaly(ctx context.Context, tx *sql.Tx, e model.AnomalyEvent) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO anomalies(id,track_id,kind,severity,observed_at,evidence,confirmed,created_at) VALUES(?,?,?,?,?,?,?,?) ON CONFLICT(track_id,kind,observed_at) DO NOTHING`, e.ID, e.TrackID, e.Kind, e.Severity, nowText(e.ObservedAt), e.Evidence, boolInt(e.Confirmed), nowText(e.CreatedAt))
	return err
}

func (s *Store) ListAnomalies(ctx context.Context, trackID string, confirmed *bool, limit int) ([]model.AnomalyEvent, error) {
	if limit <= 0 || limit > 10000 {
		limit = 1000
	}
	query := `SELECT id,track_id,kind,severity,observed_at,evidence,confirmed,created_at FROM anomalies WHERE 1=1`
	args := []any{}
	if trackID != "" {
		query += ` AND track_id=?`
		args = append(args, trackID)
	}
	if confirmed != nil {
		query += ` AND confirmed=?`
		args = append(args, boolInt(*confirmed))
	}
	query += ` ORDER BY observed_at DESC LIMIT ?`
	args = append(args, limit)
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]model.AnomalyEvent, 0)
	for rows.Next() {
		var e model.AnomalyEvent
		var observed, created string
		var ok int
		if err := rows.Scan(&e.ID, &e.TrackID, &e.Kind, &e.Severity, &observed, &e.Evidence, &ok, &created); err != nil {
			return nil, err
		}
		e.Confirmed = ok != 0
		e.ObservedAt, err = parseText(observed)
		if err != nil {
			return nil, err
		}
		e.CreatedAt, err = parseText(created)
		if err != nil {
			return nil, err
		}
		items = append(items, e)
	}
	return items, rows.Err()
}

func (s *Store) GetAnomaly(ctx context.Context, id string) (model.AnomalyEvent, error) {
	var e model.AnomalyEvent
	var observed, created string
	var ok int
	err := s.db.QueryRowContext(ctx, `SELECT id,track_id,kind,severity,observed_at,evidence,confirmed,created_at FROM anomalies WHERE id=?`, id).Scan(&e.ID, &e.TrackID, &e.Kind, &e.Severity, &observed, &e.Evidence, &ok, &created)
	if err != nil {
		return e, err
	}
	e.Confirmed = ok != 0
	e.ObservedAt, err = parseText(observed)
	if err != nil {
		return e, err
	}
	e.CreatedAt, err = parseText(created)
	return e, err
}

func (s *Store) ConfirmAnomaly(ctx context.Context, id string) error {
	result, err := s.db.ExecContext(ctx, `UPDATE anomalies SET confirmed=1 WHERE id=?`, id)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n == 0 {
		return fmt.Errorf("anomaly %s not found", id)
	}
	return err
}

func (s *Store) ListReviews(ctx context.Context, from, to time.Time, limit int) ([]model.ReviewItem, error) {
	if limit <= 0 || limit > 10000 {
		limit = 1000
	}
	rows, err := s.db.QueryContext(ctx, `SELECT o.id,o.array_id,o.observed_at,o.bearing_deg,o.range_meters,o.depth_meters,o.snr,o.received_at,r.reason,r.created_at FROM reviews r JOIN observations o ON o.id=r.observation_id WHERE r.created_at>=? AND r.created_at<=? ORDER BY r.created_at DESC LIMIT ?`, nowText(from), nowText(to), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]model.ReviewItem, 0)
	for rows.Next() {
		var v model.ReviewItem
		var observed, received, created string
		if err := rows.Scan(&v.ID, &v.ArrayID, &observed, &v.BearingDeg, &v.RangeMeters, &v.DepthMeters, &v.SNR, &received, &v.Reason, &created); err != nil {
			return nil, err
		}
		v.ObservedAt, err = parseText(observed)
		if err != nil {
			return nil, err
		}
		v.ReceivedAt, err = parseText(received)
		if err != nil {
			return nil, err
		}
		v.CreatedAt, err = parseText(created)
		if err != nil {
			return nil, err
		}
		items = append(items, v)
	}
	return items, rows.Err()
}

// CountReviews returns the number of pending review observations. When
// arrayID is non-empty, only reviews for observations belonging to that array
// are counted, keeping cross-array review pressure isolated.
func (s *Store) CountReviews(ctx context.Context, arrayID string) (int, error) {
	var n int
	if arrayID == "" {
		err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reviews`).Scan(&n)
		return n, err
	}
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reviews r JOIN observations o ON o.id=r.observation_id WHERE o.array_id=?`, arrayID).Scan(&n)
	return n, err
}
