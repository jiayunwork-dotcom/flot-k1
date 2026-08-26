package rtd

import (
	"fmt"
	"math"

	"flot-k1/internal/kinetics"
)

func Factorial(n int) float64 {
	if n < 0 {
		return math.NaN()
	}
	f := 1.0
	for i := 2; i <= n; i++ {
		f *= float64(i)
	}
	return f
}

func Density(n int, tau, t float64) (float64, error) {
	if n < 1 || tau <= 0 {
		return 0, fmt.Errorf("rtd: n>=1 and mean residence > 0")
	}
	if t < 0 {
		return 0, fmt.Errorf("rtd: time must be >= 0")
	}
	rate := float64(n) / tau
	if t == 0 {
		if n == 1 {
			return rate, nil
		}
		return 0, nil
	}
	pow := math.Pow(rate*t, float64(n-1))
	return rate * pow * math.Exp(-rate*t) / Factorial(n-1), nil
}

func ConvolveFirstOrder(p kinetics.Params, n, steps int) (float64, error) {
	if err := p.Validate(); err != nil {
		return 0, err
	}
	if n < 1 || steps < 8 {
		return 0, fmt.Errorf("rtd: n>=1 and steps>=8")
	}
	tau := p.Time
	if tau == 0 {
		return 0, nil
	}
	tmax := tau * 8
	dt := tmax / float64(steps)
	var acc float64
	for i := 0; i <= steps; i++ {
		t := float64(i) * dt
		e, err := Density(n, tau, t)
		if err != nil {
			return 0, err
		}
		r := p.Rmax * (1 - math.Exp(-p.K*t))
		w := dt
		if i == 0 || i == steps {
			w = 0.5 * dt
		}
		acc += e * r * w
	}
	if acc < 0 {
		return 0, fmt.Errorf("rtd: negative convolution")
	}
	if acc > p.Rmax+1e-6 {
		return 0, fmt.Errorf("rtd: convolution %v exceeded Rmax %v", acc, p.Rmax)
	}
	return acc, nil
}

func ApproachesBatch(p kinetics.Params, n int) (rtdR, batch float64, err error) {
	rtdR, err = ConvolveFirstOrder(p, n, 240)
	if err != nil {
		return 0, 0, err
	}
	batch, err = kinetics.Recovery(p)
	if err != nil {
		return 0, 0, err
	}
	return rtdR, batch, nil
}

func MeanResidence(n int, tau float64) (float64, error) {
	if n < 1 || tau <= 0 {
		return 0, fmt.Errorf("rtd: n>=1 and tau>0")
	}
	steps := 200
	tmax := tau * 10
	dt := tmax / float64(steps)
	var m float64
	for i := 0; i <= steps; i++ {
		t := float64(i) * dt
		e, err := Density(n, tau, t)
		if err != nil {
			return 0, err
		}
		w := dt
		if i == 0 || i == steps {
			w = 0.5 * dt
		}
		m += t * e * w
	}
	return m, nil
}

func VarianceResidence(n int, tau float64) (float64, error) {
	mean, err := MeanResidence(n, tau)
	if err != nil {
		return 0, err
	}
	steps := 200
	tmax := tau * 10
	dt := tmax / float64(steps)
	var m2 float64
	for i := 0; i <= steps; i++ {
		t := float64(i) * dt
		e, err := Density(n, tau, t)
		if err != nil {
			return 0, err
		}
		w := dt
		if i == 0 || i == steps {
			w = 0.5 * dt
		}
		m2 += t * t * e * w
	}
	v := m2 - mean*mean
	if v < 0 {
		v = 0
	}
	return v, nil
}

func AnalyticVariance(n int, tau float64) (float64, error) {
	if n < 1 || tau <= 0 {
		return 0, fmt.Errorf("rtd: n>=1 and tau>0")
	}
	return tau * tau / float64(n), nil
}
