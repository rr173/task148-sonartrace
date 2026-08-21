package track

import (
	"context"
	"example.com/task148/sonartrace/internal/model"
	"time"
)

func RecoverableTracks(tracks []model.Track, now time.Time, retention time.Duration) []model.Track {
	result := make([]model.Track, 0)
	for _, t := range tracks {
		if model.IsActive(t.Status) && (t.Status != model.StatusLost || now.Sub(t.LastSeen) <= retention) {
			result = append(result, t)
		}
	}
	return result
}

func CloseStaleTracks(ctx context.Context, engine *Engine, before time.Time) (int64, error) {
	return engine.data.CloseExpired(ctx, before)
}

func StateCounts(tracks []model.Track) map[model.TrackStatus]int {
	result := map[model.TrackStatus]int{}
	for _, t := range tracks {
		result[t.Status]++
	}
	return result
}

func MergeRecovered(existing, fresh []model.Track) []model.Track {
	result := append([]model.Track{}, existing...)
	seen := map[string]bool{}
	for _, t := range result {
		seen[t.ID] = true
	}
	for _, t := range fresh {
		if !seen[t.ID] {
			result = append(result, t)
		}
	}
	return result
}
