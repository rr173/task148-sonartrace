package track

import (
	"context"
	"fmt"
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

// TestIngestAdvancesOverGapTrackBeforeReview guards BUG03: when the array's
// maximum observation interval has already been broken, a later low-SNR
// observation enters the review set without rewriting the track, but the
// over-gap track must drop to "lost" first so the watch floor no longer reads
// it as a continuous, active target. The stored track must reflect that
// transition.
func TestIngestAdvancesOverGapTrackBeforeReview(t *testing.T) {
	s, err := store.Open("file:enginetest_overgap?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	a := model.ArrayStation{ID: "a", Name: "A", MaxRangeMeters: 10000, MinSNR: 5, MaxGapSeconds: 30, RetentionSec: 100}
	if err := s.PutArray(context.Background(), a); err != nil {
		t.Fatal(err)
	}
	e := NewEngine(s)
	_ = e.Recover(context.Background())
	base := time.Now().UTC()
	// Three hits confirm the track.
	for i := 0; i < 3; i++ {
		r, err := e.Ingest(context.Background(), model.Observation{
			ID: fmt.Sprintf("hi-%d", i), ArrayID: "a", ObservedAt: base.Add(time.Duration(i) * time.Second),
			BearingDeg: 10, RangeMeters: 100, DepthMeters: 10, SNR: 10,
		})
		if err != nil {
			t.Fatal(err)
		}
		if r.Track == nil {
			t.Fatal("missing track")
		}
	}
	confirmed := e.ActiveTracks("a")[0]
	if confirmed.Status != model.StatusConfirmed {
		t.Fatalf("expected confirmed, got %s", confirmed.Status)
	}

	// The next observation arrives far past MaxGapSeconds and below MinSNR,
	// so it must land in the review set, not the track.
	late := base.Add(2 * time.Minute)
	r, err := e.Ingest(context.Background(), model.Observation{
		ID: "lo-0", ArrayID: "a", ObservedAt: late, BearingDeg: 12, RangeMeters: 120, DepthMeters: 10, SNR: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if r.Review == nil {
		t.Fatalf("expected low-SNR observation to be queued for review, got track=%v", r.Track)
	}
	if r.Track != nil {
		t.Fatalf("review observation must not rewrite the track, got %v", r.Track)
	}

	// The over-gap track must now be lost, not still confirmed/active.
	active := e.ActiveTracks("a")
	if len(active) != 1 {
		t.Fatalf("expected one active track, got %d", len(active))
	}
	if active[0].Status != model.StatusLost {
		t.Fatalf("expected over-gap track to advance to lost, got %s", active[0].Status)
	}

	// The persisted track must match the in-memory state so the watch floor
	// sees the same status.
	stored, err := s.GetTrack(context.Background(), confirmed.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != model.StatusLost {
		t.Fatalf("expected stored track to be lost, got %s", stored.Status)
	}
	if stored.Misses < 1 {
		t.Fatalf("expected stored track to record a miss, got %d", stored.Misses)
	}
}
