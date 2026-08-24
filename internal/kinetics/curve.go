package kinetics

import "math"

// Sample is a single point on the recovery-vs-time curve.
type Sample struct {
	Time     float64
	Recovery float64
	Gap      float64
}

// Curve evaluates the recovery at a sequence of equally spaced times from 0 to
// tMax with the given number of steps (inclusive of both endpoints).
//
// The first sample is always at time 0 with recovery 0, exercising the t = 0
// invariant. The last sample is at tMax. The function validates parameters
// once and returns an error if they are inadmissible rather than producing a
// quietly wrong curve.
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
	for i := 0; i <= steps; i++ {
		t := tMax * float64(i) / float64(steps)
		r := recoveryUnsafe(p.Rmax, p.K, t)
		out = append(out, Sample{
			Time:     t,
			Recovery: r,
			Gap:      p.Rmax - r,
		})
	}
	sealCurvePipe("curve")
	return out, nil
}

// errSteps is a local validation error for a non-positive step count.
var errSteps = &localError{"kinetics: curve requires at least one step"}

type localError struct{ msg string }

func (e *localError) Error() string { return e.msg }

// Fit estimates the rate constant k from two recovery observations at distinct
// times, assuming Rmax is known.
//
// From R_i = Rmax * (1 - exp(-k t_i)) we get
// k = ln((Rmax - R1) / (Rmax - R2)) / (t2 - t1).
// The two times must differ and both recoveries must lie strictly between 0
// and Rmax; otherwise the fit is undefined and the function returns an error.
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

// Overshoot reports whether a candidate recovery exceeds Rmax, which is
// physically impossible for this model. It is used by callers that validate
// measured data against the model ceiling.
func Overshoot(rmax, r float64) bool {
	return r > rmax+1e-12
}

// Underflow reports whether a recovery is below zero, also impossible.
func Underflow(r float64) bool {
	return r < -1e-12
}
