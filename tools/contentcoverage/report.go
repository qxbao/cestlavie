package main

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"

	"cestlavie/server/content"
)

// AnyKey is the row of cards not restricted on a dimension (available everywhere). It is
// never flagged and never counted in the median.
const AnyKey = "_any"

// Report is the JSON the skill reads and the HTML template renders.
type Report struct {
	Generated      string      `json:"generated"`
	ContentVersion string      `json:"content_version"`
	Lang           string      `json:"lang"`
	Previous       string      `json:"previous,omitempty"` // the report compared against
	Totals         Totals      `json:"totals"`
	Catalog        []Row       `json:"catalog"` // how many items each catalog declares
	Matrix         Matrix      `json:"matrix"`
	Dimensions     []Dimension `json:"dimensions"`
	Thresholds     string      `json:"thresholds"`
	// Progress is the mean share of the targets reached over the dimensions that have one (0–100).
	Progress float64 `json:"progress,omitempty"`
}

type Totals struct {
	Cards     int  `json:"cards"`
	Reviewed  int  `json:"reviewed"`
	Draft     int  `json:"draft"`
	Sensitive int  `json:"sensitive"`
	Life      int  `json:"life"`
	Afterlife int  `json:"afterlife"`
	Delta     *int `json:"delta,omitempty"`
}

// Dimension is one axis of coverage; Rows follow the catalog order, the AnyKey row first.
type Dimension struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Scope  string  `json:"scope"` // life | afterlife | all
	Note   string  `json:"note,omitempty"`
	Median float64 `json:"median"`
	Empty  int     `json:"empty"`
	Thin   int     `json:"thin"`
	// Distinct counts each card once across the catalog rows: far below the sum of the rows means
	// the items share the same cards (71 Occupations drawing on a handful of rank cards).
	Distinct int `json:"distinct"`
	// Target is the sum of the rows' targets, Missing the cards still needed below them, Progress the
	// share reached (0–100); all zero when targets.yml has no entry for the dimension.
	Target   int     `json:"target,omitempty"`
	Missing  int     `json:"missing,omitempty"`
	Progress float64 `json:"progress,omitempty"`
	Rows     []Row   `json:"rows"`
}

type Row struct {
	Key       string  `json:"key"`
	Label     string  `json:"label"`
	Cards     int     `json:"cards"`
	Reviewed  int     `json:"reviewed"`
	Draft     int     `json:"draft"`
	Sensitive int     `json:"sensitive,omitempty"`
	Choices   int     `json:"choices"`
	Weight    float64 `json:"weight"`
	Flag      string  `json:"flag,omitempty"` // empty | thin | set_only | read_only | unused
	Detail    string  `json:"detail,omitempty"`
	Delta     *int    `json:"delta,omitempty"`
	Target    int     `json:"target,omitempty"` // final card count aimed at (targets.yml)
}

// Matrix is Territory × period: cards a Life born in that Territory can meet in that period
// (a Territory card without a year bound counts in every period). The AnyKey row holds the
// cards of no Territory, by period.
type Matrix struct {
	Rows  []Row   `json:"rows"` // Key/Label only
	Cols  []Row   `json:"cols"`
	Cells [][]int `json:"cells"`
	Delta [][]int `json:"delta,omitempty"`
	// Targets is the per-cell target of each period column; Missing and Progress cover the Territory rows.
	Targets  []int   `json:"targets,omitempty"`
	Missing  int     `json:"missing,omitempty"`
	Progress float64 `json:"progress,omitempty"`
}

// item is one catalog entry of a dimension.
type item struct{ key, label, detail string }

// thinShare: a row with at most this share of the dimension's median is thin.
const thinShare = 0.25

