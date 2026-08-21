package store

import (
	"context"
	"database/sql"
	"testing"
	"time"
	"example.com/task148/sonartrace/internal/model"
)

func TestBug04_DistinctAnomaliesAtSameTimestampAreRetained(t *testing.T) {
	s,err:=Open("file:bug04?mode=memory&cache=shared");if err!=nil{t.Fatal(err)};defer s.Close();now:=time.Unix(400,0).UTC();if err:=s.PutArray(context.Background(),model.ArrayStation{ID:"array-4",Name:"North",MaxRangeMeters:5000,MinSNR:1,MaxGapSeconds:30,RetentionSec:120});err!=nil{t.Fatal(err)};seed:=model.Track{ID:"track-4",ArrayID:"array-4",Status:model.StatusConfirmed,FirstSeen:now,LastSeen:now,UpdatedAt:now};if err:=s.WithTx(context.Background(),func(tx *sql.Tx)error{return insertTrack(context.Background(),tx,seed)});err!=nil{t.Fatal(err)};events:=[]model.AnomalyEvent{{ID:"event-a",TrackID:"track-4",Kind:"speed_spike",Severity:model.SeverityCritical,ObservedAt:now,CreatedAt:now},{ID:"event-b",TrackID:"track-4",Kind:"speed_spike",Severity:model.SeverityCritical,ObservedAt:now,CreatedAt:now}}
	for _,event:=range events{err=s.WithTx(context.Background(),func(tx *sql.Tx)error{return insertAnomaly(context.Background(),tx,event)});if err!=nil{t.Fatal(err)}}
	items,err:=s.ListAnomalies(context.Background(),"track-4",nil,10);if err!=nil{t.Fatal(err)};if len(items)!=2{t.Fatalf("same-timestamp anomalies=%d",len(items))}
}
