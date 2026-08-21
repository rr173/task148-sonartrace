package geometry

import "math"

func NormalizeBearing(deg float64) float64 {
	value := math.Mod(deg, 360)
	if value < 0 {
		value += 360
	}
	return value
}

func AngularDifference(a, b float64) float64 {
	d := math.Abs(NormalizeBearing(a) - NormalizeBearing(b))
	if d > 180 {
		d = 360 - d
	}
	return d
}

func SignedAngularDifference(from, to float64) float64 {
	d := NormalizeBearing(to) - NormalizeBearing(from)
	if d > 180 {
		d -= 360
	}
	if d < -180 {
		d += 360
	}
	return d
}

func IsShortTurn(from, to, limit float64) bool { return AngularDifference(from, to) <= limit }

func BearingVector(bearing, distance, depth float64) (float64, float64, float64) {
	radians := NormalizeBearing(bearing) * math.Pi / 180
	return distance * math.Sin(radians), distance * math.Cos(radians), depth
}

func VectorBearing(x, y float64) float64 {
	return NormalizeBearing(math.Atan2(x, y) * 180 / math.Pi)
}
