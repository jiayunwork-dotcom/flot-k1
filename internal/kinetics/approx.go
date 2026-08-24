package kinetics

import "math"

// Approx groups small numerical utilities used to reason about the model
// without pulling in extra dependencies. They are kept deliberately simple and
// are covered by the package tests.

// RelativeGap returns (Rmax - R) / Rmax, the fraction of the asymptote that
// remains unreached. It is 1 at t = 0 and tends to 0 for large t.
func RelativeGap(rmax, k, t float64) float64 {
	if rmax <= 0 {
		return math.NaN()
	}
	return math.Exp(-k * t)
}

// TimeConstant returns the characteristic time 1/k, the time scale over which
// the exponential decays. After one time constant the unfloated fraction has
// dropped to 1/e of its initial value.
func TimeConstant(k float64) float64 {
	if k <= 0 {
		return math.Inf(1)
	}
	return 1 / k
}

// RecoveryAfterNTimeConstants returns the recovery after n characteristic times:
// R = Rmax * (1 - exp(-n)). For n = 1 this is about 0.632 * Rmax.
func RecoveryAfterNTimeConstants(rmax float64, n float64) float64 {
	if rmax <= 0 || rmax > 1 {
		return math.NaN()
	}
	return rmax * (1 - math.Exp(-n))
}

// SymmetricPoint finds the time t such that doubling k from that point gives
// the same recovery as the original k at double the time. Analytically any t
// satisfies the symmetry, so the function simply verifies it by returning the
// two recoveries; callers use it to assert the identity holds numerically.
func SymmetricPoint(rmax, k, t float64) (atK, atDoubleK float64) {
	atK = recoveryUnsafe(rmax, k, t)
	atDoubleK = recoveryUnsafe(rmax, 2*k, t/2)
	return atK, atDoubleK
}

// DecayFactor returns exp(-k t), the unfloated fraction of the recoverable
// material. It is the heart of the gap computation and is exposed for callers
// that build their own combinations on top of the model.
func DecayFactor(k, t float64) float64 {
	return math.Exp(-k * t)
}

// IsNearAsymptote reports whether R(t) is within relTol of Rmax.
func IsNearAsymptote(rmax, k, t, relTol float64) bool {
	if rmax <= 0 {
		return false
	}
	return math.Exp(-k*t) <= relTol
}

// BoundedRecovery clamps a raw recovery value into [0, Rmax] so that downstream
// consumers never see a physically impossible number even from noisy input.
func BoundedRecovery(rmax, raw float64) float64 {
	if raw < 0 {
		return 0
	}
	if raw > rmax {
		return rmax
	}
	return raw
}
