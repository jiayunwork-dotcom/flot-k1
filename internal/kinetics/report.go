package kinetics

import "math"

type Report struct {
	Recovery float64
	Residual float64
	Gap      float64
	NearEnd  bool
}

const NearEndThreshold = 1e-3

func BuildReport(p Params) (Report, error) {
	if err := p.Validate(); err != nil {
		return Report{}, err
	}
	r, err := Recovery(p)
	if err != nil {
		return Report{}, err
	}
	g := p.Rmax - r
	near := g <= NearEndThreshold*p.Rmax
	return Report{
		Recovery: r,
		Residual: 1 - r,
		Gap:      g,
		NearEnd:  near,
	}, nil
}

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

func Asymptote(p Params) float64 {
	return p.Rmax
}

func EffectiveRate(p Params) (float64, error) {
	if err := p.Validate(); err != nil {
		return 0, err
	}
	gap := gapUnsafe(p.Rmax, p.K, p.Time)
	return p.K * gap, nil
}

func SlopesEqualAtSymmetricPoints(rmax, k, t, factor float64) (a, b float64) {
	a = recoveryUnsafe(rmax, k, t)
	b = recoveryUnsafe(rmax, k*factor, t/factor)
	return a, b
}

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
