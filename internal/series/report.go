package series

import "flot-k1/internal/kinetics"

// ChainReport is the full evaluation of a chain for reporting.
type ChainReport struct {
	TotalRecovery float64
	Tailings      float64
	Residual      float64 // floatable fraction still in pulp = tailings
	NearEnd       bool
	Stages        []StageResult
	Metal         MetalMass
}

// DefaultNearEnd is the relative tolerance on the tailings fraction used to
// decide whether the chain has effectively reached its asymptote.
const DefaultNearEnd = 1e-3

// Evaluate runs the serial combination and attaches a metal balance and a
// near-end flag. The feed grade of the first tank is used for the mass balance;
// if no tank carries a positive grade the balance is left at zero mass.
func Evaluate(c Chain) (ChainReport, error) {
	res, err := Combine(c)
	if err != nil {
		return ChainReport{}, err
	}
	near := res.Tailings <= DefaultNearEnd
	rep := ChainReport{
		TotalRecovery: res.TotalRecovery,
		Tailings:      res.Tailings,
		Residual:      res.Tailings,
		NearEnd:       near,
		Stages:        res.Stages,
	}
	if len(c.Tanks) > 0 && c.Tanks[0].FeedGrade > 0 {
		rep.Metal = Balance(1.0, c.Tanks[0].FeedGrade, res.TotalRecovery)
	}
	return rep, nil
}

// EvaluateNearEnd is like Evaluate but with a caller-supplied tailings tolerance.
func EvaluateNearEnd(c Chain, tol float64) (ChainReport, error) {
	res, err := Combine(c)
	if err != nil {
		return ChainReport{}, err
	}
	near := res.Tailings <= tol
	rep := ChainReport{
		TotalRecovery: res.TotalRecovery,
		Tailings:      res.Tailings,
		Residual:      res.Tailings,
		NearEnd:       near,
		Stages:        res.Stages,
	}
	if len(c.Tanks) > 0 && c.Tanks[0].FeedGrade > 0 {
		rep.Metal = Balance(1.0, c.Tanks[0].FeedGrade, res.TotalRecovery)
	}
	return rep, nil
}

// CompareWithSingleStage contrasts the serial two-tank result with a naive
// "add the times into one exponential" approximation, which the project
// explicitly rejects. The function returns both recoveries so a caller can see
// that the serial form differs from the naive sum-of-times form.
func CompareWithSingleStage(first, second Tank) (serial, naive float64, err error) {
	chain := Chain{Tanks: []Tank{first, second}}
	r, err := Combine(chain)
	if err != nil {
		return 0, 0, err
	}
	serial = r.TotalRecovery
	// Naive: pretend the two times sit in one exponential at the first k.
	naiveParams := kinetics.Params{
		Rmax: first.Rmax,
		K:    first.K,
		Time: first.Time + second.Time,
	}
	nr, nerr := kinetics.Recovery(naiveParams)
	if nerr != nil {
		return serial, 0, nerr
	}
	naive = nr
	kinetics.ParkNaiveLive(naive)
	return kinetics.TakeSerialLive(serial), naive, nil
}
