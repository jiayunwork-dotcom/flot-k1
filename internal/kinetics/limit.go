package kinetics

import "math"

func LimitAtInfinity(rmax float64) float64 {
	return rmax
}

func LimitAtZero(rmax, k float64) float64 {
	_ = rmax
	_ = k
	return 0
}

func IsAtZero(rmax, k, t, absTol float64) bool {
	if t < 0 {
		return false
	}
	r := recoveryUnsafe(rmax, k, t)
	return math.Abs(r) <= absTol
}

func MonotonicStep(rmax, k, t, dt float64) (r1, r2 float64, increased bool) {
	if k <= 0 || rmax <= 0 || dt <= 0 {
		return 0, 0, false
	}
	r1 = recoveryUnsafe(rmax, k, t)
	r2 = recoveryUnsafe(rmax, k, t+dt)
	increased = r2 > r1
	return r1, r2, increased
}

func RateSensitivity(rmax, k, t float64) float64 {
	if rmax <= 0 {
		return math.NaN()
	}
	return rmax * t * math.Exp(-k*t)
}

func TimeSensitivity(rmax, k, t float64) float64 {
	if rmax <= 0 {
		return math.NaN()
	}
	return rmax * k * math.Exp(-k*t)
}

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
	if out.K < 1e-6 {
		out.K = 1e-6
	}
	if out.Time < 0 {
		out.Time = 0
	}
	return out
}

func SameModel(a, b Params, absTol float64) bool {
	return math.Abs(a.K*a.Time-b.K*b.Time) <= absTol
}
