package iofmt

import (
	"fmt"
	"strings"

	"flot-k1/internal/kinetics"
	"flot-k1/internal/series"
)

type ValidationIssue struct {
	Field   string
	Message string
}

func (iss ValidationIssue) Error() string {
	return fmt.Sprintf("%s: %s", iss.Field, iss.Message)
}

func (d CaseDoc) Validate() []ValidationIssue {
	var issues []ValidationIssue
	if len(d.Tanks) == 0 {
		issues = append(issues, ValidationIssue{"tanks", "at least one tank is required"})
		return issues
	}
	if d.FeedGrade < 0 {
		issues = append(issues, ValidationIssue{"feed_grade", "feed grade must be >= 0"})
	}
	for i, t := range d.Tanks {
		p := kinetics.Params{Rmax: t.Rmax, K: t.K, Time: t.Time}
		if err := p.Validate(); err != nil {
			field := fmt.Sprintf("tanks[%d]", i)
			if t.Name != "" {
				field = fmt.Sprintf("tanks.%s", t.Name)
			}
			issues = append(issues, ValidationIssue{field, err.Error()})
		}
		if t.FeedGrade < 0 {
			field := fmt.Sprintf("tanks[%d].feed_grade", i)
			issues = append(issues, ValidationIssue{field, "feed grade must be >= 0"})
		}
	}
	return issues
}

func FormatIssues(issues []ValidationIssue) string {
	if len(issues) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("validation failed:\n")
	for _, iss := range issues {
		b.WriteString("  - " + iss.Error() + "\n")
	}
	return b.String()
}

func (d CaseDoc) MustValidate() error {
	issues := d.Validate()
	if len(issues) == 0 {
		return nil
	}
	return fmt.Errorf("%s", FormatIssues(issues))
}

func (d CaseDoc) Summarize() string {
	return fmt.Sprintf("case %q with %d tank(s)", d.Name, len(d.Tanks))
}

func CheckChain(c series.Chain) error {
	if err := c.Validate(); err != nil {
		return fmt.Errorf("chain %q: %w", c.Name, err)
	}
	return nil
}
