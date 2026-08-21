package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"example.com/task148/sonartrace/internal/model"
	_ "modernc.org/sqlite"
)

type Store struct{ db *sql.DB }

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	s := &Store{db: db}
	if err := s.Initialize(context.Background()); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) DB() *sql.DB { return s.db }

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) Initialize(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, "PRAGMA journal_mode=WAL"); err != nil {
		return fmt.Errorf("enable wal: %w", err)
	}
	if _, err := s.db.ExecContext(ctx, "PRAGMA foreign_keys=ON"); err != nil {
		return fmt.Errorf("enable foreign keys: %w", err)
	}
	if _, err := s.db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("create schema: %w", err)
	}
	return nil
}

func (s *Store) Ping(ctx context.Context) error { return s.db.PingContext(ctx) }

func (s *Store) WithTx(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func nowText(t time.Time) string { return t.UTC().Format(time.RFC3339Nano) }

func parseText(value string) (time.Time, error) { return time.Parse(time.RFC3339Nano, value) }

func scanArray(scanner interface{ Scan(...any) error }) (model.ArrayStation, error) {
	var a model.ArrayStation
	var created string
	err := scanner.Scan(&a.ID, &a.Name, &a.Latitude, &a.Longitude, &a.MaxRangeMeters, &a.MinSNR, &a.MaxGapSeconds, &a.RetentionSec, &created)
	if err != nil {
		return a, err
	}
	a.CreatedAt, err = parseText(created)
	return a, err
}

func scanTrack(scanner interface{ Scan(...any) error }) (model.Track, error) {
	var t model.Track
	var first, last, updated string
	var status string
	err := scanner.Scan(&t.ID, &t.ArrayID, &status, &first, &last, &t.LastBearingDeg, &t.LastRange, &t.LastDepth, &t.Hits, &t.Misses, &t.PointCount, &updated)
	if err != nil {
		return t, err
	}
	t.Status = model.TrackStatus(status)
	if t.FirstSeen, err = parseText(first); err != nil {
		return t, err
	}
	if t.LastSeen, err = parseText(last); err != nil {
		return t, err
	}
	t.UpdatedAt, err = parseText(updated)
	return t, err
}

func scanObservation(scanner interface{ Scan(...any) error }) (model.Observation, error) {
	var o model.Observation
	var observed, received string
	err := scanner.Scan(&o.ID, &o.ArrayID, &observed, &o.BearingDeg, &o.RangeMeters, &o.DepthMeters, &o.SNR, &received)
	if err != nil {
		return o, err
	}
	if o.ObservedAt, err = parseText(observed); err != nil {
		return o, err
	}
	o.ReceivedAt, err = parseText(received)
	return o, err
}

func isNotFound(err error) bool { return errors.Is(err, sql.ErrNoRows) }
