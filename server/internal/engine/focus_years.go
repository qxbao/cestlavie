package engine

import (
	"maps"
	"slices"
)

// adultFocusAge is the age from which a year counts in the looking-back summary of where the adult years went.
const adultFocusAge = 18

// FocusShare is the number of adult years a Focus shaped.
type FocusShare struct {
	ID    string
	Name  string
	Years int
}

// FocusYears lists the Focuses that shaped the adult years played so far, the longest first.
func (l *Life) FocusYears() []FocusShare {
	var out []FocusShare
	for _, id := range slices.Sorted(maps.Keys(l.focusYears)) {
		name := id
		for _, f := range l.c.Focuses {
			if f.ID == id {
				name = f.Name
				break
			}
		}
		out = append(out, FocusShare{ID: id, Name: name, Years: l.focusYears[id]})
	}
	slices.SortStableFunc(out, func(a, b FocusShare) int { return b.Years - a.Years })
	return out
}
