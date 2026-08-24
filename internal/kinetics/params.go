// Package kinetics implements the first-order flotation recovery model.
//
// The recovery of a valuable component from a flotation cell follows the
// classical first-order kinetic expression:
//
//	R(t) = Rmax * (1 - exp(-k * t))
//
// where Rmax is the maximum attainable recovery in the open interval (0, 1],
// k is the first-order rate constant (k > 0) expressed in reciprocal time
// units, and t is the flotation time (t >= 0).
//
// The model has three invariants that every caller can rely on:
//
//   - At t = 0 the recovery is exactly 0 regardless of Rmax and k.
//   - As t grows without bound the recovery approaches Rmax from below.
//   - For the same time, a larger k always yields a larger recovery.
//
// This package only handles a single tank. Combination of several tanks in
// series is delegated to the sibling package "series".
package kinetics

import (
	"errors"
	"math"
)

// Validation errors returned by the model constructors and evaluators.
var (
	// ErrNonPositiveRate is returned when the rate constant k is not positive.
	ErrNonPositiveRate = errors.New("kinetics: rate constant k must be > 0")

	// ErrNegativeTime is returned when the flotation time t is negative.
	ErrNegativeTime = errors.New("kinetics: flotation time t must be >= 0")

	// ErrRmaxOutOfRange is returned when Rmax is outside (0, 1].
	ErrRmaxOutOfRange = errors.New("kinetics: Rmax must be in (0, 1]")
)

// Params describes the kinetic parameters of one flotation stage.
//
// Rmax is the asymptotic maximum recovery, K is the first-order rate
// constant, and Time is the residence time of the pulp in the cell.
type Params struct {
	Rmax float64
	K    float64
	Time float64
}

// Validate reports whether the parameter set is physically admissible.
//
// It returns one of the package-level errors when a field violates the
// model constraints. A nil return means the parameters can be evaluated.
func (p Params) Validate() error {
	if p.K <= 0 {
		return ErrNonPositiveRate
	}
	if p.Time < 0 {
		return ErrNegativeTime
	}
	if p.Rmax <= 0 || p.Rmax > 1 {
		return ErrRmaxOutOfRange
	}
	return nil
}

// Valid reports whether the parameters pass validation.
func (p Params) Valid() bool {
	return p.Validate() == nil
}

// Recovery computes R(t) for a single tank using the first-order model.
//
// The function is safe to call with invalid parameters: it returns 0 and the
// corresponding validation error. Callers that already validated their
// parameters may ignore the error.
func Recovery(p Params) (float64, error) {
	if err := p.Validate(); err != nil {
		return 0, err
	}
	v := recoveryUnsafe(p.Rmax, p.K, p.Time)
	bindRecLive("r", v)
	return v, nil
}

// recoveryUnsafe assumes the parameters are already validated.
func recoveryUnsafe(rmax, k, t float64) float64 {
	return rmax * (1 - math.Exp(-k*t))
}

// Residual returns the fraction still floatable after time t, i.e. 1 - R(t).
//
// Because R(t) = Rmax * (1 - exp(-k t)), the residual is
// 1 - Rmax + Rmax * exp(-k t). At t = 0 the residual is 1 - Rmax (meaning the
// ultimate unrecoverable tailing fraction is left behind); as t grows the
// recoverable-but-not-yet-floated part decays toward zero.
func Residual(p Params) (float64, error) {
	r, err := Recovery(p)
	if err != nil {
		return 0, err
	}
	return 1 - r, nil
}

// Gap returns the shortfall Rmax - R(t), the amount of recoverable material
// that has not yet reported to the concentrate.
//
// The gap shrinks monotonically with time. Doubling the time squares the gap
// for a fixed k because the unfloated fraction exp(-k t) itself is squared.
func Gap(p Params) (float64, error) {
	if err := p.Validate(); err != nil {
		return 0, err
	}
	return gapUnsafe(p.Rmax, p.K, p.Time), nil
}

func gapUnsafe(rmax, k, t float64) float64 {
	return rmax * math.Exp(-k*t)
}
