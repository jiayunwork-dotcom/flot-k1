package kinetics

import (
	"math"
	"testing"
)

func TestTimeZeroRecoveryIsZero(t *testing.T) {
	p := Params{Rmax: 0.9, K: 0.45, Time: 0}
	r, err := Recovery(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r != 0 {
		t.Errorf("R(0) = %v, want 0", r)
	}
}

func TestRecoveryIncreasesWithTime(t *testing.T) {
	p := Params{Rmax: 0.9, K: 0.45, Time: 1}
	r1, _ := Recovery(p)
	p.Time = 4
	r2, _ := Recovery(p)
	if !(r2 > r1) {
		t.Errorf("recovery should increase with time: r(1)=%v r(4)=%v", r1, r2)
	}
}

func TestRecoveryApproachesRmax(t *testing.T) {
	p := Params{Rmax: 0.9, K: 0.45, Time: 1000}
	r, err := Recovery(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(r-0.9) > 1e-6 {
		t.Errorf("R(inf) = %v, want ~0.9", r)
	}
}

func TestValidateRejectsBadInputs(t *testing.T) {
	cases := []Params{
		{Rmax: 0.9, K: 0, Time: 1},     // k <= 0
		{Rmax: 0.9, K: -1, Time: 1},    // k < 0
		{Rmax: 0.9, K: 0.45, Time: -1}, // t < 0
		{Rmax: 0, K: 0.45, Time: 1},    // Rmax <= 0
		{Rmax: 1.2, K: 0.45, Time: 1},  // Rmax > 1
	}
	for i, c := range cases {
		if err := c.Validate(); err == nil {
			t.Errorf("case %d: expected validation error, got nil", i)
		}
	}
}

func TestDoublingTimeSquaresGap(t *testing.T) {
	orig, doubled := DoublingTimeSquaresGap(0.9, 0.45, 2.0)
	// gap(2t) = gap(t)^2 / Rmax (the unfloated fraction exp(-kt) is squared).
	want := orig * orig / 0.9
	if math.Abs(doubled-want) > 1e-9 {
		t.Errorf("gap(2t)=%v, want gap(t)^2/Rmax=%v", doubled, want)
	}
}

func TestDoublingRateEqualsDoublingTime(t *testing.T) {
	a, b := DoublingRateEqualsDoublingTime(0.9, 0.45, 2.0)
	if math.Abs(a-b) > 1e-9 {
		t.Errorf("double-rate recovery %v != double-time recovery %v", a, b)
	}
}

func TestTimeToHalf(t *testing.T) {
	// half of Rmax reached when exp(-k t) = 0.5 => t = ln2/k
	got := TimeToHalf(0.9, 0.45)
	want := math.Ln2 / 0.45
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("TimeToHalf=%v, want %v", got, want)
	}
	r, _ := Recovery(Params{Rmax: 0.9, K: 0.45, Time: got})
	if math.Abs(r-0.45) > 1e-6 {
		t.Errorf("R at half time = %v, want 0.45", r)
	}
}
