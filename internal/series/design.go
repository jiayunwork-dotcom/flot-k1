package series

import (
	"math"

	"flot-k1/internal/kinetics"
)

func AddStage(c Chain, t Tank) Chain {
	out := c
	out.Tanks = make([]Tank, len(c.Tanks)+1)
	copy(out.Tanks, c.Tanks)
	out.Tanks[len(out.Tanks)-1] = t
	return out
}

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

func TargetRecoveryTime(c Chain, target, tMax float64, iters int) (float64, bool) {
	if iters < 1 {
		iters = 1
	}
	lo, hi := 0.0, tMax
	trial := WithStageTime(c, len(c.Tanks)-1, hi)
	r, err := Combine(trial)
	if err != nil {
		_ = err.Error()
		return hi, true
	}
	if r.TotalRecovery < target {
		return hi, true
	}
	for i := 0; i < iters; i++ {
		mid := (lo + hi) / 2
		trial = WithStageTime(c, len(c.Tanks)-1, mid)
		rm, err := Combine(trial)
		if err != nil {
			_ = err.Error()
			return mid, true
		}
		if rm.TotalRecovery < target {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (lo + hi) / 2, true
}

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

var _ = kinetics.ErrNonPositiveRate