func build(c *corpus, lang string) *Report {
	L := labels(lang)
	b := c.b
	r := &Report{ContentVersion: b.Version, Lang: lang,
		Thresholds: fmt.Sprintf("thin <= %.0f%% of median; empty = 0", thinShare*100)}
	for _, cd := range c.cards {
		r.Totals.Cards++
		if cd.Status == "reviewed" {
			r.Totals.Reviewed++
		} else {
			r.Totals.Draft++
		}
		if cd.Sensitive {
			r.Totals.Sensitive++
		}
		if lifeKind(cd.Kind) {
			r.Totals.Life++
		} else {
			r.Totals.Afterlife++
		}
	}

	life := func(cd *card) bool { return lifeKind(cd.Kind) }
	after := func(cd *card) bool { return !lifeKind(cd.Kind) }
	all := func(*card) bool { return true }
	add := func(id, scope string, catalog []item, keys func(*card) []string, in func(*card) bool, withAny bool, note string) {
		d := Dimension{ID: id, Title: L.dim[id], Scope: scope, Note: note}
		idx := map[string]int{}
		seen := map[*card]bool{}
		if withAny {
			idx[AnyKey] = 0
			d.Rows = append(d.Rows, Row{Key: AnyKey, Label: L.any})
		}
		for _, it := range catalog {
			if _, dup := idx[it.key]; dup {
				continue
			}
			idx[it.key] = len(d.Rows)
			d.Rows = append(d.Rows, Row{Key: it.key, Label: it.label, Detail: it.detail})
		}
		for _, cd := range c.cards {
			if !in(cd) {
				continue
			}
			ks := keys(cd)
			if len(ks) == 0 && withAny {
				ks = []string{AnyKey}
			}
			for _, k := range ks {
				i, ok := idx[k]
				if !ok { // referenced but not in the catalog: show it, it may be a typo or a new id
					i = len(d.Rows)
					idx[k] = i
					d.Rows = append(d.Rows, Row{Key: k, Label: k, Detail: L.notInCatalog})
				}
				count(&d.Rows[i], cd)
				if k != AnyKey {
					seen[cd] = true
				}
			}
		}
		d.Distinct = len(seen)
		markGaps(&d)
		r.Dimensions = append(r.Dimensions, d)
	}

	// Kind
	var kindItems []item
	for _, k := range kinds {
		kindItems = append(kindItems, item{k, L.kind[k], ""})
	}
	add("kind", "all", kindItems, func(cd *card) []string { return []string{cd.Kind} }, all, false, "")

	// Territory
	var terr []item
	for _, t := range b.World.Territories {
		name := t.Name
		if lang == "vi" {
			name = t.NameAt(0)
		}
		terr = append(terr, item{t.ID, name, t.Country})
	}
	add("territory", "life", terr, func(cd *card) []string { return cd.Territories }, life, true, "")

	// Period
	var per []item
	for _, p := range c.periods {
		per = append(per, item{p.id, p.id, ""})
	}
	add("period", "life", per, func(cd *card) []string { return cd.Periods }, life, true, L.notePeriod)

	// Life stage
	var st []item
	for _, s := range stages {
		st = append(st, item{s.id, L.stage[s.id], fmt.Sprintf("%d–%d", s.lo, min(s.hi, 110))})
	}
	add("stage", "life", st, func(cd *card) []string { return cd.Stages }, life, true, "")

	// Pursuit
	var pur []item
	for _, p := range b.Pursuits {
		pur = append(pur, item{p.ID, p.Name, ""})
	}
	add("pursuit", "life", pur, func(cd *card) []string { return cd.Pursuits }, life, true, "")

	// Occupation and sector
	var occ, sec []item
	pursuitName := map[string]string{}
	for _, p := range b.Pursuits {
		pursuitName[p.ID] = p.Name
	}
	for _, o := range b.Occupations {
		occ = append(occ, item{o.ID, o.Name, fmt.Sprintf("%s · %s · %d %s", o.Sector, pursuitName[o.Pursuit], len(o.Ranks), L.ranks)})
		sec = append(sec, item{o.Sector, o.Sector, ""})
	}
	add("occupation", "life", occ, func(cd *card) []string { return cd.Occupations }, life, false, L.noteOccupation)
	add("sector", "life", sec, func(cd *card) []string { return cd.Sectors }, life, false, "")

	// Faith (with branches) and conversions
	var fa []item
	for _, f := range content.FaithIDs {
		fa = append(fa, item{f, L.faith[f], ""})
	}
	add("faith", "life", fa, func(cd *card) []string { return cd.Faiths }, life, true, L.noteFaith)
	add("conversion", "life", fa, func(cd *card) []string { return cd.Conversions }, life, false, "")

	// Scenario
	var sc []item
	for _, s := range b.Scenarios {
		sc = append(sc, item{s.ID, s.Name, fmt.Sprintf("%d–%d · %s", s.Years[0], s.Years[1], strings.Join(s.Territories, ", "))})
	}
	add("scenario", "life", sc, func(cd *card) []string {
		if cd.Scenario == "" {
			return nil
		}
		return []string{cd.Scenario}
	}, life, false, "")

	// Tone (Moments)
	var tn []item
	for _, t := range []string{"good", "plain", "hard"} {
		tn = append(tn, item{t, L.tone[t], ""})
	}
	add("tone", "all", tn, func(cd *card) []string {
		if cd.Tone == "" {
			return nil
		}
		return []string{cd.Tone}
	}, func(cd *card) bool { return cd.Kind == kindMoment || cd.Kind == kindAfterlifeMoment }, false, "")

	// Afterlife: Cosmology, Realm, Role
	var co []item
	cosmoName := map[string]string{}
	for _, x := range b.Afterlife.Cosmologies {
		co = append(co, item{x.ID, x.Name, ""})
		cosmoName[x.ID] = x.Name
	}
	add("cosmology", "afterlife", co, func(cd *card) []string { return cd.Cosmologies }, after, true, "")
	var re []item
	for _, x := range b.Afterlife.Realms {
		re = append(re, item{x.ID, x.Name, cosmoName[x.Cosmology]})
	}
	add("realm", "afterlife", re, func(cd *card) []string { return cd.Realms }, after, true, "")
	var ro []item
	for _, x := range b.Afterlife.Roles {
		steps := 0
		for _, q := range x.Quests {
			steps += len(q.Steps)
		}
		ro = append(ro, item{x.ID, x.Name, fmt.Sprintf("%s · %d %s · %d %s · %d %s · %d %s", cosmoName[x.Cosmology],
			len(x.Ranks), L.ranks, len(x.Quests), L.quests, steps, L.steps, len(x.Crossings), L.crossings)})
	}
	add("role", "afterlife", ro, func(cd *card) []string { return cd.Roles }, after, false, "")

	// Files (where cards live, incl. the everyday Moment groups)
	fileSet := map[string]bool{}
	for _, cd := range c.cards {
		if cd.File != "" {
			fileSet[cd.File] = true
		}
	}
	var fl []item
	for f := range fileSet {
		fl = append(fl, item{f, f, ""})
	}
	sort.Slice(fl, func(i, j int) bool { return fl[i].key < fl[j].key })
	add("file", "all", fl, func(cd *card) []string {
		if cd.File == "" {
			return nil
		}
		return []string{cd.File}
	}, all, false, "")

	// Scene tags
	var tg []item
	if v := b.Scene; v != nil {
		for _, grp := range []struct {
			name string
			tags []string
		}{{"setting", v.Tags.Setting}, {"era", v.Tags.Era}, {"time", v.Tags.Time}, {"season", v.Tags.Season},
			{"weather", v.Tags.Weather}, {"prop", v.Tags.Prop}, {"overlay", v.Tags.Overlay}} {
			for _, t := range grp.tags {
				tg = append(tg, item{t, t, grp.name})
			}
		}
	}
	add("scene", "all", tg, func(cd *card) []string { return cd.Scenes }, all, false, L.noteScene)

	// Life arcs: cards (and Moments) per arc file group.
	var arcItems []item
	for _, a := range arcs {
		arcItems = append(arcItems, item{a.id, L.arc[a.id], ""})
	}
	arcOfCard := func(cd *card) []string { return nonEmpty(cd.Arc) }
	arcItems = withKindSplit(c, arcItems, arcOfCard, L)
	add("arc", "life", arcItems, arcOfCard, life, true, L.noteArc)

	// Illness: one row per disease of life.yml.
	var ill []item
	for _, d := range b.Life.Illness.Diseases {
		ill = append(ill, item{d.ID, d.Label, ""})
	}
	illOf := func(cd *card) []string { return cd.Illness }
	ill = withKindSplit(c, ill, illOf, L)
	add("illness", "life", ill, illOf, life, false, L.noteIllness)

	// Major events per Territory × period (the matrix attribution).
	var maj []item
	for _, t := range terr {
		for _, p := range c.periods {
			maj = append(maj, item{t.key + "/" + p.id, t.label + " · " + p.id, ""})
		}
	}
	add("major", "life", maj, func(cd *card) []string {
		var out []string
		for _, t := range cd.Territories {
			if cd.AnyPeriod {
				for _, p := range c.periods {
					out = append(out, t+"/"+p.id)
				}
			}
			for _, p := range cd.Periods {
				out = append(out, t+"/"+p)
			}
		}
		return out
	}, func(cd *card) bool { return life(cd) && cd.Major }, false, L.noteMajor)

	// Heavy tags.
	var hv []item
	for _, t := range content.HeavyTags {
		hv = append(hv, item{t, L.heavy[t], ""})
	}
	add("heavy", "all", hv, func(cd *card) []string { return cd.Heavy }, all, false, L.noteHeavy)

	// Small choices per life stage.
	add("small", "life", st, func(cd *card) []string { return cd.Stages }, func(cd *card) bool { return life(cd) && cd.Small }, true, L.noteSmall)

	// Household and material guards (families as one row, the keys seen in the detail).
	var envItems []item
	for _, k := range append(slices.Clone(envFamilies), envFlags...) {
		envItems = append(envItems, item{k, L.env[k], envDetail(c, k)})
	}
	add("env", "life", envItems, func(cd *card) []string {
		var out []string
		for _, e := range cd.Env {
			fam, _, _ := strings.Cut(e, ".")
			out = appendUnique(out, fam)
		}
		return out
	}, life, false, L.noteEnv)

	// Life facts: who sets and who reads each declared fact.
	r.Dimensions = append(r.Dimensions, factsDim(c, L))

	// Catalog sizes
	steps, crossings := 0, 0
	for _, x := range b.Afterlife.Roles {
		for _, q := range x.Quests {
			steps += len(q.Steps)
		}
		crossings += len(x.Crossings)
	}
	r.Catalog = []Row{
		{Key: "territory", Label: L.dim["territory"], Cards: len(b.World.Territories)},
		{Key: "period", Label: L.dim["period"], Cards: len(c.periods)},
		{Key: "pursuit", Label: L.dim["pursuit"], Cards: len(b.Pursuits)},
		{Key: "occupation", Label: L.dim["occupation"], Cards: len(b.Occupations)},
		{Key: "credential", Label: L.credentials, Cards: len(b.Credentials)},
		{Key: "faith", Label: L.dim["faith"], Cards: len(content.FaithIDs)},
		{Key: "scenario", Label: L.dim["scenario"], Cards: len(b.Scenarios)},
		{Key: "cosmology", Label: L.dim["cosmology"], Cards: len(b.Afterlife.Cosmologies)},
		{Key: "realm", Label: L.dim["realm"], Cards: len(b.Afterlife.Realms)},
		{Key: "role", Label: L.dim["role"], Cards: len(b.Afterlife.Roles)},
		{Key: "imprint", Label: L.imprints, Cards: len(b.Afterlife.Imprints)},
		{Key: "judgment", Label: L.judgments, Cards: len(b.Afterlife.Judgments)},
		{Key: "fact", Label: L.dim["fact"], Cards: len(b.Facts.Facts)},
		{Key: "focus", Label: L.focuses, Cards: len(b.Focuses)},
	}

	r.Matrix = matrix(c, terr, L)
	return r
}

