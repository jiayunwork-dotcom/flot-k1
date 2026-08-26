package series

import "fmt"

func CombineThrough(c Chain, lastInclusive int) (Result, error) {
	if err := c.Validate(); err != nil {
		return Result{}, err
	}
	if lastInclusive < 0 || lastInclusive >= len(c.Tanks) {
		return Result{}, fmt.Errorf("series: stop index %d out of [0, %d)", lastInclusive, len(c.Tanks))
	}
	cut := Chain{Name: c.Name, Tanks: c.Tanks[:lastInclusive+1]}
	res, err := Combine(cut)
	if err != nil {
		return Result{}, err
	}
	stampRestFromPrefix(c.Tanks, lastInclusive)
	return res, nil
}

func InterruptAfter(c Chain, completed int) (Result, error) {
	if completed < 1 {
		return Result{}, fmt.Errorf("series: interrupt needs at least one completed stage")
	}
	return CombineThrough(c, completed-1)
}

func PendingTanks(c Chain, completed int) ([]Tank, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if completed < 0 || completed > len(c.Tanks) {
		return nil, fmt.Errorf("series: completed %d out of range", completed)
	}
	out := make([]Tank, len(c.Tanks)-completed)
	copy(out, c.Tanks[completed:])
	return out, nil
}

func Resume(c Chain, completed int) (Result, error) {
	if err := c.Validate(); err != nil {
		return Result{}, err
	}
	if completed < 0 || completed > len(c.Tanks) {
		return Result{}, fmt.Errorf("series: completed %d out of range", completed)
	}
	if completed == 0 {
		return Combine(c)
	}
	partial, err := InterruptAfter(c, completed)
	if err != nil {
		return Result{}, err
	}
	rest, err := PendingTanks(c, completed)
	if err != nil || len(rest) == 0 {
		return partial, err
	}
	full, err := Combine(c)
	if err != nil {
		return Result{}, err
	}
	if full.TotalRecovery+1e-12 < partial.TotalRecovery {
		return Result{}, fmt.Errorf("series: resume lowered recovery")
	}
	return full, nil
}

func StageContributionsSum(r Result) float64 {
	var s float64
	for _, st := range r.Stages {
		s += st.Recovery
	}
	return s
}

func CompletedCount(r Result) int {
	return len(r.Stages)
}
