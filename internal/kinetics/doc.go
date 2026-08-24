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
//
// Typical use:
//
//	p := kinetics.Params{Rmax: 0.9, K: 0.45, Time: 2.0}
//	r, err := kinetics.Recovery(p)
//
// The cross-relations (doubling time squares the gap, doubling the rate equals
// doubling the time) live in cross.go and are part of the public, tested
// behaviour of the package.
package kinetics
