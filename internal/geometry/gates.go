package geometry

type Gate struct {
	MaxSeconds         float64
	MaxHorizontalSpeed float64
	MaxVerticalSpeed   float64
	MaxBearingDelta    float64
	MaxRangeDelta      float64
	MaxDepthDelta      float64
}

func DefaultGate() Gate {
	return Gate{MaxSeconds: 45, MaxHorizontalSpeed: 35, MaxVerticalSpeed: 12, MaxBearingDelta: 80, MaxRangeDelta: 1600, MaxDepthDelta: 540}
}

func (g Gate) Contains(m Motion) bool {
	if m.Seconds <= 0 || m.Seconds > g.MaxSeconds {
		return false
	}
	if m.HorizontalSpeed > g.MaxHorizontalSpeed || m.VerticalSpeed > g.MaxVerticalSpeed {
		return false
	}
	if m.BearingChange > g.MaxBearingDelta || m.RangeChange > g.MaxRangeDelta || m.DepthChange > g.MaxDepthDelta {
		return false
	}
	return true
}

func (g Gate) Score(m Motion, snr float64) float64 {
	if !g.Contains(m) {
		return -1
	}
	denom := g.MaxHorizontalSpeed + g.MaxVerticalSpeed + g.MaxDepthDelta/10
	penalty := (m.HorizontalSpeed + m.VerticalSpeed + m.DepthChange/10) / denom
	bonus := snr / 100
	score := 1 - penalty + bonus
	if score < 0 {
		return 0
	}
	if score > 1.5 {
		return 1.5
	}
	return score
}
