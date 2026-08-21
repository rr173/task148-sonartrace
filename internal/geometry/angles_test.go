package geometry

import "testing"

func TestAngularDifferenceWrapsAtNorth(t *testing.T) {
	if got := AngularDifference(359, 1); got != 2 {
		t.Fatalf("got %.2f", got)
	}
	if got := SignedAngularDifference(359, 1); got != 2 {
		t.Fatalf("signed got %.2f", got)
	}
}

func TestBearingVectorRoundTrip(t *testing.T) {
	x, y, _ := BearingVector(90, 100, 4)
	if got := VectorBearing(x, y); got != 90 {
		t.Fatalf("got %.2f", got)
	}
}
