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

// seedTrack inserts an observation and a brand-new track bound to it, so the
// engine has a candidate with exactly the supplied kinematic state. This mirrors
// what Ingest would produce for a fresh detection without depending on engine
// tie-breaking for the seed itself.
func seedTrack(t *testing.T, ctx context.Context, e *Engine, arrayID, obsID, trackID string, at time.Time, bearing, rng, depth, snr float64) model.Track {
	t.Helper()
	o := model.Observation{ID: obsID, ArrayID: arrayID, ObservedAt: at, BearingDeg: bearing, RangeMeters: rng, DepthMeters: depth, SNR: snr, ReceivedAt: at}
	track := model.Track{ID: trackID, ArrayID: arrayID, Status: model.StatusConfirmed, FirstSeen: at, LastSeen: at, LastBearingDeg: bearing, LastRange: rng, LastDepth: depth, Hits: 3, Misses: 0, PointCount: 3, UpdatedAt: at}
	point := model.TrackPoint{TrackID: trackID, ObservationID: obsID, Score: 0.5, CreatedAt: at}
	if err := e.Store().CommitIngest(ctx, o, &track, &point, nil, nil); err != nil {
		t.Fatalf("seed track %s: %v", trackID, err)
	}
	e.active[arrayID] = append(e.active[arrayID], track)
	return track
}

func TestAmbiguousAssignmentDefersToReview(t *testing.T) {
	ctx := context.Background()
	s, err := store.Open("file:enginetest-ambiguous?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	a := model.ArrayStation{ID: "a", Name: "A", MaxRangeMeters: 10000, MinSNR: 2, MaxGapSeconds: 30, RetentionSec: 100}
	if err := s.PutArray(ctx, a); err != nil {
		t.Fatal(err)
	}
	e := NewEngine(s)
	if err := e.Recover(ctx); err != nil {
		t.Fatal(err)
	}

	// Two candidate tracks with identical kinematic state. A new observation that
	// is physically reachable from both will therefore produce the same motion
	// estimate and, because SNR is shared, the same association score.
	base := time.Now().UTC()
	seedTrack(t, ctx, e, "a", "seed-1", "trk-left", base, 10, 1000, 50, 30)
	seedTrack(t, ctx, e, "a", "seed-2", "trk-right", base, 10, 1000, 50, 30)

	leftBefore, _ := s.GetTrack(ctx, "trk-left")
	rightBefore, _ := s.GetTrack(ctx, "trk-right")

	// New observation advances 5s along the same bearing/range/depth line, well
	// within the physical gate for both candidates.
	amb := model.Observation{ID: "amb", ArrayID: "a", ObservedAt: base.Add(5 * time.Second), BearingDeg: 10, RangeMeters: 1010, DepthMeters: 50, SNR: 30, ReceivedAt: base.Add(5 * time.Second)}
	res, err := e.Ingest(ctx, amb)
	if err != nil {
		t.Fatalf("ingest ambiguous: %v", err)
	}

	// The observation must not be bound to a track: ownership is indeterminate.
	if res.Track != nil {
		t.Fatalf("expected no track assignment, got %s", res.Track.ID)
	}
	if res.Review == nil || res.Review.Reason != model.ReviewAmbiguous {
		t.Fatalf("expected ambiguous review, got %+v", res.Review)
	}

	// Neither candidate may be rewritten: state, hits and point count unchanged.
	leftAfter, _ := s.GetTrack(ctx, "trk-left")
	rightAfter, _ := s.GetTrack(ctx, "trk-right")
	if leftAfter != leftBefore {
		t.Fatalf("left track mutated:\nbefore=%+v\nafter =%+v", leftBefore, leftAfter)
	}
	if rightAfter != rightBefore {
		t.Fatalf("right track mutated:\nbefore=%+v\nafter =%+v", rightBefore, rightAfter)
	}

	// The observation was recorded but must not be bound to any track point.
	if _, err := s.GetObservation(ctx, "amb"); err != nil {
		t.Fatalf("ambiguous observation not stored: %v", err)
	}
	if _, err := s.FindPointByObservation(ctx, "amb"); err == nil {
		t.Fatal("ambiguous observation was bound to a track point")
	}
}
