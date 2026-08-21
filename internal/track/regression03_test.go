package track

import (
	"context"
	"testing"
	"time"
	"example.com/task148/sonartrace/internal/model"
	"example.com/task148/sonartrace/internal/store"
)

func TestBug03_MaxArrayGapMarksTrackLostBeforeReview(t *testing.T) {
	s, err := store.Open("file:bug03?mode=memory&cache=shared"); if err != nil { t.Fatal(err) }; defer s.Close()
	a:=model.ArrayStation{ID:"array-3",Name:"North",MaxRangeMeters:5000,MinSNR:20,MaxGapSeconds:5,RetentionSec:60};if err:=s.PutArray(context.Background(),a);err!=nil{t.Fatal(err)};e:=NewEngine(s);base:=time.Unix(200,0).UTC()
	first,err:=e.Ingest(context.Background(),model.Observation{ID:"obs-31",ArrayID:a.ID,ObservedAt:base,BearingDeg:10,RangeMeters:100,DepthMeters:20,SNR:30});if err!=nil{t.Fatal(err)}
	result,err:=e.Ingest(context.Background(),model.Observation{ID:"obs-32",ArrayID:a.ID,ObservedAt:base.Add(20*time.Second),BearingDeg:10,RangeMeters:100,DepthMeters:20,SNR:1});if err!=nil{t.Fatal(err)};if result.Review==nil{t.Fatal("low-signal observation was not placed in review")};got,err:=s.GetTrack(context.Background(),first.Track.ID);if err!=nil{t.Fatal(err)};if got.Status!=model.StatusLost{t.Fatalf("status after max-gap review=%s",got.Status)}
}
