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
	n, err := engine.data.CloseExpired(ctx, before)
	if err != nil {
		return n, err
	}
	// CloseExpired flips status=closed in the database without touching the in-memory
	// active index. Reconcile the two so the swept tracks leave the candidate pool now;
	// otherwise they'd keep absorbing close-by observations until the next ingest/reload,
	// leaving status=closed while point_count keeps growing.
	if n == 0 {
		return n, nil
	}
	engine.mu.Lock()
	defer engine.mu.Unlock()
	for arrayID := range engine.active {
		tracks, err := engine.data.ListTracks(ctx, arrayID, "")
		if err != nil {
			return n, err
		}
		alive := make([]model.Track, 0, len(tracks))
		for _, t := range tracks {
			if model.IsActive(t.Status) {
				alive = append(alive, t)
			}
		}
		if len(alive) == 0 {
			delete(engine.active, arrayID)
		} else {
			engine.active[arrayID] = alive
		}
	}
	return n, nil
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
