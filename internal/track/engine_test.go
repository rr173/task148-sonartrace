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
