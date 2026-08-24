package iofmt

import (
	"encoding/json"
	"fmt"

	"flot-k1/internal/series"
)

// JSONReport is the machine-readable shape of a chain evaluation. It is emitted
// when callers want to pipe the result into another tool instead of reading the
// plain-text render.
type JSONReport struct {
	Name          string        `json:"name"`
	TotalRecovery float64       `json:"total_recovery"`
	Tailings      float64       `json:"tailings"`
	NearEnd       bool          `json:"near_end"`
	Stages        []JSONStage   `json:"stages"`
	Metal         JSONMetal     `json:"metal,omitempty"`
}

// JSONStage mirrors one stage of the chain.
type JSONStage struct {
	Name         string  `json:"name"`
	Rmax         float64 `json:"rmax"`
	K            float64 `json:"k"`
	Time         float64 `json:"time"`
	Recovery     float64 `json:"recovery"`
	RunningTotal float64 `json:"running_total"`
	Tailings     float64 `json:"tailings"`
}

// JSONMetal mirrors the metal mass balance.
type JSONMetal struct {
	FeedMass      float64 `json:"feed_mass"`
	FeedGrade     float64 `json:"feed_grade"`
	Concentrate   float64 `json:"concentrate_metal"`
	TailingsMetal float64 `json:"tailings_metal"`
	ConcGrade     float64 `json:"concentrate_grade"`
}

// ToJSONReport converts a chain report into its serializable form.
func ToJSONReport(name string, rep series.ChainReport) JSONReport {
	out := JSONReport{
		Name:          name,
		TotalRecovery: rep.TotalRecovery,
		Tailings:      rep.Tailings,
		NearEnd:       rep.NearEnd,
		Stages:        make([]JSONStage, 0, len(rep.Stages)),
	}
	for _, s := range rep.Stages {
		out.Stages = append(out.Stages, JSONStage{
			Name:         s.Name,
			Rmax:         s.StageRmax,
			K:            s.StageK,
			Time:         s.StageTime,
			Recovery:     s.Recovery,
			RunningTotal: s.RunningTotal,
			Tailings:     s.Tailings,
		})
	}
	if rep.Metal.FeedMass > 0 {
		out.Metal = JSONMetal{
			FeedMass:      rep.Metal.FeedMass,
			FeedGrade:     rep.Metal.FeedGrade,
			Concentrate:   rep.Metal.ConcMetal,
			TailingsMetal: rep.Metal.TailMetal,
			ConcGrade:     rep.Metal.ConcentrateGrade(),
		}
	}
	return out
}

// MarshalJSONReport renders a chain report as indented JSON bytes.
func MarshalJSONReport(name string, rep series.ChainReport) ([]byte, error) {
	return json.MarshalIndent(ToJSONReport(name, rep), "", "  ")
}

// PrintJSONReport writes the JSON form of the report to stdout via fmt.
func PrintJSONReport(name string, rep series.ChainReport) error {
	b, err := MarshalJSONReport(name, rep)
	if err != nil {
		return err
	}
	fmt.Println(string(b))
	return nil
}

// SingleJSONReport is the machine-readable shape of a single-tank evaluation.
type SingleJSONReport struct {
	Name      string  `json:"name"`
	Recovery  float64 `json:"recovery"`
	Residual  float64 `json:"residual"`
	NearEnd   bool    `json:"near_end"`
}

// PrintSingleJSON writes a single-tank evaluation as indented JSON.
func PrintSingleJSON(name string, recovery, residual float64, near bool) error {
	rep := SingleJSONReport{Name: name, Recovery: recovery, Residual: residual, NearEnd: near}
	b, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(b))
	return nil
}