func count(row *Row, cd *card) {
	row.Cards++
	if cd.Status == "reviewed" {
		row.Reviewed++
	} else {
		row.Draft++
	}
	if cd.Sensitive {
		row.Sensitive++
	}
	row.Choices += cd.Choices
	row.Weight = math.Round((row.Weight+cd.Weight)*100) / 100
}

// markGaps marks empty and thin rows against the median of the dimension's catalog rows.
func markGaps(d *Dimension) {
	var counts []int
	for _, r := range d.Rows {
		if r.Key != AnyKey {
			counts = append(counts, r.Cards)
		}
	}
	if len(counts) == 0 {
		return
	}
	slices.Sort(counts)
	n := len(counts)
	if n%2 == 1 {
		d.Median = float64(counts[n/2])
	} else {
		d.Median = float64(counts[n/2-1]+counts[n/2]) / 2
	}
	for i := range d.Rows {
		r := &d.Rows[i]
		switch {
		case r.Key == AnyKey:
		case r.Cards == 0:
			r.Flag = "empty"
			d.Empty++
		case float64(r.Cards) <= thinShare*d.Median:
			r.Flag = "thin"
			d.Thin++
		}
	}
}

func factsDim(c *corpus, L lang) Dimension {
	d := Dimension{ID: "fact", Title: L.dim["fact"], Scope: "life", Note: L.noteFact}
	set, read := map[string]int{}, map[string]int{}
	seen := map[*card]bool{}
	for _, cd := range c.cards {
		for _, f := range cd.FactsSet {
			set[f]++
		}
		for _, f := range cd.FactsRead {
			read[f]++
		}
	}
	for _, f := range c.b.Facts.Facts {
		label := f.Label
		if label == "" {
			label = f.ID
		}
		row := Row{Key: f.ID, Label: label}
		for _, cd := range c.cards {
			if slices.Contains(cd.FactsSet, f.ID) || slices.Contains(cd.FactsRead, f.ID) {
				count(&row, cd)
				seen[cd] = true
			}
		}
		row.Detail = fmt.Sprintf("%s %d · %s %d", L.setBy, set[f.ID], L.readBy, read[f.ID])
		switch {
		case set[f.ID] == 0 && read[f.ID] == 0:
			row.Flag = "unused"
			d.Empty++
		case read[f.ID] == 0:
			row.Flag = "set_only"
			d.Thin++
		case set[f.ID] == 0:
			row.Flag = "read_only"
			d.Thin++
		}
		d.Rows = append(d.Rows, row)
	}
	d.Distinct = len(seen)
	return d
}

