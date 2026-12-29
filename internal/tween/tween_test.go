package tween

import (
	"math"
	"testing"
)

func almostEqual(a, b, eps float64) bool {
	return math.Abs(a-b) <= eps
}

func TestClamp(t *testing.T) {
	tests := []struct {
		v, min, max, want float64
	}{
		{-2, 0, 1, 0},
		{0.5, 0, 1, 0.5},
		{3, 0, 1, 1},
	}
	for _, tc := range tests {
		if got := Clamp(tc.v, tc.min, tc.max); got != tc.want {
			t.Errorf("Clamp(%v,%v,%v) = %v, want %v", tc.v, tc.min, tc.max, got, tc.want)
		}
	}
}

func TestLerpAngleWraparound(t *testing.T) {
	// North (-pi/2) to West (pi) is a -90 deg CCW turn; halfway should be -3*pi/4 (or equivalent +5*pi/4).
	mid := LerpAngle(-math.Pi/2, math.Pi, 0.5)
	want := -3 * math.Pi / 4
	if !almostEqual(mid, want, 1e-6) {
		t.Fatalf("LerpAngle(-pi/2, pi, 0.5) = %v, want %v", mid, want)
	}

	// West (pi) to North (-pi/2) is a +90 deg CW turn; halfway should be 5*pi/4 (equivalent to -3*pi/4).
	midRev := LerpAngle(math.Pi, -math.Pi/2, 0.5)
	if !almostEqual(math.Sin(midRev), math.Sin(want), 1e-6) || !almostEqual(math.Cos(midRev), math.Cos(want), 1e-6) {
		t.Fatalf("LerpAngle(pi, -pi/2, 0.5) = %v, not equivalent to %v", midRev, want)
	}
}

func TestEasingEndpoints(t *testing.T) {
	for _, fn := range []func(float64) float64{EaseOutQuad, EaseOutCubic} {
		if got := fn(-0.5); got != 0 {
			t.Errorf("ease(-0.5) = %v, want 0", got)
		}
		if got := fn(0); got != 0 {
			t.Errorf("ease(0) = %v, want 0", got)
		}
		if got := fn(1); got != 1 {
			t.Errorf("ease(1) = %v, want 1", got)
		}
		if got := fn(2); got != 1 {
			t.Errorf("ease(2) = %v, want 1", got)
		}
	}
}
