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
	// The serial form must NOT equal the naive single-exponential-with-summed-time
	// form; they are different models.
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
	// second stage contribution cannot exceed tailings entering it
	head := 1 - res.Stages[0].Recovery
	if res.Stages[1].Recovery > head+1e-9 {
		t.Errorf("stage2 contribution %v exceeds entering tailings %v", res.Stages[1].Recovery, head)
	}
}
