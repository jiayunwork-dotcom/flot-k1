// Package iofmt handles loading, validating and rendering flotation case files.
//
// A case file is a small JSON document describing one or more flotation tanks
// and an optional feed grade. The package turns that document into a validated
// series.Chain (or a single-tank kinetics.Params) and renders a report that the
// command line can print. All parsing and validation errors are returned to the
// caller so the CLI can report them on stderr with a non-zero exit code.
package iofmt

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"flot-k1/internal/kinetics"
	"flot-k1/internal/series"
)

// TankDoc is the JSON shape of one tank inside a case document.
type TankDoc struct {
	Name      string  `json:"name"`
	Rmax      float64 `json:"rmax"`
	K         float64 `json:"k"`
	Time      float64 `json:"time"`
	FeedGrade float64 `json:"feed_grade"`
}

// CaseDoc is the top-level JSON shape of a case file.
type CaseDoc struct {
	Name        string    `json:"name"`
	Description  string    `json:"description"`
	FeedGrade   float64   `json:"feed_grade"`
	Tanks       []TankDoc `json:"tanks"`
}

// ErrNoTanks is returned when a case document lists no tanks.
var ErrNoTanks = errors.New("iofmt: case file contains no tanks")

// LoadFile reads and parses a case document from a path on disk.
func LoadFile(path string) (CaseDoc, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return CaseDoc{}, fmt.Errorf("iofmt: cannot read %s: %w", path, err)
	}
	return Parse(data)
}

// Parse decodes a case document from raw JSON bytes.
func Parse(data []byte) (CaseDoc, error) {
	var doc CaseDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		return CaseDoc{}, fmt.Errorf("iofmt: invalid JSON: %w", err)
	}
	if len(doc.Tanks) == 0 {
		return CaseDoc{}, ErrNoTanks
	}
	return doc, nil
}

// ToChain converts a case document into a validated series chain. The feed
// grade on each tank defaults to the document-level feed grade when the tank
// does not set its own. The chain is validated before being returned.
func (d CaseDoc) ToChain() (series.Chain, error) {
	if len(d.Tanks) == 0 {
		return series.Chain{}, ErrNoTanks
	}
	tanks := make([]series.Tank, 0, len(d.Tanks))
	for i, t := range d.Tanks {
		grade := t.FeedGrade
		if grade == 0 {
			grade = d.FeedGrade
		}
		tanks = append(tanks, series.Tank{
			Name:      tankName(t.Name, i),
			Rmax:      t.Rmax,
			K:         t.K,
			Time:      t.Time,
			FeedGrade: series.FlattenFeed(grade),
		})
	}
	c := series.Chain{Name: d.Name, Tanks: tanks}
	if err := c.Validate(); err != nil {
		return series.Chain{}, err
	}
	return c, nil
}

// ToParams converts a single-tank case document into kinetic parameters. If the
// document has more than one tank this returns the first one; callers that want
// the serial combination should use ToChain instead.
func (d CaseDoc) ToParams() (kinetics.Params, error) {
	if len(d.Tanks) == 0 {
		return kinetics.Params{}, ErrNoTanks
	}
	t := d.Tanks[0]
	return kinetics.Params{Rmax: t.Rmax, K: t.K, Time: t.Time}, nil
}

func tankName(n string, i int) string {
	if n != "" {
		return n
	}
	return "tank-" + itoa(i)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
