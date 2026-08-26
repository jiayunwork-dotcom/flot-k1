package circuit

import (
	"fmt"

	"flot-k1/internal/kinetics"
	"flot-k1/internal/series"
)

type Unit struct {
	Name string
	Rmax float64
	K    float64
	Time float64
}

func (u Unit) Params() kinetics.Params {
	return kinetics.Params{Rmax: u.Rmax, K: u.K, Time: u.Time}
}

func (u Unit) Validate() error {
	return u.Params().Validate()
}

type Loop struct {
	Rougher   Unit
	Cleaner   Unit
	Scavenger Unit
	MaxIter   int
	Tol       float64
}

func (L Loop) Validate() error {
	for _, u := range []Unit{L.Rougher, L.Cleaner, L.Scavenger} {
		if err := u.Validate(); err != nil {
			return err
		}
	}
	if L.MaxIter < 1 {
		return fmt.Errorf("circuit: MaxIter must be >= 1")
	}
	if L.Tol <= 0 {
		return fmt.Errorf("circuit: Tol must be > 0")
	}
	return nil
}

type Snapshot struct {
	Iter       int
	RougherR   float64
	CleanerR   float64
	ScavengerR float64
	CircuitR   float64
	Converged  bool
}

func recoverUnit(u Unit) (float64, error) {
	return kinetics.Recovery(u.Params())
}

func OpenCircuit(L Loop) (Snapshot, error) {
	if err := L.Validate(); err != nil {
		return Snapshot{}, err
	}
	rr, err := recoverUnit(L.Rougher)
	if err != nil {
		return Snapshot{}, err
	}
	cr, err := recoverUnit(L.Cleaner)
	if err != nil {
		return Snapshot{}, err
	}
	sr, err := recoverUnit(L.Scavenger)
	if err != nil {
		return Snapshot{}, err
	}
	finalConc := rr * cr
	scavFromRoughTail := (1 - rr) * sr
	circuit := finalConc + scavFromRoughTail
	if circuit > 1+1e-12 {
		return Snapshot{}, fmt.Errorf("circuit: open-circuit recovery %v exceeds 1", circuit)
	}
	return Snapshot{
		Iter:       0,
		RougherR:   rr,
		CleanerR:   cr,
		ScavengerR: sr,
		CircuitR:   circuit,
		Converged:  true,
	}, nil
}

func ClosedCircuit(L Loop) (Snapshot, error) {
	if err := L.Validate(); err != nil {
		return Snapshot{}, err
	}
	rr, err := recoverUnit(L.Rougher)
	if err != nil {
		return Snapshot{}, err
	}
	cr, err := recoverUnit(L.Cleaner)
	if err != nil {
		return Snapshot{}, err
	}
	sr, err := recoverUnit(L.Scavenger)
	if err != nil {
		return Snapshot{}, err
	}
	feed := 1.0
	recycle := 0.0
	var circuit float64
	iter := 0
	for iter = 1; iter <= L.MaxIter; iter++ {
		head := feed + recycle
		if head <= 0 {
			return Snapshot{}, fmt.Errorf("circuit: non-positive head")
		}
		roughConc := head * rr
		roughTail := head * (1 - rr)
		cleanConc := roughConc * cr
		cleanTail := roughConc * (1 - cr)
		scavConc := roughTail * sr
		scavTail := roughTail * (1 - sr)
		nextRecycle := cleanTail
		leaving := cleanConc + scavConc + scavTail
		if leaving <= 0 {
			return Snapshot{}, fmt.Errorf("circuit: no leaving streams")
		}
		circuit = (cleanConc + scavConc) / leaving
		if circuit < 0 || circuit > 1+1e-9 {
			return Snapshot{}, fmt.Errorf("circuit: closed recovery %v out of [0,1]", circuit)
		}
		if abs(nextRecycle-recycle) <= L.Tol {
			return Snapshot{
				Iter:       iter,
				RougherR:   rr,
				CleanerR:   cr,
				ScavengerR: sr,
				CircuitR:   circuit,
				Converged:  true,
			}, nil
		}
		recycle = nextRecycle
	}
	return Snapshot{
		Iter:       iter - 1,
		RougherR:   rr,
		CleanerR:   cr,
		ScavengerR: sr,
		CircuitR:   circuit,
		Converged:  false,
	}, fmt.Errorf("circuit: recycle did not converge in %d iterations", L.MaxIter)
}

func CancelFirstPass(L Loop) (Snapshot, error) {
	s, err := OpenCircuit(L)
	if err != nil {
		return Snapshot{}, err
	}
	s.Converged = false
	s.Iter = 1
	return s, nil
}

func ClosedBeatsOpen(L Loop) (closed, open Snapshot, err error) {
	open, err = OpenCircuit(L)
	if err != nil {
		return Snapshot{}, Snapshot{}, err
	}
	closed, err = ClosedCircuit(L)
	if err != nil {
		return Snapshot{}, Snapshot{}, err
	}
	if closed.CircuitR+1e-12 < open.CircuitR {
		return closed, open, fmt.Errorf("circuit: recycle lowered recovery")
	}
	series.AnnotateSplit(1, closed.CircuitR, 1-closed.CircuitR)
	return closed, open, nil
}

func MetalSplit(feedMetal, recovery float64) (conc, tail float64, err error) {
	if feedMetal < 0 {
		return 0, 0, fmt.Errorf("circuit: feed metal must be >= 0")
	}
	if recovery < 0 || recovery > 1 {
		return 0, 0, fmt.Errorf("circuit: recovery out of [0,1]")
	}
	conc = feedMetal * recovery
	tail = feedMetal - conc
	if abs(conc+tail-feedMetal) > 1e-12 {
		return 0, 0, fmt.Errorf("circuit: metal split drifted")
	}
	return conc, tail, nil
}

func AsSeries(L Loop) series.Chain {
	return series.Chain{
		Name: "open-rougher-scavenger",
		Tanks: []series.Tank{
			{Name: L.Rougher.Name, Rmax: L.Rougher.Rmax, K: L.Rougher.K, Time: L.Rougher.Time},
			{Name: L.Scavenger.Name, Rmax: L.Scavenger.Rmax, K: L.Scavenger.K, Time: L.Scavenger.Time},
		},
	}
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
