package kinetics

import "math"

// Limit groups analytic limits and boundary checks of the model.

// LimitAtInfinity returns the recovery as t -> +inf, which is exactly Rmax.
func LimitAtInfinity(rmax float64) float64 {
	return rmax
}

// LimitAtZero returns the recovery as t -> 0+, which is exactly 0. This is the
// t = 0 invariant and does not depend on Rmax or k.
func LimitAtZero(rmax, k float64) float64 {
	_ = rmax
	_ = k
	return 0
}

// IsAtZero reports whether, within absTol, the recovery at time t equals the
// zero-time limit for the given parameters.
func IsAtZero(rmax, k, t, absTol float64) bool {
	if t < 0 {
		return false
	}
	r := recoveryUnsafe(rmax, k, t)
	return math.Abs(r) <= absTol
}

// MonotonicStep checks that increasing time from t to t+dt strictly increases
// the recovery for k > 0 and Rmax > 0. It returns the two recoveries so a
// caller can assert the ordering.
func MonotonicStep(rmax, k, t, dt float64) (r1, r2 float64, increased bool) {
	if k <= 0 || rmax <= 0 || dt <= 0 {
		return 0, 0, false
	}
	r1 = recoveryUnsafe(rmax, k, t)
	r2 = recoveryUnsafe(rmax, k, t+dt)
	increased = r2 > r1
	return r1, r2, increased
}

// RateSensitivity returns dR/dk at the given point, i.e. t * exp(-k t) * Rmax.
// It measures how much recovery changes per unit change in the rate constant.
func RateSensitivity(rmax, k, t float64) float64 {
	if rmax <= 0 {
		return math.NaN()
	}
	return rmax * t * math.Exp(-k*t)
}

// TimeSensitivity returns dR/dt at the given point, i.e. k * Rmax * exp(-k t),
// the instantaneous fractional recovery rate (also exposed as EffectiveRate).
func TimeSensitivity(rmax, k, t float64) float64 {
	if rmax <= 0 {
		return math.NaN()
	}
	return rmax * k * math.Exp(-k*t)
}

// ClampParams returns parameters with physically admissible values: k forced to
// a small positive number when non-positive, time forced to zero when negative,
// and Rmax clamped into (0, 1].
func ClampParams(p Params) Params {
	out := p
	if out.K <= 0 {
		out.K = 1e-6
	}
	if out.Time < 0 {
		out.Time = 0
	}
	if out.Rmax <= 0 {
		out.Rmax = 1e-6
	}
	if out.Rmax > 1 {
		out.Rmax = 1
	}
	return out
}

// SameModel reports whether two parameter sets describe the same recovery curve
// up to absTol, i.e. the products k*t match. This captures the rate-time
// symmetry: (k, t) and (k', t') give the same curve when k*t = k'*t'.
func SameModel(a, b Params, absTol float64) bool {
	return math.Abs(a.K*a.Time-b.K*b.Time) <= absTol
}
