package track

import (
	"context"
	"example.com/task148/sonartrace/internal/model"
	"example.com/task148/sonartrace/internal/store"
	"testing"
	"time"
)

func TestEngineConfirmsAfterThreeHits(t *testing.T) {
	s, err := store.Open("file:enginetest?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	a := model.ArrayStation{ID: "a", Name: "A", MaxRangeMeters: 10000, MinSNR: 2, MaxGapSeconds: 30, RetentionSec: 100}
	if err := s.PutArray(context.Background(), a); err != nil {
		t.Fatal(err)
	}
	e := NewEngine(s)
	_ = e.Recover(context.Background())
	base := time.Now().UTC()
	for i := 0; i < 3; i++ {
		r, err := e.Ingest(context.Background(), model.Observation{ID: string(rune('a' + i)), ArrayID: "a", ObservedAt: base.Add(time.Duration(i) * time.Second), BearingDeg: 10 + float64(i), RangeMeters: 100, DepthMeters: 10, SNR: 10})
		if err != nil {
			t.Fatal(err)
		}
		if i == 2 && r.Track.Status != model.StatusConfirmed {
			t.Fatalf("status %s", r.Track.Status)
		}
	}
}

func TestCandidateExplanation(t *testing.T) {
	if CandidateExplanation(Candidate{Track: model.Track{ID: "x"}}) == "" {
		t.Fatal("empty explanation")
	}
}

// TestClosedTrackDoesNotAbsorbPoints reproduces the operator-close desync: a closed track
// must leave the in-memory candidate pool so the next close-by observation cannot keep
// appending points to it. Otherwise status=closed and point_count contradict each other.
func TestClosedTrackDoesNotAbsorbPoints(t *testing.T) {
	s, err := store.Open("file:enginetestclosed?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	a := model.ArrayStation{ID: "a", Name: "A", MaxRangeMeters: 10000, MinSNR: 2, MaxGapSeconds: 30, RetentionSec: 100}
	if err := s.PutArray(context.Background(), a); err != nil {
		t.Fatal(err)
	}
	e := NewEngine(s)
	_ = e.Recover(context.Background())
	base := time.Now().UTC()
	// Build one confirmed track with a couple of points.
	var trackID string
	for i := 0; i < 3; i++ {
		r, err := e.Ingest(context.Background(), model.Observation{ID: string(rune('a' + i)), ArrayID: "a", ObservedAt: base.Add(time.Duration(i) * time.Second), BearingDeg: 10, RangeMeters: 100, DepthMeters: 10, SNR: 10})
		if err != nil {
			t.Fatal(err)
		}
		trackID = r.Track.ID
	}
	before, err := s.GetTrack(context.Background(), trackID)
	if err != nil {
		t.Fatal(err)
	}
	if before.Status != model.StatusConfirmed {
		t.Fatalf("expected confirmed, got %s", before.Status)
	}
	// Operator closes the track through the authoritative path.
	if _, err := e.SetTrackStatus(context.Background(), trackID, model.StatusClosed); err != nil {
		t.Fatal(err)
	}
	// The active index must no longer hold the closed track.
	for _, at := range e.ActiveTracks("a") {
		if at.ID == trackID {
			t.Fatalf("closed track %s still in active index", trackID)
		}
	}
	// A close-by observation must NOT bind back to the closed track; it starts a new track.
	r, err := e.Ingest(context.Background(), model.Observation{ID: "zz", ArrayID: "a", ObservedAt: base.Add(4 * time.Second), BearingDeg: 10, RangeMeters: 100, DepthMeters: 10, SNR: 10})
	if err != nil {
		t.Fatal(err)
	}
	if r.Track.ID == trackID {
		t.Fatalf("observation bound to closed track %s", trackID)
	}
	after, err := s.GetTrack(context.Background(), trackID)
	if err != nil {
		t.Fatal(err)
	}
	if after.Status != model.StatusClosed {
		t.Fatalf("expected closed, got %s", after.Status)
	}
	if after.PointCount != before.PointCount {
		t.Fatalf("closed track point_count grew: %d -> %d", before.PointCount, after.PointCount)
	}
	if !after.LastSeen.Equal(before.LastSeen) {
		t.Fatalf("closed track last_seen moved: %s -> %s", before.LastSeen, after.LastSeen)
	}
}
