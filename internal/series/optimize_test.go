package series

import (
	"math"
	"testing"
)

func TestTimeForTargetInChain(t *testing.T) {
	c := Chain{Tanks: []Tank{
		{Name: "r", Rmax: 0.9, K: 0.45, Time: 2.0},
		{Name: "s", Rmax: 0.7, K: 0.30, Time: 1.0},
	}}
	target := 0.85
	tt, err := TimeForTargetInChain(c, target)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// verify by rebuilding the chain with the solved last time
	built := WithStageTime(c, 1, tt)
	res, err := Combine(built)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(res.TotalRecovery-target) > 1e-6 {
		t.Errorf("recovery with solved time = %v, want ~%v", res.TotalRecovery, target)
	}
}

func TestTargetUnreachable(t *testing.T) {
	c := Chain{Tanks: []Tank{
		{Name: "r", Rmax: 0.5, K: 0.45, Time: 2.0},
		{Name: "s", Rmax: 0.5, K: 0.30, Time: 1.0},
	}}
	// even with infinite last time, serial max is 1-(0.5*0.5)=0.75 < 0.95
	if _, err := TimeForTargetInChain(c, 0.95); err == nil {
		t.Errorf("expected unreachable error for target 0.95")
	}
}

func TestSweepLastTankRises(t *testing.T) {
	c := twoTankChain()
	s, err := SweepLastTank(c, []float64{0.5, 1.0, 2.0, 4.0})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for i := 1; i < len(s.Recovery); i++ {
		if s.Recovery[i] < s.Recovery[i-1] {
			t.Errorf("sweep recovery should rise: %v then %v", s.Recovery[i-1], s.Recovery[i])
		}
	}
}
