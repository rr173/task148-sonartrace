package store

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"example.com/task148/sonartrace/internal/model"
)

// TestInsertAnomalyKeepsDistinctObservations is a regression test for the bug
// where two same-kind anomalies on the same track at the same observed_at
// instant — produced by two different observations — were collapsed into a
// single event by the UNIQUE(track_id, kind, observed_at) constraint and the
// matching ON CONFLICT(track_id,kind,observed_at) DO NOTHING clause.
//
// Deduplication must key only on the anomaly event id, never on the
// (track, kind, time) combination, so each observation keeps its own evidence
// for later review.
func TestInsertAnomalyKeepsDistinctObservations(t *testing.T) {
	ctx := context.Background()
	data, err := Open("file:anomaly-dedup?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer data.Close()

	const arrayID = "array-dedup"
	const trackID = "trk-dedup"
	if err := data.PutArray(ctx, model.ArrayStation{ID: arrayID, Name: "Dedup", MaxRangeMeters: 8000, MinSNR: 4, MaxGapSeconds: 45, RetentionSec: 300}); err != nil {
		t.Fatalf("put array: %v", err)
	}

	observedAt := time.Date(2026, 8, 21, 12, 0, 0, 0, time.UTC)
	events := []model.AnomalyEvent{
		{ID: trackID + ":speed_spike:obs-A", TrackID: trackID, Kind: "speed_spike", Severity: model.SeverityCritical, ObservedAt: observedAt, Evidence: "from observation A", Confirmed: false, CreatedAt: observedAt},
		{ID: trackID + ":speed_spike:obs-B", TrackID: trackID, Kind: "speed_spike", Severity: model.SeverityCritical, ObservedAt: observedAt, Evidence: "from observation B", Confirmed: false, CreatedAt: observedAt},
	}

	// Insert the track and both anomalies inside one transaction so the
	// foreign key on anomalies.track_id is satisfied.
	if err := data.WithTx(ctx, func(tx *sql.Tx) error {
		if err := insertTrack(ctx, tx, model.Track{ID: trackID, ArrayID: arrayID, Status: model.StatusConfirmed, FirstSeen: observedAt, LastSeen: observedAt, LastBearingDeg: 0, LastRange: 0, LastDepth: 0, Hits: 1, Misses: 0, PointCount: 1, UpdatedAt: observedAt}); err != nil {
			return err
		}
		for _, e := range events {
			if err := insertAnomaly(ctx, tx, e); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("commit anomalies: %v", err)
	}

	got, err := data.ListAnomalies(ctx, trackID, nil, 100)
	if err != nil {
		t.Fatalf("list anomalies: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 anomaly events (one per observation), got %d: %+v", len(got), got)
	}

	seen := map[string]string{}
	for _, e := range got {
		seen[e.ID] = e.Evidence
	}
	for _, want := range events {
		if ev, ok := seen[want.ID]; !ok || ev != want.Evidence {
			t.Errorf("expected anomaly %q with evidence %q; got %+v", want.ID, want.Evidence, seen)
		}
	}
}

// TestInsertAnomalyDedupsSameEventID confirms that genuine duplicate events
// (same id, e.g. the same observation re-ingested) are still collapsed — the
// dedup key is the event id, not the (track, kind, time) tuple.
func TestInsertAnomalyDedupsSameEventID(t *testing.T) {
	ctx := context.Background()
	data, err := Open("file:anomaly-dedupid?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer data.Close()

	const arrayID = "array-dedupid"
	const trackID = "trk-dedupid"
	if err := data.PutArray(ctx, model.ArrayStation{ID: arrayID, Name: "DedupId", MaxRangeMeters: 8000, MinSNR: 4, MaxGapSeconds: 45, RetentionSec: 300}); err != nil {
		t.Fatalf("put array: %v", err)
	}

	observedAt := time.Date(2026, 8, 21, 12, 0, 0, 0, time.UTC)
	event := model.AnomalyEvent{ID: trackID + ":speed_spike:obs-A", TrackID: trackID, Kind: "speed_spike", Severity: model.SeverityCritical, ObservedAt: observedAt, Evidence: "from observation A", Confirmed: false, CreatedAt: observedAt}

	if err := data.WithTx(ctx, func(tx *sql.Tx) error {
		if err := insertTrack(ctx, tx, model.Track{ID: trackID, ArrayID: arrayID, Status: model.StatusConfirmed, FirstSeen: observedAt, LastSeen: observedAt, LastBearingDeg: 0, LastRange: 0, LastDepth: 0, Hits: 1, Misses: 0, PointCount: 1, UpdatedAt: observedAt}); err != nil {
			return err
		}
		if err := insertAnomaly(ctx, tx, event); err != nil {
			return err
		}
		// Re-insert the very same event id — should be a no-op, not an error.
		if err := insertAnomaly(ctx, tx, event); err != nil {
			return err
		}
		return nil
	}); err != nil {
		t.Fatalf("commit anomalies: %v", err)
	}

	got, err := data.ListAnomalies(ctx, trackID, nil, 100)
	if err != nil {
		t.Fatalf("list anomalies: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("expected exactly 1 anomaly after duplicate id insert, got %d: %+v", len(got), got)
	}
}
