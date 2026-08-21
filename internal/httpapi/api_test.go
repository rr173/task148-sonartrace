package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"example.com/task148/sonartrace/internal/model"
	"example.com/task148/sonartrace/internal/store"
	"example.com/task148/sonartrace/internal/track"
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

// TestTrackSummaryIsolatesReviewsAcrossArrays guards against a summary for a
// track on one array counting pending-review observations produced by a
// different array. The summary's review_count must reflect only the track's
// own array so the watch keeper is not misled about review pressure.
func TestTrackSummaryIsolatesReviewsAcrossArrays(t *testing.T) {
	s, err := store.Open("file:summaryapi?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	api := New(s, track.NewEngine(s), "test")
	ctx := context.Background()

	alpha := model.ArrayStation{ID: "alpha", Name: "Alpha", MaxRangeMeters: 10000, MinSNR: 2, MaxGapSeconds: 30, RetentionSec: 100}
	bravo := model.ArrayStation{ID: "bravo", Name: "Bravo", MaxRangeMeters: 10000, MinSNR: 2, MaxGapSeconds: 30, RetentionSec: 100}
	for _, a := range []model.ArrayStation{alpha, bravo} {
		req := httptest.NewRequest("POST", "/arrays", encodeBody(t, a))
		if rec := doRequest(api, req); rec.Code != 201 {
			t.Fatalf("create array %s: %d", a.ID, rec.Code)
		}
	}

	// Two clean hits on alpha form a track; no reviews expected on alpha yet.
	base := time.Now().UTC().Truncate(time.Second)
	for i := 0; i < 2; i++ {
		o := model.Observation{ID: "a-" + string(rune('a'+i)), ArrayID: alpha.ID, ObservedAt: base.Add(time.Duration(i) * time.Second), BearingDeg: 10, RangeMeters: 100, DepthMeters: 10, SNR: 10}
		req := httptest.NewRequest("POST", "/observations", encodeBody(t, o))
		if rec := doRequest(api, req); rec.Code != 201 {
			t.Fatalf("ingest alpha: %d", rec.Code)
		}
	}

	// A low-signal observation on bravo routes to the review queue for bravo.
	lo := model.Observation{ID: "b-low", ArrayID: bravo.ID, ObservedAt: base.Add(2 * time.Second), BearingDeg: 5, RangeMeters: 100, DepthMeters: 10, SNR: 0}
	req := httptest.NewRequest("POST", "/observations", encodeBody(t, lo))
	if rec := doRequest(api, req); rec.Code != 201 {
		t.Fatalf("ingest bravo review: %d", rec.Code)
	}

	// Pending review count across all arrays should include bravo's entry.
	all, err := s.CountReviews(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if all != 1 {
		t.Fatalf("global review count: got %d want 1", all)
	}

	var tracks []model.Track
	req = httptest.NewRequest("GET", "/tracks?array_id="+alpha.ID, nil)
	decodeBody(t, doRequest(api, req), &tracks)
	if len(tracks) != 1 {
		t.Fatalf("alpha tracks: %d", len(tracks))
	}

	var summary model.TrackSummary
	req = httptest.NewRequest("GET", "/tracks/"+tracks[0].ID+"/summary", nil)
	decodeBody(t, doRequest(api, req), &summary)
	if summary.ReviewCount != 0 {
		t.Fatalf("alpha summary review_count: got %d want 0 (bravo's review leaked across arrays)", summary.ReviewCount)
	}

	// Sanity: a summary on bravo's side is the one carrying the review.
	var bravoTracks []model.Track
	req = httptest.NewRequest("GET", "/tracks?array_id="+bravo.ID, nil)
	decodeBody(t, doRequest(api, req), &bravoTracks)
	if len(bravoTracks) != 0 {
		// bravo's low-signal observation is review-only, no track is expected
		t.Fatalf("bravo tracks: got %d, want 0", len(bravoTracks))
	}
}

func doRequest(api *API, req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	api.Handler().ServeHTTP(rec, req)
	return rec
}

func encodeBody(t *testing.T, v any) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(v); err != nil {
		t.Fatal(err)
	}
	return &buf
}

func decodeBody(t *testing.T, rec *httptest.ResponseRecorder, v any) {
	t.Helper()
	if rec.Code != 200 {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if err := json.NewDecoder(rec.Body).Decode(v); err != nil {
		t.Fatal(err)
	}
}
