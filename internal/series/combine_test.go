package series

import (
	"math"
	"testing"

	"flot-k1/internal/kinetics"
)

func twoTankChain() Chain {
	return Chain{
		Name: "test",
		Tanks: []Tank{
			{Name: "rougher", Rmax: 0.9, K: 0.45, Time: 2.0},
			{Name: "scavenger", Rmax: 0.7, K: 0.30, Time: 3.0},
		},
	}
}

func TestSerialCombinationFormula(t *testing.T) {
	c := twoTankChain()
	res, err := Combine(c)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	r1, _ := kinetics.Recovery(c.Tanks[0].Params())
	r2, _ := kinetics.Recovery(c.Tanks[1].Params())
	want := r1 + (1-r1)*r2
	if math.Abs(res.TotalRecovery-want) > 1e-9 {
		t.Errorf("total=%v, want serial %v", res.TotalRecovery, want)
	}
	if math.Abs(res.TotalRecovery-(1-res.Tailings)) > 1e-9 {
		t.Errorf("total + tailings != 1: %v + %v", res.TotalRecovery, res.Tailings)
	}
}

func TestSerialBeatsNaiveTimeSum(t *testing.T) {
	first := Tank{Rmax: 0.9, K: 0.45, Time: 2.0}
	second := Tank{Rmax: 0.7, K: 0.30, Time: 3.0}
	serial, naive, err := CompareWithSingleStage(first, second)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(serial-naive) < 1e-9 {
		t.Errorf("serial %v unexpectedly equals naive %v", serial, naive)
	}
}

func TestChainValidatesEachTank(t *testing.T) {
	bad := Chain{Tanks: []Tank{{Rmax: 0.9, K: -1, Time: 2.0}}}
	if err := bad.Validate(); err == nil {
		t.Errorf("expected validation error for k<=0 tank")
	}
	empty := Chain{}
	if err := empty.Validate(); err != ErrEmptyChain {
		t.Errorf("expected ErrEmptyChain, got %v", err)
	}
}

func TestTailingsFeedNextStage(t *testing.T) {
	c := twoTankChain()
	res, err := Combine(c)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	head := 1 - res.Stages[0].Recovery
	if res.Stages[1].Recovery > head+1e-9 {
		t.Errorf("stage2 contribution %v exceeds entering tailings %v", res.Stages[1].Recovery, head)
	}
}

func TestCancelMidChainKeepsCompletedStages(t *testing.T) {
	c := Chain{
		Tanks: []Tank{
			{Name: "a", Rmax: 0.9, K: 0.4, Time: 2},
			{Name: "b", Rmax: 0.7, K: 0.3, Time: 2},
			{Name: "c", Rmax: 0.5, K: 0.2, Time: 2},
		},
	}
	part, err := InterruptAfter(c, 2)
	if err != nil {
		t.Fatalf("interrupt: %v", err)
	}
	if len(part.Stages) != 2 {
		t.Fatalf("completed stages %d, want 2", len(part.Stages))
	}
	full, err := Combine(c)
	if err != nil {
		t.Fatalf("full: %v", err)
	}
	if math.Abs(part.TotalRecovery-full.Stages[1].RunningTotal) > 1e-12 {
		t.Errorf("partial %v != running total after 2 %v", part.TotalRecovery, full.Stages[1].RunningTotal)
	}
	if math.Abs(part.TotalRecovery-full.TotalRecovery) < 1e-6 {
		t.Error("interrupted chain still reports the third stage")
	}
	if math.Abs(StageContributionsSum(part)-part.TotalRecovery) > 1e-12 {
		t.Errorf("stage sum drifted")
	}
	resumed, err := Resume(c, 2)
	if err != nil {
		t.Fatalf("resume: %v", err)
	}
	if math.Abs(resumed.TotalRecovery-full.TotalRecovery) > 1e-12 {
		t.Errorf("resume %v != full %v", resumed.TotalRecovery, full.TotalRecovery)
	}
}
