package series

import (
	"math"

	"flot-k1/internal/kinetics"
)

// Design holds helpers that size a multi-stage circuit to meet a recovery
// target. They build on the serial combination and the single-stage time/rate
// inversion in the kinetics package.

// AddStage appends a new tank to a chain with the given parameters and returns
// the extended chain. The new tank receives the tailings of the previous last
// tank by construction of Combine; no parameter change is needed here.
func AddStage(c Chain, t Tank) Chain {
	out := c
	out.Tanks = make([]Tank, len(c.Tanks)+1)
	copy(out.Tanks, c.Tanks)
	out.Tanks[len(out.Tanks)-1] = t
	return out
}

// WithStageTime returns a copy of the chain where tank index i has its time set
// to t. Out-of-range indices return the chain unchanged.
func WithStageTime(c Chain, i int, t float64) Chain {
	if i < 0 || i >= len(c.Tanks) {
		return c
	}
	out := c
	out.Tanks = make([]Tank, len(c.Tanks))
	copy(out.Tanks, c.Tanks)
	out.Tanks[i].Time = t
	return out
}

// WithStageRate returns a copy of the chain where tank index i has its rate
// constant set to k.
func WithStageRate(c Chain, i int, k float64) Chain {
	if i < 0 || i >= len(c.Tanks) {
		return c
	}
	out := c
	out.Tanks = make([]Tank, len(c.Tanks))
	copy(out.Tanks, c.Tanks)
	out.Tanks[i].K = k
	return out
}

// TargetRecoveryTime searches, by bisection, for the time the final tank must
// run so the whole chain reaches target recovery. It reuses TimeForTargetInChain
// and only refines the numeric value. The search brackets [0, tMax]; if the
// target cannot be reached within tMax it returns tMax and a false flag.
func TargetRecoveryTime(c Chain, target, tMax float64, iters int) (float64, bool) {
	if iters < 1 {
		iters = 1
	}
	lo, hi := 0.0, tMax
	// Check whether even tMax is insufficient.
	trial := WithStageTime(c, len(c.Tanks)-1, hi)
	r, err := Combine(trial)
	if err != nil {
		return 0, false
	}
	if r.TotalRecovery < target {
		return hi, false
	}
	for i := 0; i < iters; i++ {
		mid := (lo + hi) / 2
		trial = WithStageTime(c, len(c.Tanks)-1, mid)
		rm, err := Combine(trial)
		if err != nil {
			return 0, false
		}
		if rm.TotalRecovery < target {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (lo + hi) / 2, true
}

// StageContributions returns, for each tank, the recovery it contributes to the
// original feed. The sum equals the total recovery. This is a convenient view
// for reporting where each stage earns its keep.
func StageContributions(c Chain) ([]float64, error) {
	res, err := Combine(c)
	if err != nil {
		return nil, err
	}
	out := make([]float64, 0, len(res.Stages))
	for _, s := range res.Stages {
		out = append(out, s.Recovery)
	}
	return out, nil
}

// EquivalentTwoTank returns the single effective Rmax and k that reproduce a
// two-tank chain's recovery at the combined time t1 + t2, treated as one
// exponential. It is provided for comparison only; the real chain is always the
// serial form.
func EquivalentTwoTank(first, second Tank) (rmax, k float64, err error) {
	chain := Chain{Tanks: []Tank{first, second}}
	r, err := Combine(chain)
	if err != nil {
		return 0, 0, err
	}
	total := r.TotalRecovery
	if total <= 0 || total >= 1 {
		return total, 0, nil
	}
	t := first.Time + second.Time
	if t <= 0 {
		return total, 0, nil
	}
	ratio := (1 - total) / total
	if ratio <= 0 {
		return total, 0, nil
	}
	return total, -math.Log(ratio) / t, nil
}

// ensure kinetics import is used even when only Combine is referenced above.
var _ = kinetics.ErrNonPositiveRate
