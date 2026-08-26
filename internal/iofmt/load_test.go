package iofmt

import (
	"math"
	"testing"

	"flot-k1/internal/kinetics"
)

func TestLoadSingleTankCase(t *testing.T) {
	doc, err := Parse([]byte(`{"name":"x","tanks":[{"rmax":0.9,"k":0.45,"time":2.0}]}`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	p, err := doc.ToParams()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Rmax != 0.9 || p.K != 0.45 || p.Time != 2.0 {
		t.Errorf("parsed params wrong: %+v", p)
	}
	r, _ := kinetics.Recovery(p)
	if math.Abs(r-0.9*(1-math.Exp(-0.9))) > 1e-9 {
		t.Errorf("recovery=%v", r)
	}
}

func TestLoadTwoTankCaseBuildsChain(t *testing.T) {
	doc, err := Parse([]byte(`{"name":"x","feed_grade":0.85,"tanks":[{"rmax":0.9,"k":0.45,"time":2.0},{"rmax":0.7,"k":0.3,"time":3.0}]}`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	c, err := doc.ToChain()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(c.Tanks) != 2 {
		t.Fatalf("want 2 tanks, got %d", len(c.Tanks))
	}
	if math.Abs(c.Tanks[0].FeedGrade-0.85) > 1e-9 {
		t.Errorf("feed grade not propagated: %v", c.Tanks[0].FeedGrade)
	}
}

func TestValidateFlagsBadRmax(t *testing.T) {
	doc, _ := Parse([]byte(`{"tanks":[{"rmax":1.5,"k":0.45,"time":2.0}]}`))
	issues := doc.Validate()
	if len(issues) == 0 {
		t.Errorf("expected validation issue for rmax>1")
	}
}

func TestNoTanksRejected(t *testing.T) {
	_, err := Parse([]byte(`{"tanks":[]}`))
	if err != ErrNoTanks {
		t.Errorf("expected ErrNoTanks, got %v", err)
	}
}

func TestInvalidJSONRejected(t *testing.T) {
	_, err := Parse([]byte(`{not json`))
	if err == nil {
		t.Errorf("expected JSON parse error")
	}
}
