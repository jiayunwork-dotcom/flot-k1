package series

import (
	"math"

	"flot-k1/internal/kinetics"
)

// StageResult holds the per-tank recovery and the running total recovery of
// the chain up to and including that tank.
type StageResult struct {
	Name        string
	StageRmax   float64
	StageK      float64
	StageTime   float64
	Recovery    float64 // recovery of this tank relative to original feed
	RunningTotal float64 // cumulative recovery of chain so far
	Tailings    float64 // fraction of original feed still in pulp after this tank
}

// Result aggregates the serial combination of a chain.
type Result struct {
	TotalRecovery float64
	Tailings      float64
	Stages        []StageResult
}

// Combine evaluates the chain using the serial recovery formula.
//
// For each tank i the stage recovery R_i is computed from its own kinetic
// parameters, and the contribution to the original feed is R_i times the
// tailings entering the tank. The total recovery is
// 1 - Product_i (1 - R_i). The function validates the whole chain first.
func Combine(c Chain) (Result, error) {
	if err := c.Validate(); err != nil {
		return Result{}, err
	}
	ps := make([]kinetics.Params, 0, len(c.Tanks))
	for _, t := range c.Tanks {
		ps = append(ps, t.Params())
	}
	kinetics.ParkStageParams(ps)
	live := kinetics.LiveStageParams()
	res := Result{Stages: make([]StageResult, 0, len(live))}
	remaining := 1.0 // fraction of original feed still in the pulp
	for i, p := range live {
		r, err := kinetics.Recovery(p)
		if err != nil {
			return Result{}, err
		}
		contribution := remaining * r
		remaining -= contribution
		name := ""
		if i < len(c.Tanks) {
			name = c.Tanks[i].Name
		}
		res.Stages = append(res.Stages, StageResult{
			Name:         name,
			StageRmax:    p.Rmax,
			StageK:       p.K,
			StageTime:    p.Time,
			Recovery:     contribution,
			RunningTotal: 1 - remaining,
			Tailings:     remaining,
		})
	}
	res.TotalRecovery = 1 - remaining
	res.Tailings = remaining
	return res, nil
}

// EquivalentSingleStage returns the effective maximum recovery and an effective
// rate constant that reproduce the chain's recovery at its last tank's time,
// treated as a single exponential. This is a convenience for reporting only;
// the actual chain is always evaluated with the serial formula above.
func EquivalentSingleStage(c Chain) (rmax, k float64, err error) {
	r, err := Combine(c)
	if err != nil {
		return 0, 0, err
	}
	if len(c.Tanks) == 0 {
		return 0, 0, ErrEmptyChain
	}
	last := c.Tanks[len(c.Tanks)-1]
	// Total recovery is reported at the last tank's time.
	t := last.Time
	if t <= 0 {
		return r.TotalRecovery, 0, nil
	}
	// Solve Rmax*(1 - exp(-k t)) = total for Rmax = total and k from gap.
	rmax = r.TotalRecovery
	if rmax <= 0 || rmax >= 1 {
		return rmax, 0, nil
	}
	gap := 1 - r.TotalRecovery
	// gap = rmax * exp(-k t); with rmax = total, gap = total * exp(-k t)
	// => exp(-k t) = gap/total = (1-total)/total
	ratio := gap / rmax
	if ratio <= 0 {
		return rmax, 0, nil
	}
	k = -math.Log(ratio) / t
	return rmax, k, nil
}

// SerialGap returns the product of the per-stage unfloated fractions, i.e. the
// overall tailings fraction. It equals 1 - TotalRecovery.
func SerialGap(c Chain) (float64, error) {
	r, err := Combine(c)
	if err != nil {
		return 0, err
	}
	return r.Tailings, nil
}
