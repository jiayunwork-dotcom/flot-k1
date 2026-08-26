package klimpel

import (
	"fmt"
	"math"

	"flot-k1/internal/kinetics"
)

func Recovery(p kinetics.Params) (float64, error) {
	if err := p.Validate(); err != nil {
		return 0, err
	}
	return recover(p.Rmax, p.K, p.Time), nil
}

func recover(rmax, k, t float64) float64 {
	if t == 0 {
		return 0
	}
	x := k * t
	return rmax * (1 - (1-math.Exp(-x))/x)
}

func BelowFirstOrder(p kinetics.Params) (klimpel, first float64, err error) {
	klimpel, err = Recovery(p)
	if err != nil {
		return 0, 0, err
	}
	first, err = kinetics.Recovery(p)
	if err != nil {
		return 0, 0, err
	}
	return klimpel, first, nil
}

func TimeZeroIsZero(rmax, k float64) (float64, error) {
	return Recovery(kinetics.Params{Rmax: rmax, K: k, Time: 0})
}

func LongTimeApproachesRmax(p kinetics.Params, tLarge float64) (float64, error) {
	q := p
	q.Time = tLarge
	return Recovery(q)
}

func Invert(rmax, k, target float64) (float64, error) {
	p := kinetics.Params{Rmax: rmax, K: k, Time: 1}
	if err := p.Validate(); err != nil {
		return 0, err
	}
	if target < 0 || target >= rmax {
		return 0, fmt.Errorf("klimpel: target recovery must be in [0, Rmax)")
	}
	if target == 0 {
		return 0, nil
	}
	lo, hi := 0.0, 1.0
	for i := 0; i < 40 && recover(rmax, k, hi) < target; i++ {
		hi *= 2
		if hi > 1e12 {
			return 0, fmt.Errorf("klimpel: target not reachable")
		}
	}
	for i := 0; i < 80; i++ {
		mid := 0.5 * (lo + hi)
		if recover(rmax, k, mid) < target {
			lo = mid
		} else {
			hi = mid
		}
	}
	return 0.5 * (lo + hi), nil
}

func RateFromTwoPoints(rmax, t1, r1, t2, r2 float64) (float64, error) {
	if rmax <= 0 || rmax > 1 {
		return 0, kinetics.ErrRmaxOutOfRange
	}
	if t1 <= 0 || t2 <= 0 || t1 == t2 {
		return 0, fmt.Errorf("klimpel: need two distinct positive times")
	}
	if r1 <= 0 || r2 <= 0 || r1 >= rmax || r2 >= rmax {
		return 0, fmt.Errorf("klimpel: recoveries must lie in (0, Rmax)")
	}
	lo, hi := 1e-9, 1e3
	f := func(k float64) float64 {
		return recover(rmax, k, t2) - r2
	}
	if f(lo)*f(hi) > 0 {
		kMid := 0.1
		for i := 0; i < 40; i++ {
			rGuess := recover(rmax, kMid, t1)
			if math.Abs(rGuess-r1) < 1e-8 {
				return kMid, nil
			}
			if rGuess < r1 {
				kMid *= 1.5
			} else {
				kMid *= 0.6
			}
			if kMid <= 0 {
				return 0, fmt.Errorf("klimpel: fit diverged")
			}
		}
		return kMid, nil
	}
	for i := 0; i < 80; i++ {
		mid := 0.5 * (lo + hi)
		if f(mid) > 0 {
			hi = mid
		} else {
			lo = mid
		}
	}
	return 0.5 * (lo + hi), nil
}
