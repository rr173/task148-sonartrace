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

// TestExpireClosesUnfinishedTracks ensures that an unfinished track (tentative,
// never hit again) is closed once it ages past the array's retention window —
// not only tracks that already entered the lost state. This guards against
// tentative tracks being retained forever and resurfacing in the active set
// after a restart.
func TestExpireClosesUnfinishedTracks(t *testing.T) {
	s, err := store.Open("file:enginetestexpire?mode=memory&cache=shared")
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
	if _, err := e.Ingest(context.Background(), model.Observation{ID: "o0", ArrayID: "a", ObservedAt: base, BearingDeg: 10, RangeMeters: 100, DepthMeters: 10, SNR: 10}); err != nil {
		t.Fatal(err)
	}
	active := e.ActiveTracks("a")
	if len(active) != 1 || active[0].Status != model.StatusTentative {
		t.Fatalf("expected one tentative track, got %#v", active)
	}
	staleID := active[0].ID
	// A later observation far beyond retention evicts the stale tentative track.
	if _, err := e.Ingest(context.Background(), model.Observation{ID: "o1", ArrayID: "a", ObservedAt: base.Add(time.Duration(a.RetentionSec+1) * time.Second), BearingDeg: 200, RangeMeters: 9000, DepthMeters: 10, SNR: 10}); err != nil {
		t.Fatal(err)
	}
	for _, tr := range e.ActiveTracks("a") {
		if tr.ID == staleID {
			t.Fatalf("expected stale tentative track evicted from active set, still present: %#v", tr)
		}
	}
	// The stale track must be persisted as closed so a restart does not resurrect it.
	stored, err := s.GetTrack(context.Background(), staleID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != model.StatusClosed {
		t.Fatalf("expected stale track closed in store, got %s", stored.Status)
	}
	// A restart must leave it out of the active set.
	if err := e.Recover(context.Background()); err != nil {
		t.Fatal(err)
	}
	for _, tr := range e.ActiveTracks("a") {
		if tr.ID == staleID {
			t.Fatalf("expected stale track absent from active set after recover, still present: %#v", tr)
		}
	}
}

func TestRecoverClosesUnfinishedTracks(t *testing.T) {
	s, err := store.Open("file:enginetestrecover?mode=memory&cache=shared")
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
	// Seed a tentative track, then age it past retention directly in the store.
	if _, err := e.Ingest(context.Background(), model.Observation{ID: "r0", ArrayID: "a", ObservedAt: base, BearingDeg: 10, RangeMeters: 100, DepthMeters: 10, SNR: 10}); err != nil {
		t.Fatal(err)
	}
	active := e.ActiveTracks("a")
	if len(active) != 1 || active[0].Status != model.StatusTentative {
		t.Fatalf("expected one tentative track, got %#v", active)
	}
	stale := active[0]
	stale.FirstSeen = base.Add(-time.Hour)
	stale.LastSeen = base.Add(-time.Hour)
	stale.UpdatedAt = base.Add(-time.Hour)
	if err := s.UpdateTrack(context.Background(), stale); err != nil {
		t.Fatal(err)
	}
	// Recover simulates a restart: the aged tentative track must be closed and
	// excluded from the active set rather than reloaded as-is.
	if err := e.Recover(context.Background()); err != nil {
		t.Fatal(err)
	}
	for _, tr := range e.ActiveTracks("a") {
		if tr.ID == stale.ID {
			t.Fatalf("expected stale tentative track absent after recover, still present: %#v", tr)
		}
	}
	updated, err := s.GetTrack(context.Background(), stale.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != model.StatusClosed {
		t.Fatalf("expected stale track persisted as closed, got %s", updated.Status)
	}
}
