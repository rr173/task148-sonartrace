package track

import (
	"context"
	"testing"
	"time"
	"example.com/task148/sonartrace/internal/model"
	"example.com/task148/sonartrace/internal/store"
)

func TestBug08_AmbiguousAssociationGoesToReview(t *testing.T){s,err:=store.Open("file:bug08?mode=memory&cache=shared");if err!=nil{t.Fatal(err)};defer s.Close();a:=model.ArrayStation{ID:"array-8",Name:"North",MaxRangeMeters:5000,MinSNR:1,MaxGapSeconds:30,RetentionSec:120};if err:=s.PutArray(context.Background(),a);err!=nil{t.Fatal(err)};e:=NewEngine(s);base:=time.Unix(800,0).UTC();if _,err:=e.Ingest(context.Background(),model.Observation{ID:"obs-81",ArrayID:a.ID,ObservedAt:base,BearingDeg:0,RangeMeters:10,DepthMeters:20,SNR:10});err!=nil{t.Fatal(err)};seedTrack:=model.Track{ID:"track-82",ArrayID:a.ID,Status:model.StatusTentative,FirstSeen:base,LastSeen:base,LastBearingDeg:160,LastRange:10,LastDepth:20,Hits:1,PointCount:1,UpdatedAt:base};seedPoint:=model.TrackPoint{TrackID:seedTrack.ID,ObservationID:"obs-82",Score:1,CreatedAt:base};seedObs:=model.Observation{ID:"obs-82",ArrayID:a.ID,ObservedAt:base,BearingDeg:160,RangeMeters:10,DepthMeters:20,SNR:10,ReceivedAt:base};if err:=s.CommitIngest(context.Background(),seedObs,&seedTrack,&seedPoint,nil,nil);err!=nil{t.Fatal(err)};if err:=e.Recover(context.Background());err!=nil{t.Fatal(err)};result,err:=e.Ingest(context.Background(),model.Observation{ID:"obs-83",ArrayID:a.ID,ObservedAt:base.Add(time.Second),BearingDeg:80,RangeMeters:10,DepthMeters:20,SNR:10});if err!=nil{t.Fatal(err)};if result.Review==nil{t.Fatal("equally plausible tracks were resolved arbitrarily")};if result.Track!=nil{t.Fatal("ambiguous observation changed a track")}}
