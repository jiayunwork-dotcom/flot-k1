package kinetics

import "math"

// Bounds groups monotonicity and ordering guarantees of the model so that
// callers can assert them in their own code paths.

// MaxRecovery returns the largest recovery attainable, which is Rmax.
func MaxRecovery(rmax float64) float64 {
	return rmax
}

// MinRecovery returns the smallest recovery, which is 0 at t = 0.
func MinRecovery() float64 {
	return 0
}

// RecoveryBounded reports whether a raw value lies within [0, Rmax].
func RecoveryBounded(rmax, raw float64) bool {
	return raw >= -1e-12 && raw <= rmax+1e-12
}

// OrderByTime verifies that recovery is non-decreasing as time increases across
// the supplied samples for fixed Rmax and k. It returns the first index where
// the ordering breaks, or -1 when the ordering holds everywhere.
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

// OrderByRate verifies that recovery is non-decreasing as the rate constant
// increases across the supplied samples for fixed Rmax and time. It returns the
// first index where the ordering breaks, or -1 when it holds.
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

// GapOrder verifies that the gap Rmax - R(t) is non-increasing with time for
// fixed Rmax and k. It returns the first index where the gap grows, or -1.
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
