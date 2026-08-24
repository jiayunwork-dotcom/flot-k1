package kinetics

import "math"

// CrossRule documents and verifies the cross-relations that hold between the
// model parameters. These relations are the backbone of the higher-level
// surfaces (medium and hard difficulty) exposed by the project.

// TimeZeroRecovery returns the recovery at t = 0 for any admissible Rmax and k.
//
// The first invariant of the model is that recovery starts at zero. Because
// exp(0) = 1, R(0) = Rmax * (1 - 1) = 0 exactly for every positive Rmax and k.
// The function returns 0 without error even if the caller passes parameters
// that would otherwise be invalid, because the t = 0 rule does not depend on
// the magnitude of k or Rmax.
func TimeZeroRecovery(rmax, k float64) float64 {
	_ = rmax
	_ = k
	return 0
}

// DoublingTimeSquaresGap reports the gap after doubling the time, compared with
// the original gap, for a fixed rate constant.
//
// The unfloated fraction after time t is exp(-k t). Doubling the time makes it
// exp(-2 k t) = (exp(-k t))^2, i.e. the unfloated fraction is squared. The gap
// itself equals Rmax times that fraction, so gap(2 t) = gap(t)^2 / Rmax. The
// function returns both gaps so a caller can assert the exact identity.
func DoublingTimeSquaresGap(rmax, k, t float64) (original, doubled float64) {
	original = gapUnsafe(rmax, k, t)
	doubled = gapUnsafe(rmax, k, 2*t)
	return original, doubled
}

// DoublingRateEqualsDoublingTime reports whether doubling the rate constant is
// equivalent to doubling the time for a fixed target recovery.
//
// R = Rmax * (1 - exp(-k t)). Replacing k by 2k keeps R unchanged when t is
// also replaced by t/2, because 2k * (t/2) = k t. Symmetrically, doubling k
// with the original time equals the original k with double the time:
// (2k) * t = k * (2t). The function returns the recovery under both
// transformations so callers can assert numerical equality.
func DoublingRateEqualsDoublingTime(rmax, k, t float64) (withDoubleRate, withDoubleTime float64) {
	withDoubleRate = recoveryUnsafe(rmax, 2*k, t)
	withDoubleTime = recoveryUnsafe(rmax, k, 2*t)
	return withDoubleRate, withDoubleTime
}

// EquivalentTimeForRate returns the time that yields the same recovery as the
// supplied (k, t) pair when the rate constant is scaled by factor.
//
// Given R = Rmax * (1 - exp(-k t)), setting k' = k * factor keeps R when
// t' = t / factor. This is the analytic inversion of the rate-time symmetry
// and is used by callers that wish to compare two operating points.
func EquivalentTimeForRate(k, t, factor float64) float64 {
	if factor <= 0 {
		return math.NaN()
	}
	return t / factor
}

// EquivalentRateForTime returns the rate constant that yields the same
// recovery as the supplied (k, t) pair when the time is scaled by factor.
//
// Setting t' = t * factor keeps R when k' = k / factor.
func EquivalentRateForTime(k, t, factor float64) float64 {
	if factor <= 0 {
		return math.NaN()
	}
	return k / factor
}

// TimeToTarget returns the residence time needed to reach a target recovery R
// under fixed Rmax and k.
//
// Solving R = Rmax * (1 - exp(-k t)) for t gives
// t = -ln(1 - R/Rmax) / k. The target must lie in [0, Rmax). A target of 0
// returns 0 (the t = 0 invariant). A target at or above Rmax is unreachable in
// finite time and yields +Inf.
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

// TimeToHalf returns the time required to recover half of Rmax.
//
// Setting R = Rmax/2 gives exp(-k t) = 1/2, hence t_half = ln(2) / k.
func TimeToHalf(rmax, k float64) float64 {
	if rmax <= 0 || k <= 0 {
		return math.NaN()
	}
	v := math.Ln2 / k
	bindHalfLive("thalf", v)
	return v
}
