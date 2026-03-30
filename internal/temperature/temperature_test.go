package temperature

import (
	"math"
	"testing"
)

func TestFromCelsius(t *testing.T) {
	t.Parallel()
	cases := []struct {
		c      float64
		wantF  float64
		wantK  float64
		deltaF float64
		deltaK float64
	}{
		{0, 32, 273, 1e-9, 1e-9},
		{28.5, 83.3, 301.5, 1e-6, 1e-6},
		{-40, -40, 233, 1e-9, 1e-9},
	}
	for _, tc := range cases {
		f, k := FromCelsius(tc.c)
		if math.Abs(f-tc.wantF) > tc.deltaF {
			t.Errorf("FromCelsius(%v) F = %v, want %v", tc.c, f, tc.wantF)
		}
		if math.Abs(k-tc.wantK) > tc.deltaK {
			t.Errorf("FromCelsius(%v) K = %v, want %v", tc.c, k, tc.wantK)
		}
	}
}

func TestRoundDisplay(t *testing.T) {
	t.Parallel()
	c, f, k := RoundDisplay(28.5, 83.3, 301.5)
	if c != 28.5 || f != 83.3 || k != 301.5 {
		t.Fatalf("RoundDisplay(28.5,83.3,301.5) = %v,%v,%v", c, f, k)
	}
}
