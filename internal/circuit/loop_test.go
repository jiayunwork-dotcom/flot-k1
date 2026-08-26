package circuit

import (
	"math"
	"testing"

	"flot-k1/internal/series"
)

func sampleLoop() Loop {
	return Loop{
		Rougher:   Unit{Name: "R", Rmax: 0.9, K: 0.5, Time: 2},
		Cleaner:   Unit{Name: "C", Rmax: 0.8, K: 0.4, Time: 1.5},
		Scavenger: Unit{Name: "S", Rmax: 0.6, K: 0.25, Time: 3},
		MaxIter:   40,
		Tol:       1e-8,
	}
}

func TestClosedBeatsOpenAndConservesMetal(t *testing.T) {
	L := sampleLoop()
	cl, op, err := ClosedBeatsOpen(L)
	if err != nil {
		t.Fatalf("ClosedBeatsOpen: %v", err)
	}
	if !cl.Converged {
		t.Fatal("closed circuit did not converge")
	}
	if cl.CircuitR+1e-12 < op.CircuitR {
		t.Errorf("recycle lowered recovery: closed %v open %v", cl.CircuitR, op.CircuitR)
	}
	conc, tail, err := MetalSplit(1, cl.CircuitR)
	if err != nil {
		t.Fatalf("split: %v", err)
	}
	if math.Abs(conc+tail-1) > 1e-12 {
		t.Errorf("metal split %v + %v != 1", conc, tail)
	}
}

func TestCancelFirstPassSkipsRecycle(t *testing.T) {
	L := sampleLoop()
	open, err := OpenCircuit(L)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	cancel, err := CancelFirstPass(L)
	if err != nil {
		t.Fatalf("cancel: %v", err)
	}
	if math.Abs(cancel.CircuitR-open.CircuitR) > 1e-12 {
		t.Errorf("first-pass cancel %v != open %v", cancel.CircuitR, open.CircuitR)
	}
	if cancel.Converged {
		t.Error("cancelled first pass must not be marked converged")
	}
	closed, err := ClosedCircuit(L)
	if err != nil {
		t.Fatalf("closed: %v", err)
	}
	if math.Abs(cancel.CircuitR-closed.CircuitR) < 1e-6 {
		t.Error("cancelled first pass collapsed onto closed recycle")
	}
	ch := AsSeries(L)
	ser, err := series.Combine(ch)
	if err != nil {
		t.Fatalf("series: %v", err)
	}
	if ser.TotalRecovery <= 0 {
		t.Error("open rougher-scavenger series vanished")
	}
}
