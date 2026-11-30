package content

import (
	"fmt"
	"slices"
)

// WorldBirths are the births of the whole world per year (content/world_births.yml): anchor years in millions,
// interpolated between them and held outside. Only the birth page's odds line reads them; the engine never does.
type WorldBirths struct {
	years  []int
	values []float64
}

// At returns the world's births in a year (not millions), 0 without a table.
func (w *WorldBirths) At(year int) float64 {
	if w == nil || len(w.years) == 0 {
		return 0
	}
	i, found := slices.BinarySearch(w.years, year)
	switch {
	case found:
		return w.values[i] * 1e6
	case i == 0:
		return w.values[0] * 1e6
	case i == len(w.years):
		return w.values[len(w.values)-1] * 1e6
	}
	a, b := w.years[i-1], w.years[i]
	t := float64(year-a) / float64(b-a)
	return (w.values[i-1] + t*(w.values[i]-w.values[i-1])) * 1e6
}

func (b *Bundle) loadWorldBirths(raw []byte, bad func(error)) {
	if raw == nil {
		return
	}
	var f struct {
		Anchors map[int]float64 `yaml:"anchors"`
	}
	if err := decode(raw, &f); err != nil {
		bad(err)
		return
	}
	wb := &WorldBirths{}
	for y := range f.Anchors {
		wb.years = append(wb.years, y)
	}
	slices.Sort(wb.years)
	for _, y := range wb.years {
		if v := f.Anchors[y]; v <= 0 {
			bad(fmt.Errorf("anchor %d must be above 0", y))
		}
		wb.values = append(wb.values, f.Anchors[y])
	}
	b.WorldBirths = wb
}
