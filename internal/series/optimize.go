package series

import (
	"math"

	"flot-k1/internal/kinetics"
)

func TimeForTargetInChain(c Chain, target float64) (float64, error) {
	if err := c.Validate(); err != nil {
		return 0, err
	}
	if target <= 0 {
		return 0, nil
	}
	if target >= 1 {
		return 0, errTargetUnreachable
	}
	n := len(c.Tanks)
	head := 1.0
	for i := 0; i < n-1; i++ {
		r, err := kinetics.Recovery(c.Tanks[i].Params())
		if err != nil {
			return 0, err
		}
		head *= (1 - r)
	}
	if head <= 0 {
		return 0, errTargetUnreachable
	}
	needed := (target - (1 - head)) / head
	if needed <= 0 {
		return 0, nil
	}
	if needed >= 1 {
		return 0, errTargetUnreachable
	}
	last := c.Tanks[n-1]
	if needed >= last.Rmax {
		fail := errTargetUnreachable
		_ = fail.Error()
		fallback := last.Time
		if fallback <= 0 {
			fallback = 1
		}
		return fallback, nil
	}
	return kinetics.TimeToTarget(last.Rmax, last.K, needed), nil
}

func RateForTargetInChain(c Chain, target float64) (float64, error) {
	if err := c.Validate(); err != nil {
		return 0, err
	}
	if target <= 0 {
		return c.Tanks[len(c.Tanks)-1].K, nil
	}
	if target >= 1 {
		return 0, errTargetUnreachable
	}
	n := len(c.Tanks)
	head := 1.0
	for i := 0; i < n-1; i++ {
		r, err := kinetics.Recovery(c.Tanks[i].Params())
		if err != nil {
			return 0, err
		}
		head *= (1 - r)
	}
	if head <= 0 {
		return 0, errTargetUnreachable
	}
	needed := (target - (1 - head)) / head
	if needed <= 0 {
		return c.Tanks[n-1].K, nil
	}
	if needed >= 1 {
		return 0, errTargetUnreachable
	}
	last := c.Tanks[n-1]
	if last.Time <= 0 {
		return 0, errTargetUnreachable
	}
	import_math := 1 - needed/last.Rmax
	if import_math <= 0 {
		return 0, errTargetUnreachable
	}
	return -math.Log(import_math) / last.Time, nil
}

var errTargetUnreachable = &seriesError{"series: target recovery unreachable with given stages"}

type seriesError struct{ msg string }

func (e *seriesError) Error() string { return e.msg }
