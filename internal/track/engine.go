package track

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"time"

	"example.com/task148/sonartrace/internal/anomaly"
	"example.com/task148/sonartrace/internal/geometry"
	"example.com/task148/sonartrace/internal/model"
	"example.com/task148/sonartrace/internal/store"
)

type Engine struct {
	data     *store.Store
	detector *anomaly.Detector
	gate     geometry.Gate
	mu       sync.Mutex
	active   map[string][]model.Track
}

type Health struct {
	Arrays       int       `json:"arrays"`
	LoadedTracks int       `json:"loaded_tracks"`
	ActiveArrays int       `json:"active_arrays"`
	LastRecovery time.Time `json:"last_recovery"`
}

func NewEngine(data *store.Store) *Engine {
	return &Engine{data: data, detector: anomaly.NewDetector(data), gate: geometry.DefaultGate(), active: make(map[string][]model.Track)}
}

func (e *Engine) Store() *store.Store { return e.data }

func (e *Engine) HealthSnapshot(ctx context.Context) (Health, error) {
	e.mu.Lock()
	loaded := 0
	arrays := 0
	for _, items := range e.active {
		arrays++
		loaded += len(items)
	}
	e.mu.Unlock()
	count, err := e.data.CountArrays(ctx)
	if err != nil {
		return Health{}, err
	}
	return Health{Arrays: count, LoadedTracks: loaded, ActiveArrays: arrays, LastRecovery: time.Now().UTC()}, nil
}

func (e *Engine) Gate() geometry.Gate { return e.gate }

func (e *Engine) ActiveTracks(arrayID string) []model.Track {
	e.mu.Lock()
	defer e.mu.Unlock()
	items := append([]model.Track{}, e.active[arrayID]...)
	return items
}

func (e *Engine) Recover(ctx context.Context) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.active = make(map[string][]model.Track)
	arrays, err := e.data.ListArrays(ctx)
	if err != nil {
		return err
	}
	for _, a := range arrays {
		tracks, err := e.data.ListTracks(ctx, a.ID, "")
		if err != nil {
			return err
		}
		alive := make([]model.Track, 0, len(tracks))
		now := time.Now().UTC()
		for _, t := range tracks {
			if t.Status == model.StatusLost && now.Sub(t.LastSeen) > time.Duration(a.RetentionSec)*time.Second {
				t.Status = model.StatusClosed
			}
			if model.IsActive(t.Status) {
				alive = append(alive, t)
			}
		}
		e.active[a.ID] = alive
	}
	return nil
}

func (e *Engine) Ingest(ctx context.Context, o model.Observation) (model.IngestResult, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	array, err := e.data.GetArray(ctx, o.ArrayID)
	if err != nil {
		return model.IngestResult{}, err
	}
	if o.ReceivedAt.IsZero() {
		o.ReceivedAt = time.Now().UTC()
	}
	if err := o.Validate(array); err != nil {
		return model.IngestResult{}, err
	}
	if old, err := e.data.GetObservation(ctx, o.ID); err == nil {
		p, pErr := e.data.FindPointByObservation(ctx, o.ID)
		if pErr == nil {
			t, tErr := e.data.GetTrack(ctx, p.TrackID)
			if tErr == nil {
				return model.IngestResult{Observation: old, Track: &t, Duplicate: true}, nil
			}
		}
		return model.IngestResult{Observation: old, Duplicate: true}, nil
	}
	last, err := e.data.LastArrayTime(ctx, o.ArrayID)
	if err != nil {
		return model.IngestResult{}, err
	}
	if !last.IsZero() && o.ObservedAt.Before(last) {
		return model.IngestResult{}, model.ErrTimestampRewind
	}
	tracks := e.active[o.ArrayID]
	tracks = e.expireLost(array, tracks, o.ObservedAt)
	e.active[o.ArrayID] = tracks
	if o.SNR < array.MinSNR {
		review := &model.ReviewItem{Observation: o, Reason: model.ReviewLowSignal, CreatedAt: o.ReceivedAt}
		if err := e.data.CommitIngest(ctx, o, nil, nil, review, nil); err != nil {
			return model.IngestResult{}, err
		}
		return model.IngestResult{Observation: o, Review: review}, nil
	}
	best, bestScore, physical := e.choose(o, tracks)
	if physical {
		review := &model.ReviewItem{Observation: o, Reason: model.ReviewPhysicalGate, CreatedAt: o.ReceivedAt}
		if err := e.data.CommitIngest(ctx, o, nil, nil, review, nil); err != nil {
			return model.IngestResult{}, err
		}
		return model.IngestResult{Observation: o, Review: review}, nil
	}
	var t model.Track
	var previous *model.Observation
	if best == nil {
		t = model.Track{ID: newID("trk"), ArrayID: o.ArrayID, Status: model.StatusTentative, FirstSeen: o.ObservedAt, LastSeen: o.ObservedAt, LastBearingDeg: o.BearingDeg, LastRange: o.RangeMeters, LastDepth: o.DepthMeters, Hits: 1, UpdatedAt: o.ReceivedAt}
	} else {
		t = *best
		previous = e.previousObservation(ctx, t)
		t.LastSeen = o.ObservedAt
		t.LastBearingDeg = o.BearingDeg
		t.LastRange = o.RangeMeters
		t.LastDepth = o.DepthMeters
		t.Hits++
		t.Misses = 0
		t.PointCount++
		t.UpdatedAt = o.ReceivedAt
		if t.Status == model.StatusLost {
			t.Status = model.StatusConfirmed
		}
		if t.Status == model.StatusTentative && t.Hits >= 3 {
			t.Status = model.StatusConfirmed
		}
	}
	if t.PointCount == 0 {
		t.PointCount = 1
	}
	if best == nil {
		t.PointCount = 1
	}
	p := &model.TrackPoint{TrackID: t.ID, ObservationID: o.ID, Score: bestScore, CreatedAt: o.ReceivedAt}
	var events []model.AnomalyEvent
	if previous != nil {
		events = e.detector.Analyze(ctx, t, *previous, o)
	}
	if err := e.data.CommitIngest(ctx, o, &t, p, nil, events); err != nil {
		if errors.Is(err, model.ErrDuplicate) {
			return model.IngestResult{}, err
		}
		return model.IngestResult{}, err
	}
	e.replaceTrack(t)
	return model.IngestResult{Observation: o, Track: &t, Events: events}, nil
}

