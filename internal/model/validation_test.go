package model

import (
	"testing"
	"time"
)

func TestObservationValidation(t *testing.T) {
	a := ArrayStation{ID: "a", Name: "A", MaxRangeMeters: 1000, MaxGapSeconds: 5, RetentionSec: 10}
	if err := a.Validate(); err != nil {
		t.Fatal(err)
	}
	o := Observation{ID: "o", ArrayID: "a", ObservedAt: time.Now(), BearingDeg: 10, RangeMeters: 4, DepthMeters: 2}
	if err := o.Validate(a); err != nil {
		t.Fatal(err)
	}
	o.BearingDeg = 360
	if err := o.Validate(a); err == nil {
		t.Fatal("invalid bearing accepted")
	}
}

func TestTrackTransitions(t *testing.T) {
	if !CanTransition(StatusLost, StatusConfirmed) {
		t.Fatal("lost cannot recover")
	}
	if CanTransition(StatusClosed, StatusConfirmed) {
		t.Fatal("closed recovered")
	}
}
