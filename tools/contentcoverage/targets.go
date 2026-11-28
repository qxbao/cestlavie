package main

import (
	"fmt"
	"math"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// Targets are the final card counts the game aims at (the skill's assets/targets.yml).
type Targets struct {
	Dimensions map[string]struct {
		Each  int            `yaml:"each"`
		Items map[string]int `yaml:"items"`
	} `yaml:"dimensions"`
	Matrix map[string]int `yaml:"matrix"` // period id -> target per Territory cell
}

func loadTargets(path string) (*Targets, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var t Targets
	if err := yaml.Unmarshal(raw, &t); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &t, nil
}

// applyTargets sets each row's target, each dimension's missing count and progress, the matrix
// targets, and the report's overall progress (the mean over the dimensions that have targets).
func applyTargets(r *Report, t *Targets) {
	var sum float64
	n := 0
	for i := range r.Dimensions {
		d := &r.Dimensions[i]
		spec, ok := t.Dimensions[d.ID]
		if !ok {
			continue
		}
		var target, reached int
		for j := range d.Rows {
			row := &d.Rows[j]
			if row.Key == AnyKey || strings.Contains(row.Key, ":") { // branch:<id> rows refine a Faith, they have no target of their own
				continue
			}
			v := spec.Each
			if x, ok := spec.Items[row.Key]; ok {
				v = x
			}
			if v <= 0 {
				continue
			}
			row.Target = v
			target += v
			reached += min(row.Cards, v)
			d.Missing += max(0, v-row.Cards)
		}
		if target == 0 {
			continue
		}
		d.Target = target
		d.Progress = pct(reached, target)
		sum += d.Progress
		n++
	}
	m := &r.Matrix
	if len(t.Matrix) > 0 {
		m.Targets = make([]int, len(m.Cols))
		var target, reached int
		for j, c := range m.Cols {
			m.Targets[j] = t.Matrix[c.Key]
			for i, row := range m.Rows {
				if row.Key == AnyKey || m.Targets[j] == 0 {
					continue
				}
				target += m.Targets[j]
				reached += min(m.Cells[i][j], m.Targets[j])
				m.Missing += max(0, m.Targets[j]-m.Cells[i][j])
			}
		}
		if target > 0 {
			m.Progress = pct(reached, target)
			sum += m.Progress
			n++
		}
	}
	if n > 0 {
		r.Progress = math.Round(sum/float64(n)*10) / 10
	}
}

func pct(a, b int) float64 { return math.Round(float64(a)/float64(b)*1000) / 10 }
