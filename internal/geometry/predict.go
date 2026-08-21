package geometry

import "math"

type Position struct {
	X     float64
	Y     float64
	Depth float64
}

type Prediction struct {
	Position Position
	Bearing  float64
	Range    float64
	Depth    float64
}

func PositionFromObservation(bearing, distance, depth float64) Position {
	x, y, z := BearingVector(bearing, distance, depth)
	return Position{X: x, Y: y, Depth: z}
}

func PredictPosition(previous Position, velocityX, velocityY, velocityZ, seconds float64) Position {
	return Position{X: previous.X + velocityX*seconds, Y: previous.Y + velocityY*seconds, Depth: previous.Depth + velocityZ*seconds}
}

func PredictionFromMotion(bearing, distance, depth float64, motion Motion) Prediction {
	current := PositionFromObservation(bearing, distance, depth)
	return Prediction{Position: current, Bearing: bearing, Range: distance, Depth: depth}
}

func Residual(expected, actual Prediction) (float64, float64, float64) {
	dx := actual.Position.X - expected.Position.X
	dy := actual.Position.Y - expected.Position.Y
	dz := actual.Position.Depth - expected.Position.Depth
	return math.Hypot(dx, dy), math.Abs(dz), AngularDifference(expected.Bearing, actual.Bearing)
}

func ResidualWithin(expected, actual Prediction, horizontal, vertical, angular float64) bool {
	h, v, a := Residual(expected, actual)
	return h <= horizontal && v <= vertical && a <= angular
}

func InterpolateBearing(from, to, fraction float64) float64 {
	if fraction < 0 {
		fraction = 0
	}
	if fraction > 1 {
		fraction = 1
	}
	return NormalizeBearing(from + SignedAngularDifference(from, to)*fraction)
}

func InterpolatePosition(from, to Position, fraction float64) Position {
	if fraction < 0 {
		fraction = 0
	}
	if fraction > 1 {
		fraction = 1
	}
	return Position{X: from.X + (to.X-from.X)*fraction, Y: from.Y + (to.Y-from.Y)*fraction, Depth: from.Depth + (to.Depth-from.Depth)*fraction}
}

func Distance3D(a, b Position) float64 {
	return math.Sqrt((a.X-b.X)*(a.X-b.X) + (a.Y-b.Y)*(a.Y-b.Y) + (a.Depth-b.Depth)*(a.Depth-b.Depth))
}

func HorizontalDistance(a, b Position) float64 { return math.Hypot(a.X-b.X, a.Y-b.Y) }
