package track

import (
	"context"
	"testing"
	"time"
	"example.com/task148/sonartrace/internal/model"
	"example.com/task148/sonartrace/internal/store"
)

func TestBug02_RecoveryPersistsExpiredLostTrack(t *testing.T) {
	db := t.TempDir()+"/sonar.db"; s, err := store.Open(db); if err != nil { t.Fatal(err) }
	a := model.ArrayStation{ID:"array-2", Name:"North", MaxRangeMeters:5000, MinSNR:1, MaxGapSeconds:10, RetentionSec:20}; if err := s.PutArray(context.Background(),a); err != nil { t.Fatal(err) }
	e := NewEngine(s); result, err := e.Ingest(context.Background(), model.Observation{ID:"obs-2",ArrayID:a.ID,ObservedAt:time.Now().UTC().Add(-time.Minute),BearingDeg:10,RangeMeters:100,DepthMeters:20,SNR:10}); if err != nil { t.Fatal(err) }
	old := *result.Track; old.Status= model.StatusLost; old.LastSeen=time.Now().UTC().Add(-time.Minute); if err := s.UpdateTrack(context.Background(),old); err != nil { t.Fatal(err) }
	if err := e.Recover(context.Background()); err != nil { t.Fatal(err) }; got, err := s.GetTrack(context.Background(),old.ID); if err != nil { t.Fatal(err) }; if got.Status != model.StatusClosed { t.Fatalf("database status after recovery=%s",got.Status) }
}
