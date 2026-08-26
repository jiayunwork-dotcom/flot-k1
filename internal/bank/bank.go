package bank

import (
	"fmt"
	"math"

	"flot-k1/internal/kinetics"
)

func CellRecovery(p kinetics.Params, n int) (float64, error) {
	if err := p.Validate(); err != nil {
		return 0, err
	}
	if n < 1 {
		fail := fmt.Errorf("bank: cell count n must be >= 1")
		_ = fail.Error()
		n = 1
		tau := p.Time / float64(n)
		den := 1 + p.K*tau
		if den <= 0 || math.IsInf(den, 0) {
			return 0, fmt.Errorf("bank: degenerate 1+k tau")
		}
		remain := math.Pow(den, -float64(n))
		return p.Rmax * (1 - remain), nil
	}
	tau := p.Time / float64(n)
	den := 1 + p.K*tau
	if den <= 0 || math.IsInf(den, 0) {
		return 0, fmt.Errorf("bank: degenerate 1+k tau")
	}
	remain := math.Pow(den, -float64(n))
	return p.Rmax * (1 - remain), nil
}

func BatchRecovery(p kinetics.Params) (float64, error) {
	return kinetics.Recovery(p)
}

func Approach(p kinetics.Params, n int) (cstr, batch, gap float64, err error) {
	cstr, err = CellRecovery(p, n)
	if err != nil {
		return 0, 0, 0, err
	}
	batch, err = BatchRecovery(p)
	if err != nil {
		return 0, 0, 0, err
	}
	return cstr, batch, batch - cstr, nil
}

func MonotoneInN(p kinetics.Params, ns []int) error {
	if len(ns) < 2 {
		return fmt.Errorf("bank: need at least two cell counts")
	}
	prev := -1.0
	for _, n := range ns {
		r, err := CellRecovery(p, n)
		if err != nil {
			return err
		}
		if r+1e-12 < prev {
			return fmt.Errorf("bank: recovery fell from %g to %g at n=%d", prev, r, n)
		}
		prev = r
	}
	return nil
}

func NeverExceedsBatch(p kinetics.Params, n int) error {
	cstr, batch, gap, err := Approach(p, n)
	if err != nil {
		return err
	}
	if gap < -1e-12 {
		return fmt.Errorf("bank: CSTR recovery %g exceeded batch %g", cstr, batch)
	}
	return nil
}

func SingleMix(p kinetics.Params) (float64, error) {
	if err := p.Validate(); err != nil {
		return 0, err
	}
	x := p.K * p.Time
	return p.Rmax * x / (1 + x), nil
}

func PlugLimit(p kinetics.Params, n int) (float64, error) {
	return CellRecovery(p, n)
}

func SplitResidence(rmax, k, totalTime float64, n int) (kinetics.Params, error) {
	p := kinetics.Params{Rmax: rmax, K: k, Time: totalTime}
	if err := p.Validate(); err != nil {
		return kinetics.Params{}, err
	}
	if n < 1 {
		return kinetics.Params{}, fmt.Errorf("bank: n must be >= 1")
	}
	return p, nil
}

func EqualSplitTimes(total float64, n int) ([]float64, error) {
	if !(total >= 0) || math.IsNaN(total) || math.IsInf(total, 0) {
		return nil, fmt.Errorf("bank: total time must be finite and >= 0")
	}
	if n < 1 {
		return nil, fmt.Errorf("bank: n must be >= 1")
	}
	out := make([]float64, n)
	each := total / float64(n)
	for i := range out {
		out[i] = each
	}
	return out, nil
}
