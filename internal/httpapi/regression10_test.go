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

func TestBug10_ExportWindowExcludesTracksOutsideWindow(t *testing.T){s,err:=store.Open("file:bug10?mode=memory&cache=shared");if err!=nil{t.Fatal(err)};defer s.Close();a:=model.ArrayStation{ID:"array-10",Name:"North",MaxRangeMeters:5000,MinSNR:1,MaxGapSeconds:30,RetentionSec:120};if err:=s.PutArray(context.Background(),a);err!=nil{t.Fatal(err)};e:=track.NewEngine(s);old:=time.Unix(1000,0).UTC();if _,err:=e.Ingest(context.Background(),model.Observation{ID:"obs-10",ArrayID:a.ID,ObservedAt:old,BearingDeg:10,RangeMeters:100,DepthMeters:20,SNR:10});err!=nil{t.Fatal(err)};api:=New(s,e,"test");from:=old.Add(24*time.Hour);to:=from.Add(time.Hour);rr:=httptest.NewRecorder();req:=httptest.NewRequest(http.MethodGet,"/export/window?array_id="+a.ID+"&from="+from.Format(time.RFC3339Nano)+"&to="+to.Format(time.RFC3339Nano),nil);api.Handler().ServeHTTP(rr,req);if rr.Code!=http.StatusOK{t.Fatalf("status=%d body=%s",rr.Code,rr.Body.String())};var result model.WindowResult;if err:=json.Unmarshal(rr.Body.Bytes(),&result);err!=nil{t.Fatal(err)};if len(result.Tracks)!=0{t.Fatalf("outside-window tracks=%d",len(result.Tracks))}}
