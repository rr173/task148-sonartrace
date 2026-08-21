package model

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

var (
	ErrInvalidArray       = errors.New("invalid array station")
	ErrInvalidObservation = errors.New("invalid observation")
	ErrUnknownArray       = errors.New("unknown array station")
	ErrTimestampRewind    = errors.New("array observation timestamp moved backwards")
	ErrDuplicate          = errors.New("observation already exists")
	ErrTrackNotFound      = errors.New("track not found")
)

func (a ArrayStation) Validate() error {
	if strings.TrimSpace(a.ID) == "" || strings.TrimSpace(a.Name) == "" {
		return fmt.Errorf("%w: id and name are required", ErrInvalidArray)
	}
	if a.MaxRangeMeters <= 0 || a.MaxRangeMeters > 1000000 {
		return fmt.Errorf("%w: max range out of bounds", ErrInvalidArray)
	}
	if a.MinSNR < 0 || a.MinSNR > 1000 {
		return fmt.Errorf("%w: min snr out of bounds", ErrInvalidArray)
	}
	if a.MaxGapSeconds < 1 || a.MaxGapSeconds > 86400 {
		return fmt.Errorf("%w: max gap out of bounds", ErrInvalidArray)
	}
	if a.RetentionSec < a.MaxGapSeconds || a.RetentionSec > 604800 {
		return fmt.Errorf("%w: retention must cover max gap", ErrInvalidArray)
	}
	if math.Abs(a.Latitude) > 90 || math.Abs(a.Longitude) > 180 {
		return fmt.Errorf("%w: position out of bounds", ErrInvalidArray)
	}
	return nil
}

func (o Observation) Validate(a ArrayStation) error {
	if strings.TrimSpace(o.ID) == "" || strings.TrimSpace(o.ArrayID) == "" {
		return fmt.Errorf("%w: ids are required", ErrInvalidObservation)
	}
	if o.ArrayID != a.ID || o.ObservedAt.IsZero() {
		return fmt.Errorf("%w: array or timestamp mismatch", ErrInvalidObservation)
	}
	if o.BearingDeg < 0 || o.BearingDeg >= 360 || math.IsNaN(o.BearingDeg) {
		return fmt.Errorf("%w: bearing must be in [0,360)", ErrInvalidObservation)
	}
	if o.RangeMeters < 0 || o.RangeMeters > a.MaxRangeMeters || math.IsNaN(o.RangeMeters) {
		return fmt.Errorf("%w: range outside array capability", ErrInvalidObservation)
	}
	if o.DepthMeters < 0 || o.DepthMeters > 12000 || math.IsNaN(o.DepthMeters) {
		return fmt.Errorf("%w: depth outside physical bounds", ErrInvalidObservation)
	}
	if o.SNR < 0 || math.IsNaN(o.SNR) {
		return fmt.Errorf("%w: snr must be non-negative", ErrInvalidObservation)
	}
	return nil
}

func IsActive(s TrackStatus) bool {
	return s == StatusTentative || s == StatusConfirmed || s == StatusLost
}

func CanTransition(from, to TrackStatus) bool {
	if from == to {
		return true
	}
	switch from {
	case StatusTentative:
		return to == StatusConfirmed || to == StatusLost || to == StatusClosed
	case StatusConfirmed:
		return to == StatusLost || to == StatusClosed
	case StatusLost:
		return to == StatusConfirmed || to == StatusClosed
	case StatusClosed:
		return false
	default:
		return false
	}
}

func NormalizeStatus(s string) TrackStatus {
	switch TrackStatus(strings.ToLower(strings.TrimSpace(s))) {
	case StatusTentative, StatusConfirmed, StatusLost, StatusClosed:
		return TrackStatus(strings.ToLower(strings.TrimSpace(s)))
	default:
		return ""
	}
}