func matrix(c *corpus, terr []item, L lang) Matrix {
	m := Matrix{}
	m.Rows = append(m.Rows, Row{Key: AnyKey, Label: L.anyTerritory})
	for _, t := range terr {
		m.Rows = append(m.Rows, Row{Key: t.key, Label: t.label})
	}
	for _, p := range c.periods {
		m.Cols = append(m.Cols, Row{Key: p.id, Label: p.id})
	}
	m.Cells = make([][]int, len(m.Rows))
	for i := range m.Cells {
		m.Cells[i] = make([]int, len(m.Cols))
	}
	for _, cd := range c.cards {
		if !lifeKind(cd.Kind) {
			continue
		}
		ts := cd.Territories
		if len(ts) == 0 {
			ts = []string{AnyKey}
		}
		for i, row := range m.Rows {
			if !slices.Contains(ts, row.Key) {
				continue
			}
			for j, col := range m.Cols {
				if cd.AnyPeriod || slices.Contains(cd.Periods, col.Key) {
					m.Cells[i][j]++
				}
			}
		}
	}
	return m
}

// compare fills the deltas against an earlier report (rows matched by dimension and key).
func compare(cur, prev *Report, prevName string) {
	cur.Previous = prevName
	d := cur.Totals.Cards - prev.Totals.Cards
	cur.Totals.Delta = &d
	old := map[string]int{}
	for _, dim := range prev.Dimensions {
		for _, r := range dim.Rows {
			old[dim.ID+"/"+r.Key] = r.Cards
		}
	}
	for i := range cur.Dimensions {
		dim := &cur.Dimensions[i]
		for j := range dim.Rows {
			r := &dim.Rows[j]
			v := r.Cards - old[dim.ID+"/"+r.Key]
			r.Delta = &v
		}
	}
	oldCell := map[string]int{}
	for i, row := range prev.Matrix.Rows {
		for j, col := range prev.Matrix.Cols {
			if i < len(prev.Matrix.Cells) && j < len(prev.Matrix.Cells[i]) {
				oldCell[row.Key+"/"+col.Key] = prev.Matrix.Cells[i][j]
			}
		}
	}
	cur.Matrix.Delta = make([][]int, len(cur.Matrix.Rows))
	for i, row := range cur.Matrix.Rows {
		cur.Matrix.Delta[i] = make([]int, len(cur.Matrix.Cols))
		for j, col := range cur.Matrix.Cols {
			cur.Matrix.Delta[i][j] = cur.Matrix.Cells[i][j] - oldCell[row.Key+"/"+col.Key]
		}
	}
}

