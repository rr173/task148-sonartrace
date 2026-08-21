package httpapi

import (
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

func TestBug01_ListTracksWithoutArrayFilter(t *testing.T) {
	s, err := store.Open("file:bug01?mode=memory&cache=shared"); if err != nil { t.Fatal(err) }; defer s.Close()
	a := model.ArrayStation{ID:"array-1", Name:"North", MaxRangeMeters:5000, MinSNR:1, MaxGapSeconds:30, RetentionSec:120}; if err := s.PutArray(context.Background(), a); err != nil { t.Fatal(err) }
	e := track.NewEngine(s); if _, err := e.Ingest(context.Background(), model.Observation{ID:"obs-1", ArrayID:a.ID, ObservedAt:time.Unix(100,0).UTC(), BearingDeg:10, RangeMeters:100, DepthMeters:20, SNR:10}); err != nil { t.Fatal(err) }
	api := New(s, e, "test"); rr := httptest.NewRecorder(); req := httptest.NewRequest(http.MethodGet, "/tracks", nil); api.Handler().ServeHTTP(rr, req); if rr.Code != http.StatusOK { t.Fatalf("status=%d body=%s", rr.Code, rr.Body.String()) }
	var tracks []model.Track; if err := json.Unmarshal(rr.Body.Bytes(), &tracks); err != nil { t.Fatal(err) }; if len(tracks) != 1 { t.Fatalf("unfiltered list returned %d tracks", len(tracks)) }
}
