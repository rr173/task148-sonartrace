package geometry

import "testing"

func TestEstimateUsesNanoseconds(t *testing.T) {
	m := Estimate(0, 100, 10, 0, 0, 120, 20, 2_000_000_000)
	if m.Seconds != 2 {
		t.Fatalf("seconds %.2f", m.Seconds)
	}
	if m.RangeChange != 20 {
		t.Fatalf("range %.2f", m.RangeChange)
	}
}

func TestGateRejectsPhysicalJump(t *testing.T) {
	g := DefaultGate()
	m := Estimate(0, 100, 10, 0, 180, 10000, 1000, 1_000_000_000)
	if g.Contains(m) {
		t.Fatal("jump was accepted")
	}
}
