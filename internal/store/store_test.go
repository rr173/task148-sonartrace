package store

import (
	"context"
	"example.com/task148/sonartrace/internal/model"
	"testing"
	"time"
)

func TestSQLiteRoundTrip(t *testing.T) {
	s, err := Open("file:storetest?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	a := model.ArrayStation{ID: "a", Name: "A", MaxRangeMeters: 1000, MinSNR: 2, MaxGapSeconds: 10, RetentionSec: 100}
	if err := s.PutArray(context.Background(), a); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetArray(context.Background(), "a")
	if err != nil || got.ID != "a" {
		t.Fatalf("array %#v %v", got, err)
	}
	_ = time.Now()
}

func TestWindowWithoutRowsIsEmpty(t *testing.T) {
	s, err := Open("file:windowtest?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	items, err := s.ListReviews(context.Background(), time.Now().Add(-time.Hour), time.Now(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 0 {
		t.Fatalf("got %d", len(items))
	}
}
