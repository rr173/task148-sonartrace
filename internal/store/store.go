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
	if err := s.migrateAnomalyDedup(ctx); err != nil {
		return fmt.Errorf("migrate anomaly dedup: %w", err)
	}
	return nil
}

// migrateAnomalyDedup removes any legacy UNIQUE(track_id, kind, observed_at)
// constraint on the anomalies table so that event deduplication keys only on
// the anomaly event id. Without this, two same-kind anomalies produced at the
// same observed_at instant by different observations would be collapsed into
// one, dropping the evidence of the second observation and making later review
// unable to reconstruct both.
//
// SQLite will not DROP an index attached to a UNIQUE constraint, so a legacy
// constraint is removed by rebuilding the table without it and copying all
// existing rows across. The table's own foreign key (track_id -> tracks) is
// preserved; no other table references anomalies, so the swap is safe.
func (s *Store) migrateAnomalyDedup(ctx context.Context) error {
	needs, err := s.anomaliesHasLegacyUnique(ctx)
	if err != nil {
		return err
	}
	if !needs {
		return nil
	}
	for _, q := range []string{
		`CREATE TABLE anomalies_new (
 id TEXT PRIMARY KEY, track_id TEXT NOT NULL REFERENCES tracks(id), kind TEXT NOT NULL,
 severity TEXT NOT NULL, observed_at TEXT NOT NULL, evidence TEXT NOT NULL, confirmed INTEGER NOT NULL,
 created_at TEXT NOT NULL
)`,
		`INSERT INTO anomalies_new(id,track_id,kind,severity,observed_at,evidence,confirmed,created_at) SELECT id,track_id,kind,severity,observed_at,evidence,confirmed,created_at FROM anomalies`,
		`DROP TABLE anomalies`,
		`ALTER TABLE anomalies_new RENAME TO anomalies`,
	} {
		if _, err := s.db.ExecContext(ctx, q); err != nil {
			return err
		}
	}
	return nil
}

// anomaliesHasLegacyUnique reports whether the anomalies table carries the
// legacy UNIQUE(track_id, kind, observed_at) constraint (created by an earlier
// schema version). It inspects the auto-generated unique indexes and matches
// their columns exactly, leaving the primary-key index untouched.
func (s *Store) anomaliesHasLegacyUnique(ctx context.Context) (bool, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT name FROM pragma_index_list('anomalies') WHERE origin='u'`)
	if err != nil {
		return false, err
	}
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			_ = rows.Close()
			return false, err
		}
		names = append(names, name)
	}
	if err := rows.Close(); err != nil {
		return false, err
	}
	for _, name := range names {
		colRows, err := s.db.QueryContext(ctx, `SELECT name FROM pragma_index_info(?)`, name)
		if err != nil {
			return false, err
		}
		var cols []string
		for colRows.Next() {
			var c string
			if err := colRows.Scan(&c); err != nil {
				_ = colRows.Close()
				return false, err
			}
			cols = append(cols, c)
		}
		_ = colRows.Close()
		if len(cols) == 3 && cols[0] == "track_id" && cols[1] == "kind" && cols[2] == "observed_at" {
			return true, nil
		}
	}
	return false, nil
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
