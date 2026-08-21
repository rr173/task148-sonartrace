package track

import (
	"context"
	"fmt"
	"sort"
	"time"

	"example.com/task148/sonartrace/internal/geometry"
	"example.com/task148/sonartrace/internal/model"
)

type Candidate struct {
	Track  model.Track
	Score  float64
	Motion geometry.Motion
}

func RankCandidates(o model.Observation, tracks []model.Track, gate geometry.Gate) []Candidate {
	result := make([]Candidate, 0, len(tracks))
	for _, t := range tracks {
		m := geometry.Estimate(t.LastBearingDeg, t.LastRange, t.LastDepth, t.LastSeen.UnixNano(), o.BearingDeg, o.RangeMeters, o.DepthMeters, o.ObservedAt.UnixNano())
		if gate.Contains(m) {
			result = append(result, Candidate{Track: t, Score: gate.Score(m, o.SNR), Motion: m})
		}
	}
	sort.SliceStable(result, func(i, j int) bool { return result[i].Score > result[j].Score })
	return result
}

func CandidateExplanation(c Candidate) string {
	return fmt.Sprintf("track=%s score=%.4f speed=%.3f depth=%.3f", c.Track.ID, c.Score, c.Motion.HorizontalSpeed, c.Motion.VerticalSpeed)
}

func TrackAge(t model.Track, now time.Time) time.Duration { return now.Sub(t.FirstSeen) }

func IsRetriableGap(t model.Track, at time.Time, retention time.Duration) bool {
	return t.Status == model.StatusLost && at.Sub(t.LastSeen) <= retention
}

func LoadCandidates(ctx context.Context, engine *Engine, arrayID string) ([]model.Track, error) {
	return engine.data.ListTracks(ctx, arrayID, "")
}
