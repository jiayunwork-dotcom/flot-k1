package bank

import (
	"fmt"
	"math"

	"flot-k1/internal/kinetics"
)

func UnequalCells(rmax, k float64, times []float64) (float64, error) {
	if len(times) == 0 {
		return 0, fmt.Errorf("bank: need at least one cell time")
	}
	remain := 1.0
	for _, tau := range times {
		p := kinetics.Params{Rmax: rmax, K: k, Time: tau}
		r, err := SingleMix(p)
		if err != nil {
			return 0, err
		}
		frac := r / rmax
		if frac < 0 || frac > 1 {
			return 0, fmt.Errorf("bank: mixed-cell fraction %v", frac)
		}
		remain *= 1 - frac
	}
	return rmax * (1 - remain), nil
}

func ScaleVolume(labTime, plantTime, labR, plantTarget float64) (float64, error) {
	if labTime <= 0 || plantTime <= 0 {
		return 0, fmt.Errorf("bank: times must be > 0")
	}
	if labR <= 0 || labR > 1 || plantTarget <= 0 || plantTarget > 1 {
		return 0, fmt.Errorf("bank: recoveries must be in (0,1]")
	}
	return (plantTime / labTime) * (plantTarget / labR), nil
}

func MixingPenalty(p kinetics.Params, n int) (float64, error) {
	cstr, batch, _, err := Approach(p, n)
	if err != nil {
		return 0, err
	}
	if batch <= 0 {
		return 0, fmt.Errorf("bank: batch recovery vanished")
	}
	return (batch - cstr) / batch, nil
}

func CellsForGap(p kinetics.Params, maxRelGap float64) (int, error) {
	if maxRelGap <= 0 || maxRelGap >= 1 {
		return 0, fmt.Errorf("bank: maxRelGap must be in (0,1)")
	}
	for n := 1; n <= 64; n++ {
		pen, err := MixingPenalty(p, n)
		if err != nil {
			return 0, err
		}
		if pen <= maxRelGap {
			return n, nil
		}
	}
	return 0, fmt.Errorf("bank: need more than 64 cells for gap %v", maxRelGap)
}

func TimeToMatchBatch(p kinetics.Params, n int) (float64, error) {
	batch, err := BatchRecovery(p)
	if err != nil {
		return 0, err
	}
	if n < 1 {
		return 0, fmt.Errorf("bank: n must be >= 1")
	}
	if batch <= 0 {
		return 0, nil
	}
	lo, hi := p.Time, p.Time*8
	hit := func(t float64) (float64, error) {
		q := p
		q.Time = t
		return CellRecovery(q, n)
	}
	for i := 0; i < 20; i++ {
		r, err := hit(hi)
		if err != nil {
			return 0, err
		}
		if r >= batch-1e-9 {
			break
		}
		hi *= 2
		if hi > 1e6 {
			return 0, fmt.Errorf("bank: cannot match batch by stretching time")
		}
	}
	for i := 0; i < 60; i++ {
		mid := 0.5 * (lo + hi)
		r, err := hit(mid)
		if err != nil {
			return 0, err
		}
		if r < batch {
			lo = mid
		} else {
			hi = mid
		}
	}
	return 0.5 * (lo + hi), nil
}

func PecletFromCells(n int) (float64, error) {
	if n < 1 {
		return 0, fmt.Errorf("bank: n must be >= 1")
	}
	return 2 * float64(n-1), nil
}

func DispersionNumber(n int) (float64, error) {
	if n < 1 {
		return 0, fmt.Errorf("bank: n must be >= 1")
	}
	if n == 1 {
		return math.Inf(1), nil
	}
	return 1 / float64(2*(n-1)), nil
}
