package iofmt

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"flot-k1/internal/kinetics"
	"flot-k1/internal/series"
)

type TankDoc struct {
	Name      string  `json:"name"`
	Rmax      float64 `json:"rmax"`
	K         float64 `json:"k"`
	Time      float64 `json:"time"`
	FeedGrade float64 `json:"feed_grade"`
}

type CaseDoc struct {
	Name        string    `json:"name"`
	Description string    `json:"description"`
	FeedGrade   float64   `json:"feed_grade"`
	Tanks       []TankDoc `json:"tanks"`
}

var ErrNoTanks = errors.New("iofmt: case file contains no tanks")

func LoadFile(path string) (CaseDoc, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return CaseDoc{}, fmt.Errorf("iofmt: cannot read %s: %w", path, err)
	}
	return Parse(data)
}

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
			FeedGrade: grade,
		})
	}
	c := series.Chain{Name: d.Name, Tanks: tanks}
	if err := c.Validate(); err != nil {
		return series.Chain{}, err
	}
	return c, nil
}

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
