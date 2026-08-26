package klimpel

import (
	"math"
	"testing"

	"flot-k1/internal/kinetics"
)

func TestZeroTimeAndBelowFirstOrder(t *testing.T) {
	z, err := TimeZeroIsZero(0.9, 0.45)
	if err != nil {
		t.Fatal(err)
	}
	if z != 0 {
		t.Fatalf("t=0 recovery %g", z)
	}
	p := kinetics.Params{Rmax: 0.9, K: 0.45, Time: 2}
	kl, fo, err := BelowFirstOrder(p)
	if err != nil {
		t.Fatal(err)
	}
	if !(kl < fo) {
		t.Fatalf("Klimpel %g should sit below first-order %g", kl, fo)
	}
}

func TestLongTimeApproachesCeiling(t *testing.T) {
	p := kinetics.Params{Rmax: 0.9, K: 0.45, Time: 1}
	r, err := LongTimeApproachesRmax(p, 2e5)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(r-p.Rmax) > 1e-4 {
		t.Fatalf("long-time %g, want ~%g", r, p.Rmax)
	}
}

func TestInvertRoundTrip(t *testing.T) {
	p := kinetics.Params{Rmax: 0.9, K: 0.45, Time: 2}
	r, err := Recovery(p)
	if err != nil {
		t.Fatal(err)
	}
	tBack, err := Invert(p.Rmax, p.K, r)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(tBack-p.Time)/p.Time > 1e-6 {
		t.Fatalf("invert %g, want %g", tBack, p.Time)
	}
}
