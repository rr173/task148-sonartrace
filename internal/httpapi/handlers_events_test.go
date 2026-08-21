package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"example.com/task148/sonartrace/internal/httpapi"
	"example.com/task148/sonartrace/internal/model"
	"example.com/task148/sonartrace/internal/store"
	"example.com/task148/sonartrace/internal/track"
)

// TestReviewAndExportByObservedTime reproduces the bug where observations that
// occurred inside an export window but were ingested (received) slightly after
// the window's end were dropped. The duty operator exports by observed time, so
// such a late-arriving observation must be included; received_at is kept for
// audit only.
func TestReviewAndExportByObservedTime(t *testing.T) {
	ctx := context.Background()
	data, err := store.Open("file:reviewbug?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer data.Close()
	engine := track.NewEngine(data)
	if err := engine.Recover(ctx); err != nil {
		t.Fatalf("recover: %v", err)
	}
	api := httpapi.New(data, engine, "test")
	server := httptest.NewServer(api.Handler())
	defer server.Close()

	array := model.ArrayStation{
		ID: "array-rb", Name: "North", Latitude: 1, Longitude: 1,
		MaxRangeMeters: 8000, MinSNR: 4, MaxGapSeconds: 45, RetentionSec: 300,
	}
	post(t, server.Client(), server.URL+"/arrays", array, http.StatusCreated)

	// Two observations were observed inside the window but only received at
	// tRecv, well after the window's end (tTo). The rewind guard keys off
	// observed_at, so ingest in observed_at order: seed (09:58), review (10:00),
	// tracked (10:00:01).
	tObs := time.Date(2026, 8, 21, 10, 0, 0, 0, time.UTC)   // inside window
	tRecv := time.Date(2026, 8, 21, 11, 30, 0, 0, time.UTC) // well after window end
	tTo := time.Date(2026, 8, 21, 10, 5, 0, 0, time.UTC)    // window end
	tFrom := tObs.Add(-time.Minute)                         // window start

	seed := model.Observation{
		ID: "obs-seed", ArrayID: array.ID, ObservedAt: tObs.Add(-10 * time.Second),
		BearingDeg: 12, RangeMeters: 990, DepthMeters: 80, SNR: 20,
		ReceivedAt: tObs.Add(-10 * time.Second),
	}
	post(t, server.Client(), server.URL+"/observations", seed, http.StatusCreated)

	// Low-signal observation triggers a review; observed inside window, received after.
	obs := model.Observation{
		ID: "obs-late", ArrayID: array.ID, ObservedAt: tObs,
		BearingDeg: 10, RangeMeters: 1000, DepthMeters: 80, SNR: 1, // SNR 1 < MinSNR 4 -> review
		ReceivedAt: tRecv,
	}
	post(t, server.Client(), server.URL+"/observations", obs, http.StatusCreated)

	// Tracked observation (SNR above threshold); observed inside window, received after.
	// Its track point must be exported by observed_at, not by created_at (receive time).
	tracked := model.Observation{
		ID: "obs-tracked", ArrayID: array.ID, ObservedAt: tObs.Add(time.Second),
		BearingDeg: 13, RangeMeters: 1000, DepthMeters: 80, SNR: 20,
		ReceivedAt: tRecv,
	}
	post(t, server.Client(), server.URL+"/observations", tracked, http.StatusCreated)

	// Reviews list within [tFrom, tTo] (by observed time). Before the fix this
	// filtered on reviews.created_at == received_at == tRecv, dropping the row.
	var reviews []model.ReviewItem
	get(t, server.Client(), server.URL+"/reviews?from="+rfc(tFrom)+"&to="+rfc(tTo), &reviews)
	r, ok := findByObsID(reviews, obs.ID)
	if !ok {
		t.Fatalf("expected review for %s in window (by observed_at); got %d reviews: %+v", obs.ID, len(reviews), reviewIDs(reviews))
	}
	if !r.ObservedAt.Equal(tObs) {
		t.Errorf("review observed_at = %v, want %v", r.ObservedAt, tObs)
	}
	if !r.CreatedAt.Equal(tRecv) {
		t.Errorf("review created_at (audit) = %v, want %v (received_at)", r.CreatedAt, tRecv)
	}

	// Export window must also surface the (audited) receive time while including
	// the row by observed time. (array_id is required so the export lists the
	// track for that array.)
	var win model.WindowResult
	get(t, server.Client(), server.URL+"/export/window?array_id="+array.ID+"&from="+rfc(tFrom)+"&to="+rfc(tTo), &win)
	wr, ok := findByObsID(win.Reviews, obs.ID)
	if !ok {
		t.Fatalf("expected export to contain review for %s; got %d reviews", obs.ID, len(win.Reviews))
	}
	if !wr.CreatedAt.Equal(tRecv) {
		t.Errorf("export review created_at (audit) = %v, want %v", wr.CreatedAt, tRecv)
	}
	// The late-arriving tracked observation's point (observed inside window,
	// received after) must be exported — it would be dropped by a created_at
	// filter since its created_at == tRecv is outside [tFrom, tTo].
	wp, ok := findPointByObsID(win.Points, tracked.ID)
	if !ok {
		t.Fatalf("expected export to contain track point for %s; got %d points: %+v", tracked.ID, len(win.Points), pointObsIDs(win.Points))
	}
	if !wp.CreatedAt.Equal(tRecv) {
		t.Errorf("export point created_at (audit) = %v, want %v", wp.CreatedAt, tRecv)
	}

	// A query deliberately filtered to the receive-time window must return
	// nothing — proving we select by observed_at and received_at is audit-only.
	var empty []model.ReviewItem
	get(t, server.Client(), server.URL+"/reviews?from="+rfc(tRecv.Add(-time.Second))+"&to="+rfc(tRecv.Add(time.Second)), &empty)
	if len(empty) != 0 {
		t.Fatalf("expected no reviews when window covers only receive time, got %d", len(empty))
	}
}

func findByObsID(items []model.ReviewItem, id string) (model.ReviewItem, bool) {
	for _, v := range items {
		if v.ID == id {
			return v, true
		}
	}
	return model.ReviewItem{}, false
}

func findPointByObsID(items []model.TrackPoint, obsID string) (model.TrackPoint, bool) {
	for _, p := range items {
		if p.ObservationID == obsID {
			return p, true
		}
	}
	return model.TrackPoint{}, false
}

func reviewIDs(items []model.ReviewItem) []string {
	out := make([]string, len(items))
	for i, v := range items {
		out[i] = v.ID
	}
	return out
}

func pointObsIDs(items []model.TrackPoint) []string {
	out := make([]string, len(items))
	for i, p := range items {
		out[i] = p.ObservationID
	}
	return out
}

func rfc(t time.Time) string {
	b, _ := t.MarshalText()
	return string(b)
}

func post(t *testing.T, c *http.Client, url string, body any, want int) {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req, err := http.NewRequest(http.MethodPost, url, &buf)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != want {
		t.Fatalf("POST %s: status %d, want %d", url, resp.StatusCode, want)
	}
}

func get(t *testing.T, c *http.Client, url string, out any) {
	t.Helper()
	resp, err := c.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s: status %d", url, resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		t.Fatal(err)
	}
}
