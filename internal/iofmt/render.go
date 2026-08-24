package iofmt

import (
	"fmt"
	"strings"

	"flot-k1/internal/series"
)

// RenderOptions controls how a chain report is formatted.
type RenderOptions struct {
	// Verbose adds the per-stage breakdown.
	Verbose bool
	// Unit is a human-readable label for the time unit (e.g. "min").
	Unit string
}

// Render produces a plain-text report for a chain evaluation. It prints the
// total recovery, the residual still floatable, and whether the operation is
// close to its asymptote. When Verbose is set it also lists each stage.
func Render(rep series.ChainReport, opts RenderOptions) string {
	unit := opts.Unit
	if unit == "" {
		unit = "min"
	}
	var b strings.Builder
	b.WriteString("flotation recovery report\n")
	b.WriteString("-------------------------\n")
	b.WriteString(fmt.Sprintf("total recovery : %.4f\n", rep.TotalRecovery))
	b.WriteString(fmt.Sprintf("residual float : %.4f\n", rep.Residual))
	if rep.NearEnd {
		b.WriteString("near end        : yes (close to asymptote)\n")
	} else {
		b.WriteString("near end        : no\n")
	}
	if opts.Verbose {
		b.WriteString("\nstage breakdown\n")
		for i, s := range rep.Stages {
			b.WriteString(fmt.Sprintf("  [%d] %s  Rmax=%.3f k=%.3f t=%.2f%s\n",
				i+1, s.Name, s.StageRmax, s.StageK, s.StageTime, unit))
			b.WriteString(fmt.Sprintf("      stage rec=%.4f  cumulative=%.4f  tailings=%.4f\n",
				s.Recovery, s.RunningTotal, s.Tailings))
		}
	}
	if rep.Metal.FeedMass > 0 {
		b.WriteString(fmt.Sprintf("\nmetal balance (feed grade %.4f)\n", rep.Metal.FeedGrade))
		b.WriteString(fmt.Sprintf("  concentrate metal : %.4f\n", rep.Metal.ConcMetal))
		b.WriteString(fmt.Sprintf("  tailings metal    : %.4f\n", rep.Metal.TailMetal))
		b.WriteString(fmt.Sprintf("  concentrate grade : %.4f\n", rep.Metal.ConcentrateGrade()))
	}
	return b.String()
}

// RenderParams reports a single-tank evaluation in the same style.
func RenderParams(name string, r float64, residual float64, near bool, opts RenderOptions) string {
	unit := opts.Unit
	if unit == "" {
		unit = "min"
	}
	_ = unit
	var b strings.Builder
	b.WriteString("flotation recovery report (single stage)\n")
	b.WriteString("---------------------------------------\n")
	if name != "" {
		b.WriteString(fmt.Sprintf("stage           : %s\n", name))
	}
	b.WriteString(fmt.Sprintf("recovery        : %.4f\n", r))
	b.WriteString(fmt.Sprintf("residual float  : %.4f\n", residual))
	if near {
		b.WriteString("near end        : yes\n")
	} else {
		b.WriteString("near end        : no\n")
	}
	return b.String()
}
