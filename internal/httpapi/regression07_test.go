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

func TestBug07_TrackSummaryScopesReviewsToTrackArray(t *testing.T){s,err:=store.Open("file:bug07?mode=memory&cache=shared");if err!=nil{t.Fatal(err)};defer s.Close();a:=model.ArrayStation{ID:"array-7a",Name:"North",MaxRangeMeters:5000,MinSNR:1,MaxGapSeconds:30,RetentionSec:120};b:=model.ArrayStation{ID:"array-7b",Name:"South",MaxRangeMeters:5000,MinSNR:20,MaxGapSeconds:30,RetentionSec:120};if err:=s.PutArray(context.Background(),a);err!=nil{t.Fatal(err)};if err:=s.PutArray(context.Background(),b);err!=nil{t.Fatal(err)};e:=track.NewEngine(s);base:=time.Unix(700,0).UTC();first,err:=e.Ingest(context.Background(),model.Observation{ID:"obs-71",ArrayID:a.ID,ObservedAt:base,BearingDeg:10,RangeMeters:100,DepthMeters:20,SNR:10});if err!=nil{t.Fatal(err)};body:=`{"id":"obs-72","array_id":"array-7b","observed_at":"`+base.Add(time.Second).Format(time.RFC3339Nano)+`","bearing_deg":10,"range_meters":100,"depth_meters":20,"snr":1}`;api:=New(s,e,"test");rr:=httptest.NewRecorder();req:=httptest.NewRequest(http.MethodPost,"/observations",strings.NewReader(body));req.Header.Set("Content-Type","application/json");api.Handler().ServeHTTP(rr,req);if rr.Code!=http.StatusCreated{t.Fatalf("review status=%d body=%s",rr.Code,rr.Body.String())};rr=httptest.NewRecorder();req=httptest.NewRequest(http.MethodGet,"/tracks/"+first.Track.ID+"/summary",nil);api.Handler().ServeHTTP(rr,req);if rr.Code!=http.StatusOK{t.Fatalf("summary status=%d body=%s",rr.Code,rr.Body.String())};var summary model.TrackSummary;if err:=json.Unmarshal(rr.Body.Bytes(),&summary);err!=nil{t.Fatal(err)};if summary.ReviewCount!=0{t.Fatalf("summary leaked reviews from another array: %d",summary.ReviewCount)}}
