package store

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"example.com/task148/sonartrace/internal/model"
)

// newTracksStore seeds two arrays with three tracks spanning both stations.
func newTracksStore(t *testing.T) *Store {
	t.Helper()
	data, err := Open("file:tracks_test?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = data.Close() })
	ctx := context.Background()
	for _, a := range []model.ArrayStation{
		{ID: "array-a", Name: "Alpha", MaxRangeMeters: 8000, MinSNR: 4, MaxGapSeconds: 45, RetentionSec: 300},
		{ID: "array-b", Name: "Bravo", MaxRangeMeters: 8000, MinSNR: 4, MaxGapSeconds: 45, RetentionSec: 300},
	} {
		if err := data.PutArray(ctx, a); err != nil {
			t.Fatalf("put array %s: %v", a.ID, err)
		}
	}
	base := time.Date(2026, 8, 21, 0, 0, 0, 0, time.UTC)
	tracks := []model.Track{
		{ID: "t-a1", ArrayID: "array-a", Status: model.StatusConfirmed, FirstSeen: base, LastSeen: base.Add(time.Second), UpdatedAt: base.Add(time.Second)},
		{ID: "t-a2", ArrayID: "array-a", Status: model.StatusLost, FirstSeen: base, LastSeen: base.Add(2 * time.Second), UpdatedAt: base.Add(2 * time.Second)},
		{ID: "t-b1", ArrayID: "array-b", Status: model.StatusTentative, FirstSeen: base, LastSeen: base.Add(3 * time.Second), UpdatedAt: base.Add(3 * time.Second)},
	}
	if err := data.WithTx(ctx, func(tx *sql.Tx) error {
		for _, tr := range tracks {
			if err := insertTrack(ctx, tx, tr); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("seed tracks: %v", err)
	}
	return data
}

func TestListTracks_OmitsArrayFilterWhenUnspecified(t *testing.T) {
	ctx := context.Background()
	data := newTracksStore(t)

	// Without an array_id the duty view must aggregate every array's tracks;
	// previously array_id='' matched nothing and hid active cross-array targets.
	got, err := data.ListTracks(ctx, "", "")
	if err != nil {
		t.Fatalf("ListTracks all: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("expected 3 tracks across all arrays, got %d", len(got))
	}

	// A single array filter still narrows to that station.
	gotA, err := data.ListTracks(ctx, "array-a", "")
	if err != nil {
		t.Fatalf("ListTracks array-a: %v", err)
	}
	if len(gotA) != 2 {
		t.Fatalf("expected 2 tracks for array-a, got %d", len(gotA))
	}

	// A status filter is applied across the selected scope (here, all arrays).
	gotLost, err := data.ListTracks(ctx, "", model.StatusLost)
	if err != nil {
		t.Fatalf("ListTracks lost: %v", err)
	}
	if len(gotLost) != 1 || gotLost[0].ID != "t-a2" {
		t.Fatalf("expected only t-a2 for lost status, got %+v", gotLost)
	}

	// Array and status filters compose.
	gotLostA, err := data.ListTracks(ctx, "array-a", model.StatusLost)
	if err != nil {
		t.Fatalf("ListTracks array-a lost: %v", err)
	}
	if len(gotLostA) != 1 || gotLostA[0].ID != "t-a2" {
		t.Fatalf("expected t-a2 for array-a/lost, got %+v", gotLostA)
	}
}
