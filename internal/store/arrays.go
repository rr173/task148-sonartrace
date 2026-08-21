package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"example.com/task148/sonartrace/internal/model"
)

func (s *Store) PutArray(ctx context.Context, a model.ArrayStation) error {
	if err := a.Validate(); err != nil {
		return err
	}
	if a.CreatedAt.IsZero() {
		a.CreatedAt = time.Now().UTC()
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO arrays(id,name,latitude,longitude,max_range_meters,min_snr,max_gap_seconds,retention_seconds,created_at) VALUES(?,?,?,?,?,?,?,?,?)
ON CONFLICT(id) DO UPDATE SET name=excluded.name, latitude=excluded.latitude, longitude=excluded.longitude, max_range_meters=excluded.max_range_meters, min_snr=excluded.min_snr, max_gap_seconds=excluded.max_gap_seconds, retention_seconds=excluded.retention_seconds`, a.ID, a.Name, a.Latitude, a.Longitude, a.MaxRangeMeters, a.MinSNR, a.MaxGapSeconds, a.RetentionSec, nowText(a.CreatedAt))
	if err != nil {
		return fmt.Errorf("put array: %w", err)
	}
	return nil
}

func (s *Store) GetArray(ctx context.Context, id string) (model.ArrayStation, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id,name,latitude,longitude,max_range_meters,min_snr,max_gap_seconds,retention_seconds,created_at FROM arrays WHERE id=?`, id)
	a, err := scanArray(row)
	if isNotFound(err) {
		return a, model.ErrUnknownArray
	}
	return a, err
}

func (s *Store) ListArrays(ctx context.Context) ([]model.ArrayStation, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,name,latitude,longitude,max_range_meters,min_snr,max_gap_seconds,retention_seconds,created_at FROM arrays ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]model.ArrayStation, 0)
	for rows.Next() {
		a, err := scanArray(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, a)
	}
	return result, rows.Err()
}

func (s *Store) LastArrayTime(ctx context.Context, arrayID string) (time.Time, error) {
	var raw sql.NullString
	err := s.db.QueryRowContext(ctx, `SELECT MAX(observed_at) FROM observations WHERE array_id=?`, arrayID).Scan(&raw)
	if err != nil {
		return time.Time{}, err
	}
	if !raw.Valid || strings.TrimSpace(raw.String) == "" {
		return time.Time{}, nil
	}
	return parseText(raw.String)
}

func (s *Store) CountArrays(ctx context.Context) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM arrays`).Scan(&n)
	return n, err
}
