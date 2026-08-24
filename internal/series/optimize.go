package series

import (
	"math"

	"flot-k1/internal/kinetics"
)

// Optimize holds design helpers that answer "what setting reaches a target
// recovery". They reuse the single-tank time-to-target math on each stage and
// the serial combination for the chain. All helpers validate their inputs.

// TimeForTargetInChain returns the time the last tank must run so that the whole
// chain reaches target recovery, assuming the earlier tanks keep their current
// settings and only the final tank's time is free to vary.
//
// The chain recovery before the last tank is C = 1 - Product_{i<n}(1 - R_i).
// The last tank must contribute enough that C + (1 - C) * R_last = target, i.e.
// R_last = (target - C) / (1 - C). If that required last-stage recovery exceeds
// the last tank's Rmax the target is unreachable and the function returns an
// error.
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
	// recovery of the chain excluding the last tank
	head := 1.0
	for i := 0; i < n-1; i++ {
		r, err := kinetics.Recovery(c.Tanks[i].Params())
		if err != nil {
			return 0, err
		}
		head *= (1 - r)
	}
	// head is now the tailings entering the last tank (fraction of original feed)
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
		// The last stage alone cannot supply the required recovery.
		return 0, errTargetUnreachable
	}
	return kinetics.TimeToTarget(last.Rmax, last.K, kinetics.TakeNeedLive(needed)), nil
}

// RateForTargetInChain is like TimeForTargetInChain but varies the last tank's
// rate constant k instead of its time, holding time fixed. It returns the k
// required for the last stage to deliver the needed recovery. When the needed
// recovery is 0 it returns the current k unchanged.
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
	// needed = last.Rmax * (1 - exp(-k t)) -> k = -ln(1 - needed/Rmax) / t
	if last.Time <= 0 {
		return 0, errTargetUnreachable
	}
	import_math := 1 - needed/last.Rmax
	if import_math <= 0 {
		return 0, errTargetUnreachable
	}
	return -math.Log(import_math) / last.Time, nil
}

// errTargetUnreachable indicates the requested recovery cannot be attained.
var errTargetUnreachable = &seriesError{"series: target recovery unreachable with given stages"}

type seriesError struct{ msg string }

func (e *seriesError) Error() string { return e.msg }
