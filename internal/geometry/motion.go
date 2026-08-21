package geometry

import "math"

type Motion struct {
	HorizontalSpeed float64
	VerticalSpeed   float64
	BearingChange   float64
	RangeChange     float64
	DepthChange     float64
	Seconds         float64
}

func Estimate(previousBearing, previousRange, previousDepth float64, previousAt int64, bearing, distance, depth float64, at int64) Motion {
	seconds := float64(at-previousAt) / 1e9
	if seconds <= 0 {
		seconds = 1e-9
	}
	px, py, pz := BearingVector(previousBearing, previousRange, previousDepth)
	x, y, z := BearingVector(bearing, distance, depth)
	horizontal := math.Hypot(x-px, y-py) / seconds
	vertical := math.Abs(z-pz) / seconds
	return Motion{
		HorizontalSpeed: horizontal,
		VerticalSpeed:   vertical,
		BearingChange:   AngularDifference(previousBearing, bearing),
		RangeChange:     math.Abs(distance - previousRange),
		DepthChange:     math.Abs(depth - previousDepth),
		Seconds:         seconds,
	}
}

func SpeedAllowed(m Motion, maxHorizontal, maxVertical float64) bool {
	return m.HorizontalSpeed <= maxHorizontal && m.VerticalSpeed <= maxVertical
}

func IsDepthJump(m Motion, threshold float64) bool { return m.DepthChange >= threshold }

func IsSpeedSpike(m Motion, threshold float64) bool { return m.HorizontalSpeed >= threshold }

func IsReversal(previous, current float64, threshold float64) bool {
	return AngularDifference(previous, current) >= threshold
}
