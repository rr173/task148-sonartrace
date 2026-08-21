package store

import (
	"context"
	"testing"
	"time"
	"example.com/task148/sonartrace/internal/model"
)

func TestBug05_ReviewWindowUsesObservationTime(t *testing.T) {
	s,err:=Open("file:bug05?mode=memory&cache=shared");if err!=nil{t.Fatal(err)};defer s.Close();a:=model.ArrayStation{ID:"array-5",Name:"North",MaxRangeMeters:5000,MinSNR:20,MaxGapSeconds:10,RetentionSec:60};if err:=s.PutArray(context.Background(),a);err!=nil{t.Fatal(err)};observed:=time.Unix(500,0).UTC();received:=time.Unix(900,0).UTC();o:=model.Observation{ID:"obs-5",ArrayID:a.ID,ObservedAt:observed,BearingDeg:10,RangeMeters:100,DepthMeters:20,SNR:1,ReceivedAt:received};review:=model.ReviewItem{Observation:o,Reason:model.ReviewLowSignal,CreatedAt:received};if err:=s.CommitIngest(context.Background(),o,nil,nil,&review,nil);err!=nil{t.Fatal(err)};items,err:=s.ListReviews(context.Background(),observed.Add(-time.Second),observed.Add(time.Second),10);if err!=nil{t.Fatal(err)};if len(items)!=1{t.Fatalf("reviews in observed-time window=%d",len(items))}
}
