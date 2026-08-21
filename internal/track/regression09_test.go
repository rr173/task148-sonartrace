package track

import (
	"context"
	"testing"
	"time"
	"example.com/task148/sonartrace/internal/model"
	"example.com/task148/sonartrace/internal/store"
)

func TestBug09_CloseExpiredAlsoClosesTentativeTracks(t *testing.T){s,err:=store.Open("file:bug09?mode=memory&cache=shared");if err!=nil{t.Fatal(err)};defer s.Close();a:=model.ArrayStation{ID:"array-9",Name:"North",MaxRangeMeters:5000,MinSNR:1,MaxGapSeconds:10,RetentionSec:60};if err:=s.PutArray(context.Background(),a);err!=nil{t.Fatal(err)};e:=NewEngine(s);result,err:=e.Ingest(context.Background(),model.Observation{ID:"obs-9",ArrayID:a.ID,ObservedAt:time.Unix(900,0).UTC(),BearingDeg:10,RangeMeters:100,DepthMeters:20,SNR:10});if err!=nil{t.Fatal(err)};n,err:=CloseStaleTracks(context.Background(),e,time.Unix(901,0).UTC());if err!=nil{t.Fatal(err)};if n!=1{t.Fatalf("closed rows=%d",n)};got,err:=s.GetTrack(context.Background(),result.Track.ID);if err!=nil{t.Fatal(err)};if got.Status!=model.StatusClosed{t.Fatalf("status=%s",got.Status)}}
