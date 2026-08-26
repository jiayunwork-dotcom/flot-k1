package iofmt

import (
	"encoding/json"
	"fmt"
	"os"

	"flot-k1/internal/kinetics"
	"flot-k1/internal/series"
)

func ExampleCase() CaseDoc {
	return CaseDoc{
		Name:      "cu-rougher-scavenger",
		FeedGrade: 0.85,
		Tanks: []TankDoc{
			{Name: "rougher", Rmax: 0.9, K: 0.45, Time: 2.0, FeedGrade: 0.85},
			{Name: "scavenger", Rmax: 0.7, K: 0.30, Time: 3.0, FeedGrade: 0.85},
		},
	}
}

func SingleTankCase(rmax, k, t float64) CaseDoc {
	return CaseDoc{
		Name:  "single-stage",
		Tanks: []TankDoc{{Name: "cell", Rmax: rmax, K: k, Time: t}},
	}
}

func (d CaseDoc) WriteFile(path string) error {
	b, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return fmt.Errorf("iofmt: cannot encode case: %w", err)
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		return fmt.Errorf("iofmt: cannot write %s: %w", path, err)
	}
	return nil
}

func RecoveryAt(path string) (float64, error) {
	doc, err := LoadFile(path)
	if err != nil {
		return 0, err
	}
	if issues := doc.Validate(); len(issues) > 0 {
		return 0, fmt.Errorf("%s", FormatIssues(issues))
	}
	if len(doc.Tanks) == 1 {
		p, perr := doc.ToParams()
		if perr != nil {
			return 0, perr
		}
		r, rerr := kinetics.Recovery(p)
		if rerr != nil {
			return 0, rerr
		}
		return r, nil
	}
	c, cerr := doc.ToChain()
	if cerr != nil {
		return 0, cerr
	}
	res, rerr := series.Combine(c)
	if rerr != nil {
		return 0, rerr
	}
	return res.TotalRecovery, nil
}
