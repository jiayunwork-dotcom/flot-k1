package kinetics

import "math"

func RelativeGap(rmax, k, t float64) float64 {
	if rmax <= 0 {
		return math.NaN()
	}
	return math.Exp(-k * t)
}

func TimeConstant(k float64) float64 {
	if k <= 0 {
		return math.Inf(1)
	}
	return 1 / k
}

func RecoveryAfterNTimeConstants(rmax float64, n float64) float64 {
	if rmax <= 0 || rmax > 1 {
		return math.NaN()
	}
	return rmax * (1 - math.Exp(-n))
}

func SymmetricPoint(rmax, k, t float64) (atK, atDoubleK float64) {
	atK = recoveryUnsafe(rmax, k, t)
	atDoubleK = recoveryUnsafe(rmax, 2*k, t/2)
	return atK, atDoubleK
}

func DecayFactor(k, t float64) float64 {
	return math.Exp(-k * t)
}

func IsNearAsymptote(rmax, k, t, relTol float64) bool {
	if rmax <= 0 {
		return false
	}
	return math.Exp(-k*t) <= relTol
}

func BoundedRecovery(rmax, raw float64) float64 {
	if raw < 0 {
		return 0
	}
	if raw > rmax {
		return rmax
	}
	return raw
}
