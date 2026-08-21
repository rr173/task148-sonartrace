package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"example.com/task148/sonartrace/internal/model"
	"example.com/task148/sonartrace/internal/store"
	"example.com/task148/sonartrace/internal/track"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHealthAndVersion(t *testing.T) {
	s, err := store.Open("file:apitest?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	api := New(s, track.NewEngine(s), "test")
	for _, path := range []string{"/healthz", "/readyz", "/version"} {
		r := httptest.NewRecorder()
		req := httptest.NewRequest("GET", path, nil)
		api.Handler().ServeHTTP(r, req)
		if r.Code != 200 {
			t.Fatalf("%s: %d", path, r.Code)
		}
	}
}

func TestWindowRejectsReverseRange(t *testing.T) {
	s, err := store.Open("file:windowapi?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	api := New(s, track.NewEngine(s), "test")
	r := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/export/window?from=2025-01-02T00:00:00Z&to=2025-01-01T00:00:00Z", nil)
	api.Handler().ServeHTTP(r, req)
	if r.Code != 500 {
		t.Fatalf("got %d", r.Code)
	}
}

func TestExportWindowExcludesTracksOutsideWindow(t *testing.T) {
	s, err := store.Open("file:exportwindow?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	if err := s.PutArray(ctx, model.ArrayStation{ID: "arr", Name: "A", MaxRangeMeters: 1000, MinSNR: 2, MaxGapSeconds: 10, RetentionSec: 100}); err != nil {
		t.Fatal(err)
	}
	windowStart := time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC)
	windowEnd := windowStart.Add(time.Hour)
	// A track that only ever existed before the window: a point well outside it.
	oldObs := model.Observation{ID: "obs-old", ArrayID: "arr", ObservedAt: windowStart.Add(-24 * time.Hour), BearingDeg: 10, RangeMeters: 100, DepthMeters: 10, SNR: 20, ReceivedAt: windowStart.Add(-24 * time.Hour)}
	oldTrack := model.Track{ID: "trk-old", ArrayID: "arr", Status: model.StatusClosed, FirstSeen: oldObs.ObservedAt, LastSeen: oldObs.ObservedAt, Hits: 1, PointCount: 1, UpdatedAt: oldObs.ReceivedAt}
	oldPoint := model.TrackPoint{TrackID: "trk-old", ObservationID: "obs-old", Score: 1, CreatedAt: oldObs.ReceivedAt}
	if err := s.CommitIngest(ctx, oldObs, &oldTrack, &oldPoint, nil, nil); err != nil {
		t.Fatal(err)
	}
	// A track with a point and an anomaly inside the window.
	inObs := model.Observation{ID: "obs-in", ArrayID: "arr", ObservedAt: windowStart.Add(10 * time.Minute), BearingDeg: 20, RangeMeters: 200, DepthMeters: 20, SNR: 20, ReceivedAt: windowStart.Add(10 * time.Minute)}
	inTrack := model.Track{ID: "trk-in", ArrayID: "arr", Status: model.StatusConfirmed, FirstSeen: inObs.ObservedAt, LastSeen: inObs.ObservedAt, Hits: 1, PointCount: 1, UpdatedAt: inObs.ReceivedAt}
	inPoint := model.TrackPoint{TrackID: "trk-in", ObservationID: "obs-in", Score: 1, CreatedAt: inObs.ReceivedAt}
	inEvent := model.AnomalyEvent{ID: "anom-in", TrackID: "trk-in", Kind: "speed_spike", Severity: model.SeverityCritical, ObservedAt: inObs.ObservedAt, Evidence: "horizontal_speed=30", CreatedAt: inObs.ReceivedAt}
	if err := s.CommitIngest(ctx, inObs, &inTrack, &inPoint, nil, []model.AnomalyEvent{inEvent}); err != nil {
		t.Fatal(err)
	}
	api := New(s, track.NewEngine(s), "test")
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/export/window?array_id=arr&from="+windowStart.Format(time.RFC3339Nano)+"&to="+windowEnd.Format(time.RFC3339Nano), nil)
	api.Handler().ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	var result model.WindowResult
	if err := json.NewDecoder(bytes.NewReader(rec.Body.Bytes())).Decode(&result); err != nil {
		t.Fatal(err)
	}
	// Only the track with in-window evidence should be exported.
	if len(result.Tracks) != 1 || result.Tracks[0].ID != "trk-in" {
		ids := make([]string, 0, len(result.Tracks))
		for _, t := range result.Tracks {
			ids = append(ids, t.ID)
		}
		t.Fatalf("exported tracks = %v, want [trk-in]", ids)
	}
	if len(result.Points) != 1 || result.Points[0].TrackID != "trk-in" {
		t.Fatalf("points = %+v, want only trk-in point", result.Points)
	}
	if len(result.Anomalies) != 1 || result.Anomalies[0].ID != "anom-in" {
		t.Fatalf("anomalies = %+v, want [anom-in]", result.Anomalies)
	}
}
