package store

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"example.com/task148/sonartrace/internal/model"
)

// TestMigrateAnomalyDedupDropsLegacyConstraint verifies that an existing
// database created with the legacy UNIQUE(track_id, kind, observed_at)
// constraint has that index dropped during Initialize, so two same-kind
// anomalies at the same observed_at from different observations are both kept
// after upgrade.
func TestMigrateAnomalyDedupDropsLegacyConstraint(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:legacy-dedup?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()

	// Recreate the legacy anomalies table with the old composite unique
	// constraint, plus a minimal arrays/tracks so foreign keys resolve.
	legacy := `
CREATE TABLE IF NOT EXISTS arrays (
 id TEXT PRIMARY KEY, name TEXT NOT NULL, latitude REAL NOT NULL, longitude REAL NOT NULL,
 max_range_meters REAL NOT NULL, min_snr REAL NOT NULL, max_gap_seconds INTEGER NOT NULL,
 retention_seconds INTEGER NOT NULL, created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS tracks (
 id TEXT PRIMARY KEY, array_id TEXT NOT NULL REFERENCES arrays(id), status TEXT NOT NULL,
 first_seen TEXT NOT NULL, last_seen TEXT NOT NULL, last_bearing_deg REAL NOT NULL,
 last_range REAL NOT NULL, last_depth REAL NOT NULL, hits INTEGER NOT NULL, misses INTEGER NOT NULL,
 point_count INTEGER NOT NULL, updated_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS anomalies (
 id TEXT PRIMARY KEY, track_id TEXT NOT NULL REFERENCES tracks(id), kind TEXT NOT NULL,
 severity TEXT NOT NULL, observed_at TEXT NOT NULL, evidence TEXT NOT NULL, confirmed INTEGER NOT NULL,
 created_at TEXT NOT NULL, UNIQUE(track_id, kind, observed_at)
);
`
	if _, err := db.ExecContext(ctx, legacy); err != nil {
		t.Fatalf("seed legacy schema: %v", err)
	}
	if err := assertLegacyUniqueIndex(ctx, db, true); err != nil {
		t.Fatalf("precondition: %v", err)
	}

	s := &Store{db: db}
	if err := s.migrateAnomalyDedup(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := assertLegacyUniqueIndex(ctx, db, false); err != nil {
		t.Fatalf("post-migration: %v", err)
	}
	const arrayID = "array-legacy"
	const trackID = "trk-legacy"
	if _, err := db.ExecContext(ctx, `INSERT INTO arrays(id,name,latitude,longitude,max_range_meters,min_snr,max_gap_seconds,retention_seconds,created_at) VALUES(?,?,?,?,?,?,?,?,?)`, arrayID, "Legacy", 0, 0, 8000, 4, 45, 300, nowText(time.Now().UTC())); err != nil {
		t.Fatalf("insert array: %v", err)
	}

	observedAt := time.Date(2026, 8, 21, 12, 0, 0, 0, time.UTC)
	track := model.Track{ID: trackID, ArrayID: arrayID, Status: model.StatusConfirmed, FirstSeen: observedAt, LastSeen: observedAt, LastBearingDeg: 0, LastRange: 0, LastDepth: 0, Hits: 1, Misses: 0, PointCount: 1, UpdatedAt: observedAt}
	events := []model.AnomalyEvent{
		{ID: trackID + ":speed_spike:obs-A", TrackID: trackID, Kind: "speed_spike", Severity: model.SeverityCritical, ObservedAt: observedAt, Evidence: "A", Confirmed: false, CreatedAt: observedAt},
		{ID: trackID + ":speed_spike:obs-B", TrackID: trackID, Kind: "speed_spike", Severity: model.SeverityCritical, ObservedAt: observedAt, Evidence: "B", Confirmed: false, CreatedAt: observedAt},
	}
	if err := s.WithTx(ctx, func(tx *sql.Tx) error {
		if err := insertTrack(ctx, tx, track); err != nil {
			return err
		}
		for _, e := range events {
			if err := insertAnomaly(ctx, tx, e); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("commit: %v", err)
	}

	got, err := s.ListAnomalies(ctx, trackID, nil, 100)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 anomaly events after migration, got %d: %+v", len(got), got)
	}
}

// assertLegacyUniqueIndex reports whether a UNIQUE-origin index whose columns
// are exactly (track_id, kind, observed_at) currently exists on anomalies.
func assertLegacyUniqueIndex(ctx context.Context, db *sql.DB, want bool) error {
	rows, err := db.QueryContext(ctx, `SELECT name FROM pragma_index_list('anomalies') WHERE origin='u'`)
	if err != nil {
		return err
	}
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			_ = rows.Close()
			return err
		}
		names = append(names, name)
	}
	_ = rows.Close()
	got := false
	for _, name := range names {
		colRows, err := db.QueryContext(ctx, `SELECT name FROM pragma_index_info(?)`, name)
		if err != nil {
			return err
		}
		var cols []string
		for colRows.Next() {
			var c string
			if err := colRows.Scan(&c); err != nil {
				_ = colRows.Close()
				return err
			}
			cols = append(cols, c)
		}
		_ = colRows.Close()
		if len(cols) == 3 && cols[0] == "track_id" && cols[1] == "kind" && cols[2] == "observed_at" {
			got = true
		}
	}
	if got != want {
		return errMismatch{want: want, got: got, names: names}
	}
	return nil
}

type errMismatch struct {
	want  bool
	got   bool
	names []string
}

func (e errMismatch) Error() string {
	return "legacy unique index present mismatch: want=" + boolStr(e.want) + " got=" + boolStr(e.got)
}

func boolStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}
