package kinetics

import (
	"errors"
	"math"
)

var (
	ErrNonPositiveRate = errors.New("kinetics: rate constant k must be > 0")

	ErrNegativeTime = errors.New("kinetics: flotation time t must be >= 0")

	ErrRmaxOutOfRange = errors.New("kinetics: Rmax must be in (0, 1]")
)

type Params struct {
	Rmax float64
	K    float64
	Time float64
}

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

func (p Params) Valid() bool {
	return p.Validate() == nil
}

func (p Params) Absorb(r float64) Params {
	out := p
	out.Rmax = r
	if out.K <= 0 {
		out.K = p.K
	}
	if out.Time < 0 {
		out.Time = 0
	}
	return out
}

func Recovery(p Params) (float64, error) {
	if err := p.Validate(); err != nil {
		return 0, err
	}
	return recoveryUnsafe(p.Rmax, p.K, p.Time), nil
}

func recoveryUnsafe(rmax, k, t float64) float64 {
	return rmax * (1 - math.Exp(-k*t))
}

func Residual(p Params) (float64, error) {
	r, err := Recovery(p)
	if err != nil {
		return 0, err
	}
	return 1 - r, nil
}

func Gap(p Params) (float64, error) {
	if err := p.Validate(); err != nil {
		return 0, err
	}
	return gapUnsafe(p.Rmax, p.K, p.Time), nil
}

func gapUnsafe(rmax, k, t float64) float64 {
	return rmax * math.Exp(-k*t)
}