func nonEmpty(s string) []string {
	if s == "" {
		return nil
	}
	return []string{s}
}

// withKindSplit fills each item's detail with how many of its cards are events or decisions and how
// many are Moments, so an item with cards but no Moments (or the reverse) is visible.
func withKindSplit(c *corpus, items []item, keys func(*card) []string, L lang) []item {
	ev, mo := map[string]int{}, map[string]int{}
	for _, cd := range c.cards {
		for _, k := range keys(cd) {
			switch cd.Kind {
			case kindMoment:
				mo[k]++
			case kindEvent, kindDecision:
				ev[k]++
			}
		}
	}
	for i := range items {
		items[i].detail = fmt.Sprintf("%d %s · %d %s", ev[items[i].key], L.events, mo[items[i].key], L.moments)
	}
	return items
}

// envDetail lists the keys of an env family the cards read, with their card counts ("estranged 23 · friend 11").
func envDetail(c *corpus, family string) string {
	n := map[string]int{}
	for _, cd := range c.cards {
		if !lifeKind(cd.Kind) {
			continue
		}
		for _, e := range cd.Env {
			if f, k, ok := strings.Cut(e, "."); ok && f == family {
				n[k]++
			}
		}
	}
	var keys []string
	for k := range n {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return n[keys[i]] > n[keys[j]] || n[keys[i]] == n[keys[j]] && keys[i] < keys[j] })
	var parts []string
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s %d", k, n[k]))
	}
	return strings.Join(parts, " · ")
}
