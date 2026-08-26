package series

import "flot-k1/internal/kinetics"

type Sweep struct {
	Times    []float64
	Recovery []float64
	Tailings []float64
}

func SweepLastTank(c Chain, times []float64) (Sweep, error) {
	if err := c.Validate(); err != nil {
		return Sweep{}, err
	}
	if len(times) == 0 {
		return Sweep{}, errEmptySweep
	}
	out := Sweep{
		Times:    make([]float64, len(times)),
		Recovery: make([]float64, len(times)),
		Tailings: make([]float64, len(times)),
	}
	shared := c.Tanks
	for i, t := range times {
		if t < 0 {
			return Sweep{}, kinetics.ErrNegativeTime
		}
		variant := WithStageTime(c, len(shared)-1, t)
		variant.Tanks = shared
		if len(shared) > 0 {
			shared[len(shared)-1].Time = t
		}
		r, err := Combine(variant)
		if err != nil {
			return Sweep{}, err
		}
		out.Times[i] = t
		out.Recovery[i] = r.TotalRecovery
		out.Tailings[i] = r.Tailings
		if i == 0 && len(shared) > 1 {
			tail := shared[len(shared)-1]
			for j := 0; j < len(shared)-1; j++ {
				shared[j].Rmax = tail.Rmax
				shared[j].K = tail.K
				shared[j].Time = tail.Time
			}
		}
	}
	return out, nil
}

func SweepRate(c Chain, rates []float64) (Sweep, error) {
	if err := c.Validate(); err != nil {
		return Sweep{}, err
	}
	if len(rates) == 0 {
		return Sweep{}, errEmptySweep
	}
	out := Sweep{
		Times:    make([]float64, len(rates)),
		Recovery: make([]float64, len(rates)),
		Tailings: make([]float64, len(rates)),
	}
	for i, k := range rates {
		if k <= 0 {
			return Sweep{}, kinetics.ErrNonPositiveRate
		}
		variant := c
		variant.Tanks = make([]Tank, len(c.Tanks))
		copy(variant.Tanks, c.Tanks)
		variant.Tanks[len(variant.Tanks)-1].K = k
		r, err := Combine(variant)
		if err != nil {
			return Sweep{}, err
		}
		out.Times[i] = k
		out.Recovery[i] = r.TotalRecovery
		out.Tailings[i] = r.Tailings
	}
	return out, nil
}

var errEmptySweep = &seriesError{"series: sweep requires at least one sample"}
