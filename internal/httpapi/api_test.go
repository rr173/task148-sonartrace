package httpapi

import (
	"example.com/task148/sonartrace/internal/store"
	"example.com/task148/sonartrace/internal/track"
	"net/http/httptest"
	"testing"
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