func (e *Engine) choose(o model.Observation, tracks []model.Track) (*model.Track, float64, bool) {
	var best *model.Track
	bestScore := -1.0
	physical := false
	for i := range tracks {
		t := tracks[i]
		// A track that has been closed (or otherwise left the active set) must never
		// absorb new observations: doing so would leave status=closed while point_count
		// and last_seen keep growing. This guards every ingest path, not just the operator
		// close, so a closed track can never be re-matched even if it lingers in the index.
		if !model.IsActive(t.Status) {
			continue
		}
		m := geometry.Estimate(t.LastBearingDeg, t.LastRange, t.LastDepth, t.LastSeen.UnixNano(), o.BearingDeg, o.RangeMeters, o.DepthMeters, o.ObservedAt.UnixNano())
		if !e.gate.Contains(m) {
			physical = true
			continue
		}
		score := e.gate.Score(m, o.SNR)
		if score > bestScore {
			copy := t
			best = &copy
			bestScore = score
		}
	}
	if best != nil {
		physical = false
	}
	return best, bestScore, physical
}

func (e *Engine) expireLost(a model.ArrayStation, tracks []model.Track, at time.Time) []model.Track {
	result := make([]model.Track, 0, len(tracks))
	for _, t := range tracks {
		if t.Status == model.StatusLost && at.Sub(t.LastSeen) > time.Duration(a.RetentionSec)*time.Second {
			t.Status = model.StatusClosed
		}
		if model.IsActive(t.Status) {
			result = append(result, t)
		}
	}
	return result
}

func (e *Engine) replaceTrack(t model.Track) {
	items := e.active[t.ArrayID]
	for i := range items {
		if items[i].ID == t.ID {
			items[i] = t
			return
		}
	}
	e.active[t.ArrayID] = append(items, t)
}

func (e *Engine) removeTrack(arrayID, trackID string) {
	items := e.active[arrayID]
	for i := range items {
		if items[i].ID == trackID {
			e.active[arrayID] = append(items[:i], items[i+1:]...)
			break
		}
	}
	if len(e.active[arrayID]) == 0 {
		delete(e.active, arrayID)
	}
}

// SetTrackStatus applies an operator-driven status change (close/confirm/recover)
// atomically: the persistent row and the in-memory active index are updated under the
// same lock that Ingest holds, so the candidate pool reflects the new state before the
// next observation is associated. Without this, a closed track would linger in active and
// keep absorbing close-by observations — leaving status=closed while point_count grows.
func (e *Engine) SetTrackStatus(ctx context.Context, id string, status model.TrackStatus) (model.Track, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	item, err := e.data.GetTrack(ctx, id)
	if err != nil {
		return model.Track{}, err
	}
	if !model.CanTransition(item.Status, status) {
		return model.Track{}, model.ErrInvalidObservation
	}
	item.Status = status
	item.UpdatedAt = time.Now().UTC()
	if err := e.data.UpdateTrack(ctx, item); err != nil {
		return model.Track{}, err
	}
	if model.IsActive(status) {
		e.replaceTrack(item)
	} else {
		e.removeTrack(item.ArrayID, item.ID)
	}
	return item, nil
}

func (e *Engine) previousObservation(ctx context.Context, t model.Track) *model.Observation {
	points, err := e.data.ListTrackPoints(ctx, t.ID, 1)
	if err != nil || len(points) == 0 {
		return nil
	}
	o, err := e.data.GetObservation(ctx, points[0].ObservationID)
	if err != nil {
		return nil
	}
	return &o
}

func newID(prefix string) string {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
	}
	return prefix + "-" + hex.EncodeToString(buf)
}
