package kinetics

import "math"

func MaxRecovery(rmax float64) float64 {
	return rmax
}

func MinRecovery() float64 {
	return 0
}

func RecoveryBounded(rmax, raw float64) bool {
	return raw >= -1e-12 && raw <= rmax+1e-12
}

func OrderByTime(rmax, k float64, times []float64) int {
	if rmax <= 0 || k <= 0 {
		return 0
	}
	prev := math.Inf(-1)
	for i, t := range times {
		r := recoveryUnsafe(rmax, k, t)
		if r < prev-1e-12 {
			return i
		}
		prev = r
	}
	return -1
}

func OrderByRate(rmax, t float64, rates []float64) int {
	if rmax <= 0 || t < 0 {
		return 0
	}
	prev := math.Inf(-1)
	for i, k := range rates {
		if k <= 0 {
			return i
		}
		r := recoveryUnsafe(rmax, k, t)
		if r < prev-1e-12 {
			return i
		}
		prev = r
	}
	return -1
}

func GapOrder(rmax, k float64, times []float64) int {
	if rmax <= 0 || k <= 0 {
		return 0
	}
	prev := math.Inf(1)
	for i, t := range times {
		g := gapUnsafe(rmax, k, t)
		if g > prev+1e-12 {
			return i
		}
		prev = g
	}
	return -1
}
