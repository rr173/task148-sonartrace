package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"example.com/task148/sonartrace/internal/model"
	"example.com/task148/sonartrace/internal/store"
	"example.com/task148/sonartrace/internal/track"
)

func TestBug06_ClosedTrackIsNotReusedByEngine(t *testing.T){s,err:=store.Open("file:bug06?mode=memory&cache=shared");if err!=nil{t.Fatal(err)};defer s.Close();a:=model.ArrayStation{ID:"array-6",Name:"North",MaxRangeMeters:5000,MinSNR:1,MaxGapSeconds:30,RetentionSec:120};if err:=s.PutArray(context.Background(),a);err!=nil{t.Fatal(err)};e:=track.NewEngine(s);base:=time.Unix(600,0).UTC();first,err:=e.Ingest(context.Background(),model.Observation{ID:"obs-61",ArrayID:a.ID,ObservedAt:base,BearingDeg:10,RangeMeters:100,DepthMeters:20,SNR:10});if err!=nil{t.Fatal(err)};api:=New(s,e,"test");rr:=httptest.NewRecorder();req:=httptest.NewRequest(http.MethodPost,"/tracks/"+first.Track.ID+"/close",nil);api.Handler().ServeHTTP(rr,req);if rr.Code!=http.StatusOK{t.Fatalf("close status=%d body=%s",rr.Code,rr.Body.String())};body:=`{"id":"obs-62","array_id":"array-6","observed_at":"`+base.Add(time.Second).Format(time.RFC3339Nano)+`","bearing_deg":10,"range_meters":100,"depth_meters":20,"snr":10}`;rr=httptest.NewRecorder();req=httptest.NewRequest(http.MethodPost,"/observations",strings.NewReader(body));req.Header.Set("Content-Type","application/json");api.Handler().ServeHTTP(rr,req);if rr.Code!=http.StatusCreated{t.Fatalf("ingest status=%d body=%s",rr.Code,rr.Body.String())};var result model.IngestResult;if err:=json.Unmarshal(rr.Body.Bytes(),&result);err!=nil{t.Fatal(err)};if result.Track.ID==first.Track.ID{t.Fatal("closed track was reused")}}
