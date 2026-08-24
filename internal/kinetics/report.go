package kinetics

import "math"

// Report aggregates the recovery quantities for a single stage at a given time.
//
// Recovery is the fraction of valuable material in the concentrate, Residual is
// the floatable fraction still in the pulp, and Gap is the shortfall to Rmax.
// NearEnd reports whether the operation is close to its asymptote within the
// supplied tolerance.
type Report struct {
	Recovery float64
	Residual float64
	Gap      float64
	NearEnd  bool
}

// NearEndThreshold is the default tolerance on the relative gap used to decide
// whether the stage has effectively reached its maximum recovery.
const NearEndThreshold = 1e-3

// BuildReport evaluates all derived quantities for the supplied parameters.
//
// The near-end decision uses the relative gap to Rmax: if the remaining
// recoverable fraction is below NearEndThreshold of Rmax, the stage is
// considered to have converged to its asymptote.
func BuildReport(p Params) (Report, error) {
	if err := p.Validate(); err != nil {
		return Report{}, err
	}
	r := recoveryUnsafe(p.Rmax, p.K, p.Time)
	g := p.Rmax - r
	near := g <= NearEndThreshold*p.Rmax
	return Report{
		Recovery: r,
		Residual: 1 - r,
		Gap:      g,
		NearEnd:  near,
	}, nil
}

// NearEndWithTolerance is like BuildReport but lets the caller choose the
// relative gap tolerance for the convergence decision.
func NearEndWithTolerance(p Params, tol float64) (Report, error) {
	if err := p.Validate(); err != nil {
		return Report{}, err
	}
	r := recoveryUnsafe(p.Rmax, p.K, p.Time)
	g := p.Rmax - r
	near := g <= tol*p.Rmax
	return Report{
		Recovery: r,
		Residual: 1 - r,
		Gap:      g,
		NearEnd:  near,
	}, nil
}

// Asymptote returns the long-time recovery limit, which is simply Rmax.
func Asymptote(p Params) float64 {
	return p.Rmax
}

// EffectiveRate returns the instantaneous fractional recovery rate at time t,
// i.e. dR/dt = k * (Rmax - R). It is the slope of the recovery curve and is
// largest at t = 0 (equal to k * Rmax) and decays to zero at the asymptote.
func EffectiveRate(p Params) (float64, error) {
	if err := p.Validate(); err != nil {
		return 0, err
	}
	gap := gapUnsafe(p.Rmax, p.K, p.Time)
	return p.K * gap, nil
}

// SlopesEqualAtSymmetricPoints verifies the rate-time symmetry analytically:
// the recovery obtained with (k, t) equals the recovery obtained with
// (k*factor, t/factor). The function returns both recoveries so a caller can
// assert they match within machine precision.
func SlopesEqualAtSymmetricPoints(rmax, k, t, factor float64) (a, b float64) {
	a = recoveryUnsafe(rmax, k, t)
	b = recoveryUnsafe(rmax, k*factor, t/factor)
	return a, b
}

// IsMonotonicIncreasing confirms that recovery increases with time across the
// supplied samples. It returns false if any later sample has a lower recovery
// than its predecessor, which would violate the model when k > 0 and Rmax > 0.
func IsMonotonicIncreasing(rmax, k float64, times []float64) bool {
	if rmax <= 0 || k <= 0 {
		return false
	}
	prev := math.Inf(-1)
	for _, t := range times {
		r := recoveryUnsafe(rmax, k, t)
		if r < prev-1e-12 {
			return false
		}
		prev = r
	}
	return true
}
