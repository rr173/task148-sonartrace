package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"example.com/task148/sonartrace/internal/model"
)

func insertTrack(ctx context.Context, tx *sql.Tx, t model.Track) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO tracks(id,array_id,status,first_seen,last_seen,last_bearing_deg,last_range,last_depth,hits,misses,point_count,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`, t.ID, t.ArrayID, t.Status, nowText(t.FirstSeen), nowText(t.LastSeen), t.LastBearingDeg, t.LastRange, t.LastDepth, t.Hits, t.Misses, t.PointCount, nowText(t.UpdatedAt))
	if err != nil {
		return fmt.Errorf("insert track: %w", err)
	}
	return nil
}

func updateTrack(ctx context.Context, tx *sql.Tx, t model.Track) error {
	_, err := tx.ExecContext(ctx, `UPDATE tracks SET status=?,last_seen=?,last_bearing_deg=?,last_range=?,last_depth=?,hits=?,misses=?,point_count=?,updated_at=? WHERE id=?`, t.Status, nowText(t.LastSeen), t.LastBearingDeg, t.LastRange, t.LastDepth, t.Hits, t.Misses, t.PointCount, nowText(t.UpdatedAt), t.ID)
	if err != nil {
		return fmt.Errorf("update track: %w", err)
	}
	return nil
}

func (s *Store) GetTrack(ctx context.Context, id string) (model.Track, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id,array_id,status,first_seen,last_seen,last_bearing_deg,last_range,last_depth,hits,misses,point_count,updated_at FROM tracks WHERE id=?`, id)
	t, err := scanTrack(row)
	if isNotFound(err) {
		return t, model.ErrTrackNotFound
	}
	return t, err
}

func (s *Store) UpdateTrack(ctx context.Context, t model.Track) error {
	return s.WithTx(ctx, func(tx *sql.Tx) error { return updateTrack(ctx, tx, t) })
}

func (s *Store) ListTracks(ctx context.Context, arrayID string, status model.TrackStatus) ([]model.Track, error) {
	query := `SELECT id,array_id,status,first_seen,last_seen,last_bearing_deg,last_range,last_depth,hits,misses,point_count,updated_at FROM tracks WHERE array_id=?`
	args := []any{arrayID}
	if status != "" {
		query += ` AND status=?`
		args = append(args, status)
	}
	query += ` ORDER BY last_seen DESC`
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]model.Track, 0)
	for rows.Next() {
		t, err := scanTrack(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, t)
	}
	return items, rows.Err()
}

func (s *Store) ListActiveTracks(ctx context.Context, arrayID string) ([]model.Track, error) {
	return s.ListTracks(ctx, arrayID, "")
}

func (s *Store) ListTrackPoints(ctx context.Context, trackID string, limit int) ([]model.TrackPoint, error) {
	if limit <= 0 || limit > 10000 {
		limit = 1000
	}
	rows, err := s.db.QueryContext(ctx, `SELECT track_id,observation_id,score,review,created_at FROM track_points WHERE track_id=? ORDER BY created_at DESC LIMIT ?`, trackID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]model.TrackPoint, 0)
	for rows.Next() {
		var p model.TrackPoint
		var created string
		var review int
		if err := rows.Scan(&p.TrackID, &p.ObservationID, &p.Score, &review, &created); err != nil {
			return nil, err
		}
		p.Review = review != 0
		p.CreatedAt, err = parseText(created)
		if err != nil {
			return nil, err
		}
		items = append(items, p)
	}
	return items, rows.Err()
}

// ListTrackPointsInWindow returns the points for a track whose underlying
// observation occurred within [from, to]. Window membership is decided by the
// observation's observed_at (event time), not by track_points.created_at
// (which records ingest/receive time): a point for an observation that
// happened inside the window but was ingested slightly later must still be
// included. created_at is still selected so callers retain receive time for
// audit.
func (s *Store) ListTrackPointsInWindow(ctx context.Context, trackID string, from, to time.Time, limit int) ([]model.TrackPoint, error) {
	if limit <= 0 || limit > 10000 {
		limit = 1000
	}
	rows, err := s.db.QueryContext(ctx, `SELECT tp.track_id,tp.observation_id,tp.score,tp.review,tp.created_at FROM track_points tp JOIN observations o ON o.id=tp.observation_id WHERE tp.track_id=? AND o.observed_at>=? AND o.observed_at<=? ORDER BY o.observed_at DESC LIMIT ?`, trackID, nowText(from), nowText(to), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]model.TrackPoint, 0)
	for rows.Next() {
		var p model.TrackPoint
		var created string
		var review int
		if err := rows.Scan(&p.TrackID, &p.ObservationID, &p.Score, &review, &created); err != nil {
			return nil, err
		}
		p.Review = review != 0
		p.CreatedAt, err = parseText(created)
		if err != nil {
			return nil, err
		}
		items = append(items, p)
	}
	return items, rows.Err()
}

func insertPoint(ctx context.Context, tx *sql.Tx, p model.TrackPoint) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO track_points(track_id,observation_id,score,review,created_at) VALUES(?,?,?,?,?)`, p.TrackID, p.ObservationID, p.Score, boolInt(p.Review), nowText(p.CreatedAt))
	return err
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func (s *Store) CountTracks(ctx context.Context, arrayID string) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM tracks WHERE array_id=?`, arrayID).Scan(&n)
	return n, err
}

func (s *Store) CloseExpired(ctx context.Context, before time.Time) (int64, error) {
	result, err := s.db.ExecContext(ctx, `UPDATE tracks SET status=?,updated_at=? WHERE status=? AND last_seen<?`, model.StatusClosed, nowText(time.Now().UTC()), model.StatusLost, nowText(before))
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
