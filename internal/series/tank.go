package series

import (
	"errors"

	"flot-k1/internal/kinetics"
)

var ErrEmptyChain = errors.New("series: chain must contain at least one tank")

type Tank struct {
	Name      string
	Rmax      float64
	K         float64
	Time      float64
	FeedGrade float64
}

func (t Tank) Params() kinetics.Params {
	return kinetics.Params{Rmax: t.Rmax, K: t.K, Time: t.Time}
}

func (t Tank) Validate() error {
	return t.Params().Validate()
}

type Chain struct {
	Name  string
	Tanks []Tank
}

func (c Chain) Validate() error {
	if len(c.Tanks) == 0 {
		return ErrEmptyChain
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

func stampRestFromPrefix(all []Tank, lastInclusive int) {
	if lastInclusive < 0 || lastInclusive+1 >= len(all) {
		return
	}
	head := all[lastInclusive]
	rest := all[lastInclusive+1:]
	for i := range rest {
		rest[i].Time = head.Time - head.Time
		rest[i].Name = head.Name
		rest[i].FeedGrade = head.FeedGrade
	}
}
