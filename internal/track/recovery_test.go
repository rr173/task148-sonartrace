package track

import (
	"context"
	"testing"
	"time"

	"example.com/task148/sonartrace/internal/model"
	"example.com/task148/sonartrace/internal/store"
)

// This test reproduces the bug: a track that exceeds the retention window
// while lost must be persisted as closed during recovery so that subsequent
// queries/restarts do not keep treating it as a recapture target.
func TestRecoverPersistsClosedState(t *testing.T) {
	ctx := context.Background()
	data, err := store.Open("file:recovertest?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer data.Close()

	array := model.ArrayStation{
		ID: "arr", Name: "North", MaxRangeMeters: 8000,
		MinSNR: 4, MaxGapSeconds: 45, RetentionSec: 300,
	}
	if err := data.PutArray(ctx, array); err != nil {
		t.Fatalf("put array: %v", err)
	}

	// A lost track whose last_seen is well past the retention window.
	stale := time.Now().UTC().Add(-2 * time.Hour)
	lost := model.Track{
		ID: "trk-lost", ArrayID: array.ID, Status: model.StatusLost,
		FirstSeen: stale.Add(-time.Hour), LastSeen: stale,
		UpdatedAt: stale, Hits: 3, PointCount: 3,
	}
	if err := data.CommitIngest(ctx,
		model.Observation{ID: "obs-lost", ArrayID: array.ID, ObservedAt: stale, ReceivedAt: stale, BearingDeg: 10, RangeMeters: 1000, DepthMeters: 80, SNR: 20},
		&lost,
		&model.TrackPoint{TrackID: lost.ID, ObservationID: "obs-lost", Score: 1, CreatedAt: stale},
		nil, nil,
	); err != nil {
		t.Fatalf("commit lost track: %v", err)
	}

	engine := NewEngine(data)

	// First recovery: should persist the closure, not just flip it in memory.
	if err := engine.Recover(ctx); err != nil {
		t.Fatalf("first recover: %v", err)
	}

	// The track must no longer be a recapture target in the in-memory view.
	for _, at := range engine.ActiveTracks(array.ID) {
		if at.ID == lost.ID {
			t.Fatalf("lost track %s is still active after recovery", lost.ID)
		}
	}

	// The bug: the database must reflect the closure, so queries/restarts agree.
	got, err := data.GetTrack(ctx, lost.ID)
	if err != nil {
		t.Fatalf("get track after recover: %v", err)
	}
	if got.Status != model.StatusClosed {
		t.Fatalf("expected persisted status closed, got %s", got.Status)
	}

	// Recover again (simulate a second restart). State must be stable:
	// still closed, still not a recapture target.
	if err := engine.Recover(ctx); err != nil {
		t.Fatalf("second recover: %v", err)
	}
	got2, err := data.GetTrack(ctx, lost.ID)
	if err != nil {
		t.Fatalf("get track after second recover: %v", err)
	}
	if got2.Status != model.StatusClosed {
		t.Fatalf("expected status still closed after second recover, got %s", got2.Status)
	}
	for _, at := range engine.ActiveTracks(array.ID) {
		if at.ID == lost.ID {
			t.Fatalf("lost track %s reanimated on second recovery", lost.ID)
		}
	}

	// RecoverableTracks must also exclude it, mirroring the persisted state.
	all, err := data.ListTracks(ctx, array.ID, "")
	if err != nil {
		t.Fatalf("list tracks: %v", err)
	}
	rec := RecoverableTracks(all, time.Now().UTC(), time.Duration(array.RetentionSec)*time.Second)
	for _, at := range rec {
		if at.ID == lost.ID {
			t.Fatalf("lost track %s returned as recoverable after persistence", lost.ID)
		}
	}
}

// A lost track still within the retention window must remain recoverable.
func TestRecoverKeepsRetriableLostTracks(t *testing.T) {
	ctx := context.Background()
	data, err := store.Open("file:recovertest2?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer data.Close()

	array := model.ArrayStation{
		ID: "arr2", Name: "North", MaxRangeMeters: 8000,
		MinSNR: 4, MaxGapSeconds: 45, RetentionSec: 300,
	}
	if err := data.PutArray(ctx, array); err != nil {
		t.Fatalf("put array: %v", err)
	}
	within := time.Now().UTC().Add(-60 * time.Second) // 60s < 300s retention
	retrk := model.Track{
		ID: "trk-retry", ArrayID: array.ID, Status: model.StatusLost,
		FirstSeen: within.Add(-time.Hour), LastSeen: within,
		UpdatedAt: within, Hits: 3, PointCount: 3,
	}
	if err := data.CommitIngest(ctx,
		model.Observation{ID: "obs-retry", ArrayID: array.ID, ObservedAt: within, ReceivedAt: within, BearingDeg: 10, RangeMeters: 1000, DepthMeters: 80, SNR: 20},
		&retrk,
		&model.TrackPoint{TrackID: retrk.ID, ObservationID: "obs-retry", Score: 1, CreatedAt: within},
		nil, nil,
	); err != nil {
		t.Fatalf("commit retriable track: %v", err)
	}

	engine := NewEngine(data)
	if err := engine.Recover(ctx); err != nil {
		t.Fatalf("recover: %v", err)
	}

	got, err := data.GetTrack(ctx, retrk.ID)
	if err != nil {
		t.Fatalf("get track: %v", err)
	}
	if got.Status != model.StatusLost {
		t.Fatalf("retriable track should stay lost, got %s", got.Status)
	}
	found := false
	for _, at := range engine.ActiveTracks(array.ID) {
		if at.ID == retrk.ID {
			found = true
		}
	}
	if !found {
		t.Fatalf("retriable lost track should remain active after recovery")
	}
}
