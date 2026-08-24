package kinetics

import (
	"math"
	"testing"
)

func TestTimeZeroInvariantRegardlessOfParams(t *testing.T) {
	for _, rmax := range []float64{0.1, 0.5, 1.0} {
		for _, k := range []float64{0.1, 1.0, 5.0} {
			if got := TimeZeroRecovery(rmax, k); got != 0 {
				t.Errorf("R(0) with rmax=%v k=%v = %v, want 0", rmax, k, got)
			}
		}
	}
}

func TestRateTimeSymmetry(t *testing.T) {
	// doubling k with original time equals original k with double time
	a, b := DoublingRateEqualsDoublingTime(0.85, 0.30, 3.0)
	if math.Abs(a-b) > 1e-9 {
		t.Errorf("symmetry broken: double-rate=%v double-time=%v", a, b)
	}
}

func TestWrongFormRecoveryDecreases(t *testing.T) {
	// A model written as R = Rmax * e^{-kt} yields LOWER recovery for LONGER
	// time, which contradicts the first-order flotation law. This test pins the
	// correct form (recovery grows with time) and documents the wrong form's
	// behaviour so it can never be reintroduced silently.
	rmax, k := 0.9, 0.45
	good1 := recoveryUnsafe(rmax, k, 1.0)
	good2 := recoveryUnsafe(rmax, k, 5.0)
	if good2 <= good1 {
		t.Errorf("correct model must grow with time: R(1)=%v R(5)=%v", good1, good2)
	}
	wrong1 := rmax * math.Exp(-k*1.0)
	wrong2 := rmax * math.Exp(-k*5.0)
	if wrong2 >= wrong1 {
		t.Errorf("wrong e^{-kt} form should shrink with time, got %v vs %v", wrong1, wrong2)
	}
}

func TestCurveStartsAtZero(t *testing.T) {
	p := Params{Rmax: 0.9, K: 0.45, Time: 2.0}
	samples, err := Curve(p, 4.0, 4)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if samples[0].Time != 0 || samples[0].Recovery != 0 {
		t.Errorf("first sample should be (t=0, R=0), got (%v,%v)", samples[0].Time, samples[0].Recovery)
	}
	last := samples[len(samples)-1]
	if last.Recovery <= samples[0].Recovery {
		t.Errorf("curve should rise: first=%v last=%v", samples[0].Recovery, last.Recovery)
	}
}

func TestFitRecoversRate(t *testing.T) {
	rmax := 0.9
	r1 := recoveryUnsafe(rmax, 0.45, 1.0)
	r2 := recoveryUnsafe(rmax, 0.45, 3.0)
	k, err := Fit(rmax, 1.0, r1, 3.0, r2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(k-0.45) > 1e-6 {
		t.Errorf("Fit k = %v, want 0.45", k)
	}
}
