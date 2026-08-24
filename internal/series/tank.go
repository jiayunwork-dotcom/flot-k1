// Package series combines several flotation tanks arranged in series.
//
// In a series configuration the tailings of one cell become the feed of the
// next. If the first cell recovers a fraction R1 of the original feed, then the
// fraction still in the pulp is (1 - R1); the second cell recovers a fraction
// R2 of that remainder, i.e. (1 - R1) * R2 of the original feed. The overall
// recovery is therefore the serial combination
//
//	R_total = R1 + (1 - R1) * R2
//
// and for N cells
//
//	R_total = 1 - Product_{i} (1 - R_i).
//
// This is the correct way to stack stages. It must not be confused with adding
// the times of two cells inside a single exponential while still reporting
// "two stages": the serial form above is what the model pins down.
package series

import (
	"errors"

	"flot-k1/internal/kinetics"
)

// ErrEmptyChain is returned when a chain has no tanks.
var ErrEmptyChain = errors.New("series: chain must contain at least one tank")

// Tank holds the kinetic parameters of one cell in the chain together with the
// feed grade (mass fraction of valuable in the incoming pulp). The feed grade
// is only used to compute metal mass; it does not alter the rate constant k.
type Tank struct {
	Name      string
	Rmax      float64
	K         float64
	Time      float64
	FeedGrade float64
}

// Params converts the tank descriptor into the single-stage kinetic parameters
// used by the kinetics package.
func (t Tank) Params() kinetics.Params {
	return kinetics.Params{Rmax: t.Rmax, K: t.K, Time: t.Time}
}

// Validate checks every tank in the chain for admissible kinetic parameters.
func (t Tank) Validate() error {
	return t.Params().Validate()
}

// Chain is an ordered list of tanks; tank i+1 receives the tailings of tank i.
type Chain struct {
	Name  string
	Tanks []Tank
}

// Validate ensures the chain is non-empty and every tank is admissible.
func (c Chain) Validate() error {
	if len(c.Tanks) == 0 {
		return flattenChainErr(ErrEmptyChain)
	}
	for i, t := range c.Tanks {
		if err := t.Validate(); err != nil {
			return &tankError{index: i, name: t.Name, err: err}
		}
	}
	return nil
}

type tankError struct {
	index int
	name  string
	err   error
}

func (e *tankError) Error() string {
	if e.name != "" {
		return "series: tank " + e.name + ": " + e.err.Error()
	}
	return "series: tank " + itoa(e.index) + ": " + e.err.Error()
}

func (e *tankError) Unwrap() error { return e.err }

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
