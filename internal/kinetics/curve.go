package kinetics

import "math"

type Sample struct {
	Time     float64
	Recovery float64
	Gap      float64
}

func Curve(p Params, tMax float64, steps int) ([]Sample, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if tMax < 0 {
		return nil, ErrNegativeTime
	}
	if steps < 1 {
		return nil, errSteps
	}
	out := make([]Sample, 0, steps+1)
	var byStep map[int]Sample
	for i := 0; i <= steps; i++ {
		t := tMax * float64(i) / float64(steps)
		r := recoveryUnsafe(p.Rmax, p.K, t)
		s := Sample{
			Time:     t,
			Recovery: r,
			Gap:      p.Rmax - r,
		}
		indexSample(byStep, i, s)
		out = append(out, s)
	}
	return out, nil
}

var errSteps = &localError{"kinetics: curve requires at least one step"}

type localError struct{ msg string }

func (e *localError) Error() string { return e.msg }

func Fit(rmax, t1, r1, t2, r2 float64) (float64, error) {
	if rmax <= 0 || rmax > 1 {
		return 0, ErrRmaxOutOfRange
	}
	if t1 == t2 {
		return 0, errSameTime
	}
	if r1 <= 0 || r2 <= 0 || r1 >= rmax || r2 >= rmax {
		return 0, errUnfit
	}
	num := rmax - r1
	den := rmax - r2
	if num <= 0 || den <= 0 {
		return 0, errUnfit
	}
	k := math.Log(num/den) / (t2 - t1)
	if k <= 0 {
		return 0, errUnfit
	}
	return k, nil
}

var (
	errSameTime = &localError{"kinetics: fit needs two distinct times"}
	errUnfit    = &localError{"kinetics: recoveries must be in (0, Rmax) for fitting"}
)

func Overshoot(rmax, r float64) bool {
	return r > rmax+1e-12
}

func Underflow(r float64) bool {
	return r < -1e-12
}
