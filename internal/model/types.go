package model

import "time"

type TrackStatus string

const (
	StatusTentative TrackStatus = "tentative"
	StatusConfirmed TrackStatus = "confirmed"
	StatusLost      TrackStatus = "lost"
	StatusClosed    TrackStatus = "closed"
)

type ReviewReason string

const (
	ReviewPhysicalGate ReviewReason = "physical_gate"
	ReviewLowSignal    ReviewReason = "low_signal"
	ReviewUnmatched    ReviewReason = "unmatched"
	ReviewAmbiguous    ReviewReason = "ambiguous_assignment"
)

type Severity string

const (
	SeverityInfo     Severity = "info"
	SeverityWarning  Severity = "warning"
	SeverityCritical Severity = "critical"
)

type ArrayStation struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Latitude       float64   `json:"latitude"`
	Longitude      float64   `json:"longitude"`
	MaxRangeMeters float64   `json:"max_range_meters"`
	MinSNR         float64   `json:"min_snr"`
	MaxGapSeconds  int       `json:"max_gap_seconds"`
	RetentionSec   int       `json:"retention_seconds"`
	CreatedAt      time.Time `json:"created_at"`
}

type Observation struct {
	ID          string    `json:"id"`
	ArrayID     string    `json:"array_id"`
	ObservedAt  time.Time `json:"observed_at"`
	BearingDeg  float64   `json:"bearing_deg"`
	RangeMeters float64   `json:"range_meters"`
	DepthMeters float64   `json:"depth_meters"`
	SNR         float64   `json:"snr"`
	ReceivedAt  time.Time `json:"received_at"`
}

type Track struct {
	ID             string      `json:"id"`
	ArrayID        string      `json:"array_id"`
	Status         TrackStatus `json:"status"`
	FirstSeen      time.Time   `json:"first_seen"`
	LastSeen       time.Time   `json:"last_seen"`
	LastBearingDeg float64     `json:"last_bearing_deg"`
	LastRange      float64     `json:"last_range_meters"`
	LastDepth      float64     `json:"last_depth_meters"`
	Hits           int         `json:"hits"`
	Misses         int         `json:"misses"`
	PointCount     int         `json:"point_count"`
	UpdatedAt      time.Time   `json:"updated_at"`
}

type TrackPoint struct {
	TrackID       string    `json:"track_id"`
	ObservationID string    `json:"observation_id"`
	Score         float64   `json:"score"`
	Review        bool      `json:"review"`
	CreatedAt     time.Time `json:"created_at"`
}

type AnomalyEvent struct {
	ID         string    `json:"id"`
	TrackID    string    `json:"track_id"`
	Kind       string    `json:"kind"`
	Severity   Severity  `json:"severity"`
	ObservedAt time.Time `json:"observed_at"`
	Evidence   string    `json:"evidence"`
	Confirmed  bool      `json:"confirmed"`
	CreatedAt  time.Time `json:"created_at"`
}

type ReviewItem struct {
	Observation
	Reason    ReviewReason `json:"reason"`
	CreatedAt time.Time    `json:"created_at"`
}

type TrackSummary struct {
	Track       Track          `json:"track"`
	Recent      []TrackPoint   `json:"recent_points"`
	Anomalies   []AnomalyEvent `json:"anomalies"`
	ReviewCount int            `json:"review_count"`
}

type IngestResult struct {
	Observation Observation    `json:"observation"`
	Track       *Track         `json:"track,omitempty"`
	Review      *ReviewItem    `json:"review,omitempty"`
	Events      []AnomalyEvent `json:"events"`
	Duplicate   bool           `json:"duplicate"`
}

type WindowResult struct {
	From      time.Time      `json:"from"`
	To        time.Time      `json:"to"`
	Tracks    []Track        `json:"tracks"`
	Points    []TrackPoint   `json:"points"`
	Anomalies []AnomalyEvent `json:"anomalies"`
	Reviews   []ReviewItem   `json:"reviews"`
}
