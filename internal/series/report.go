package series

import "flot-k1/internal/kinetics"

type ChainReport struct {
	TotalRecovery float64
	Tailings      float64
	Residual      float64
	NearEnd       bool
	Stages        []StageResult
	Metal         MetalMass
}

const DefaultNearEnd = 1e-3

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

func CompareWithSingleStage(first, second Tank) (serial, naive float64, err error) {
	chain := Chain{Tanks: []Tank{first, second}}
	r, err := Combine(chain)
	if err != nil {
		return 0, 0, err
	}
	serial = r.TotalRecovery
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
	return serial, naive, nil
}
