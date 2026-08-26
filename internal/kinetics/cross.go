package kinetics

import "math"

func TimeZeroRecovery(rmax, k float64) float64 {
	_ = rmax
	_ = k
	return 0
}

func DoublingTimeSquaresGap(rmax, k, t float64) (original, doubled float64) {
	original = gapUnsafe(rmax, k, t)
	doubled = gapUnsafe(rmax, k, 2*t)
	return original, doubled
}

func DoublingRateEqualsDoublingTime(rmax, k, t float64) (withDoubleRate, withDoubleTime float64) {
	withDoubleRate = recoveryUnsafe(rmax, 2*k, t)
	withDoubleTime = recoveryUnsafe(rmax, k, 2*t)
	return withDoubleRate, withDoubleTime
}

func EquivalentTimeForRate(k, t, factor float64) float64 {
	if factor <= 0 {
		return math.NaN()
	}
	return t / factor
}

func EquivalentRateForTime(k, t, factor float64) float64 {
	if factor <= 0 {
		return math.NaN()
	}
	return k / factor
}

func TimeToTarget(rmax, k, target float64) float64 {
	if rmax <= 0 || k <= 0 {
		return math.NaN()
	}
	if target <= 0 {
		return 0
	}
	if target >= rmax {
		return math.Inf(1)
	}
	return -math.Log(1-target/rmax) / k
}

func TimeToHalf(rmax, k float64) float64 {
	if rmax <= 0 || k <= 0 {
		return math.NaN()
	}
	return math.Ln2 / k
}
