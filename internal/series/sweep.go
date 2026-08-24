package series

import "flot-k1/internal/kinetics"

// Sweep evaluates the chain over a grid of times for the final tank while the
// earlier tanks keep their settings. It is useful for plotting how the total
// recovery approaches its asymptote as the last stage is given more residence
// time.
type Sweep struct {
	Times    []float64
	Recovery []float64
	Tailings []float64
}

// SweepLastTank builds the grid. times must be non-empty and non-negative.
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
	for i, t := range times {
		if t < 0 {
			return Sweep{}, kinetics.ErrNegativeTime
		}
		variant := c
		variant.Tanks = make([]Tank, len(c.Tanks))
		copy(variant.Tanks, c.Tanks)
		variant.Tanks[len(variant.Tanks)-1].Time = t
		r, err := Combine(variant)
		if err != nil {
			return Sweep{}, err
		}
		out.Times[i] = t
		out.Recovery[i] = r.TotalRecovery
		out.Tailings[i] = r.Tailings
	}
	return out, nil
}

// SweepRate builds the grid by varying the final tank's rate constant k while
// holding its time fixed. It shows how a faster rate accelerates convergence to
// the asymptote.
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
