package bank

import (
	"math"
	"testing"

	"flot-k1/internal/kinetics"
)

func sample() kinetics.Params {
	return kinetics.Params{Rmax: 0.9, K: 0.45, Time: 2}
}

func TestOneCellMatchesMixedTankFormula(t *testing.T) {
	p := sample()
	got, err := CellRecovery(p, 1)
	if err != nil {
		t.Fatal(err)
	}
	want, err := SingleMix(p)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(got-want) > 1e-12 {
		t.Fatalf("n=1 %g vs mix %g", got, want)
	}
	batch, err := BatchRecovery(p)
	if err != nil {
		t.Fatal(err)
	}
	if !(got < batch) {
		t.Fatalf("perfect mixer %g should sit below batch %g", got, batch)
	}
}

func TestMoreCellsRaiseRecoveryTowardBatch(t *testing.T) {
	p := sample()
	if err := MonotoneInN(p, []int{1, 2, 4, 8, 16}); err != nil {
		t.Fatal(err)
	}
	if err := NeverExceedsBatch(p, 8); err != nil {
		t.Fatal(err)
	}
	cstr, batch, gap, err := Approach(p, 80)
	if err != nil {
		t.Fatal(err)
	}
	if gap < 0 {
		t.Fatalf("n=80 exceeded batch: %g vs %g", cstr, batch)
	}
	if gap/batch > 0.02 {
		t.Fatalf("n=80 still %g away from batch %g", gap, batch)
	}
}

func TestRejectsNonPositiveN(t *testing.T) {
	if _, err := CellRecovery(sample(), 0); err == nil {
		t.Fatal("expected error")
	}
}

func TestUnequalCellsMatchEqualSplit(t *testing.T) {
	p := sample()
	eq, err := CellRecovery(p, 3)
	if err != nil {
		t.Fatal(err)
	}
	times, err := EqualSplitTimes(p.Time, 3)
	if err != nil {
		t.Fatal(err)
	}
	got, err := UnequalCells(p.Rmax, p.K, times)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(got-eq) > 1e-9 {
		t.Errorf("unequal-equal %v vs n-cell %v", got, eq)
	}
	n, err := CellsForGap(p, 0.05)
	if err != nil {
		t.Fatal(err)
	}
	if n < 1 {
		t.Fatal("cells for gap vanished")
	}
}
