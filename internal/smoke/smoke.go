package smoke

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"

	"example.com/task148/sonartrace/internal/httpapi"
	"example.com/task148/sonartrace/internal/model"
	"example.com/task148/sonartrace/internal/store"
	"example.com/task148/sonartrace/internal/track"
)

func Run(ctx context.Context) error {
	data, err := store.Open("file:smoke?mode=memory&cache=shared")
	if err != nil {
		return err
	}
	defer data.Close()
	engine := track.NewEngine(data)
	if err := engine.Recover(ctx); err != nil {
		return err
	}
	api := httpapi.New(data, engine, "smoke")
	server := httptest.NewServer(api.Handler())
	defer server.Close()
	array := model.ArrayStation{ID: "array-smoke", Name: "North", MaxRangeMeters: 8000, MinSNR: 4, MaxGapSeconds: 45, RetentionSec: 300}
	if err := request(ctx, server.Client(), server.URL+"/arrays", http.MethodPost, array, http.StatusCreated, nil); err != nil {
		return err
	}
	base := time.Now().UTC().Truncate(time.Second)
	bearings := []float64{359, 0, 1}
	for i := 0; i < 3; i++ {
		o := model.Observation{ID: fmt.Sprintf("obs-%d", i), ArrayID: array.ID, ObservedAt: base.Add(time.Duration(i) * time.Second), BearingDeg: bearings[i], RangeMeters: 1000 + float64(i*10), DepthMeters: 80, SNR: 20}
		if err := request(ctx, server.Client(), server.URL+"/observations", http.MethodPost, o, http.StatusCreated, nil); err != nil {
			return err
		}
	}
	var tracks []model.Track
	if err := request(ctx, server.Client(), server.URL+"/tracks?array_id="+array.ID, http.MethodGet, nil, http.StatusOK, &tracks); err != nil {
		return err
	}
	if len(tracks) != 1 || tracks[0].Status != model.StatusConfirmed {
		return fmt.Errorf("smoke expected one confirmed track, got %d", len(tracks))
	}
	return nil
}

func request(ctx context.Context, client *http.Client, url, method string, body any, expected int, out any) error {
	var payload bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&payload).Encode(body); err != nil {
			return err
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, url, &payload)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != expected {
		return fmt.Errorf("%s %s: expected %d got %d", method, url, expected, resp.StatusCode)
	}
	if out != nil {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	return nil
}
