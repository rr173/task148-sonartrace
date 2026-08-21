package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"example.com/task148/sonartrace/internal/model"
)

func insertObservation(ctx context.Context, tx *sql.Tx, o model.Observation) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO observations(id,array_id,observed_at,bearing_deg,range_meters,depth_meters,snr,received_at) VALUES(?,?,?,?,?,?,?,?)`, o.ID, o.ArrayID, nowText(o.ObservedAt), o.BearingDeg, o.RangeMeters, o.DepthMeters, o.SNR, nowText(o.ReceivedAt))
	if err != nil {
		return fmt.Errorf("insert observation: %w", err)
	}
	return nil
}

func (s *Store) GetObservation(ctx context.Context, id string) (model.Observation, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id,array_id,observed_at,bearing_deg,range_meters,depth_meters,snr,received_at FROM observations WHERE id=?`, id)
	o, err := scanObservation(row)
	return o, err
}

func (s *Store) ListObservations(ctx context.Context, arrayID string, from, to time.Time, limit int) ([]model.Observation, error) {
	if limit <= 0 || limit > 10000 {
		limit = 1000
	}
	query := `SELECT id,array_id,observed_at,bearing_deg,range_meters,depth_meters,snr,received_at FROM observations WHERE array_id=? AND observed_at>=? AND observed_at<=? ORDER BY observed_at,id LIMIT ?`
	rows, err := s.db.QueryContext(ctx, query, arrayID, nowText(from), nowText(to), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]model.Observation, 0)
	for rows.Next() {
		o, err := scanObservation(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, o)
	}
	return items, rows.Err()
}

func (s *Store) CountObservations(ctx context.Context, arrayID string) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM observations WHERE array_id=?`, arrayID).Scan(&n)
	return n, err
}

func (s *Store) ObservationExists(ctx context.Context, id string) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM observations WHERE id=?`, id).Scan(&n)
	return n > 0, err
}
