package anomaly

import (
	"example.com/task148/sonartrace/internal/geometry"
	"example.com/task148/sonartrace/internal/model"
	"fmt"
)

type RuleSet struct {
	SpeedSpike     float64
	DepthJump      float64
	Reversal       float64
	LongGapSeconds float64
}

func DefaultRules() RuleSet {
	return RuleSet{SpeedSpike: 28, DepthJump: 300, Reversal: 125, LongGapSeconds: 30}
}

func (r RuleSet) Evaluate(track model.Track, previous model.Observation, current model.Observation) []model.AnomalyEvent {
	motion := geometry.Estimate(previous.BearingDeg, previous.RangeMeters, previous.DepthMeters, previous.ObservedAt.UnixNano(), current.BearingDeg, current.RangeMeters, current.DepthMeters, current.ObservedAt.UnixNano())
	result := make([]model.AnomalyEvent, 0, 4)
	add := func(kind string, severity model.Severity, evidence string) {
		result = append(result, model.AnomalyEvent{ID: eventID(track.ID, kind, current.ID), TrackID: track.ID, Kind: kind, Severity: severity, ObservedAt: current.ObservedAt, Evidence: evidence, CreatedAt: current.ReceivedAt})
	}
	if motion.HorizontalSpeed >= r.SpeedSpike {
		add("speed_spike", model.SeverityCritical, fmt.Sprintf("horizontal_speed=%.3f", motion.HorizontalSpeed))
	}
	if motion.DepthChange >= r.DepthJump {
		add("depth_jump", model.SeverityWarning, fmt.Sprintf("depth_change=%.3f", motion.DepthChange))
	}
	if motion.BearingChange >= r.Reversal && geometry.IsReversal(previous.BearingDeg, current.BearingDeg, r.Reversal) {
		add("heading_reversal", model.SeverityWarning, fmt.Sprintf("bearing_change=%.3f", motion.BearingChange))
	}
	if motion.Seconds >= r.LongGapSeconds {
		add("long_gap", model.SeverityInfo, fmt.Sprintf("gap_seconds=%.3f", motion.Seconds))
	}
	return result
}

func eventID(trackID, kind, observationID string) string {
	return trackID + ":" + kind + ":" + observationID
}
