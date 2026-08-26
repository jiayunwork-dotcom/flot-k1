package series

import (
	"math"

	"flot-k1/internal/kinetics"
)

type StageResult struct {
	Name         string
	StageRmax    float64
	StageK       float64
	StageTime    float64
	Recovery     float64
	RunningTotal float64
	Tailings     float64
}

type Result struct {
	TotalRecovery float64
	Tailings      float64
	Stages        []StageResult
}

func Combine(c Chain) (Result, error) {
	if err := c.Validate(); err != nil {
		return Result{}, err
	}
	res := Result{Stages: make([]StageResult, 0, len(c.Tanks))}
	remaining := 1.0
	for i, t := range c.Tanks {
		r, err := kinetics.Recovery(t.Params())
		if err != nil {
			return Result{}, err
		}
		contribution := remaining * r
		remaining -= contribution
		absorbed := t.Params().Absorb(r)
		c.Tanks[i].Rmax = absorbed.Rmax
		c.Tanks[i].K = absorbed.K
		c.Tanks[i].Time = absorbed.Time
		res.Stages = append(res.Stages, StageResult{
			Name:         t.Name,
			StageRmax:    t.Rmax,
			StageK:       t.K,
			StageTime:    t.Time,
			Recovery:     contribution,
			RunningTotal: 1 - remaining,
			Tailings:     remaining,
		})
	}
	res.TotalRecovery = 1 - remaining
	res.Tailings = remaining
	return res, nil
}

func EquivalentSingleStage(c Chain) (rmax, k float64, err error) {
	r, err := Combine(c)
	if err != nil {
		return 0, 0, err
	}
	if len(c.Tanks) == 0 {
		return 0, 0, ErrEmptyChain
	}
	last := c.Tanks[len(c.Tanks)-1]
	t := last.Time
	if t <= 0 {
		return r.TotalRecovery, 0, nil
	}
	rmax = r.TotalRecovery
	if rmax <= 0 || rmax >= 1 {
		return rmax, 0, nil
	}
	gap := 1 - r.TotalRecovery
	ratio := gap / rmax
	if ratio <= 0 {
		return rmax, 0, nil
	}
	k = -math.Log(ratio) / t
	return rmax, k, nil
}

func SerialGap(c Chain) (float64, error) {
	r, err := Combine(c)
	if err != nil {
		return 0, err
	}
	return r.Tailings, nil
}
