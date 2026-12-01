package main

import (
	"io/fs"
	"os"
	"path"
	"slices"
	"sort"
	"strconv"
	"strings"

	"cestlavie/server/content"

	"gopkg.in/yaml.v3"
)

// Card kinds. Life kinds count in the Life dimensions, Afterlife kinds in the Afterlife ones.
const (
	kindEvent           = "event"
	kindDecision        = "decision"
	kindMoment          = "moment"
	kindAfterlifeEvent  = "afterlife_event"
	kindAfterlifeMoment = "afterlife_moment"
	kindQuestStep       = "quest_step"
	kindCrossing        = "crossing"
)

var kinds = []string{kindEvent, kindDecision, kindMoment, kindAfterlifeEvent, kindAfterlifeMoment, kindQuestStep, kindCrossing}

func lifeKind(k string) bool { return k == kindEvent || k == kindDecision || k == kindMoment }

// stage is a life stage, the age bands the Moment files use.
type stage struct {
	id     string
	lo, hi int
}

var stages = []stage{{"childhood", 0, 12}, {"youth", 13, 24}, {"adult", 25, 59}, {"elder", 60, 200}}

// period is one brief bucket (content/briefs/<territory>/<from>-<to>.yml).
type period struct {
	id     string
	lo, hi int
}

// card is one drawable unit of content with every dimension it is narrowed to.
// An empty list means "not restricted" on that dimension.
type card struct {
	ID, Kind, File string
	Status         string
	Sensitive      bool
	Choices        int
	Weight         float64
	Tone           string
	Territories    []string
	Periods        []string
	AnyPeriod      bool
	Stages         []string
	AnyStage       bool
	Faiths         []string
	Conversions    []string
	Occupations    []string
	Sectors        []string
	Pursuits       []string
	Realms         []string
	Cosmologies    []string
	Roles          []string
	Scenario       string
	FactsRead      []string
	FactsSet       []string
	Scenes         []string
	Arc            string   // life arc id, from the file the card lives in (arcs)
	Heavy          []string // heavy tags (content/safety.yml)
	Small          bool     // everyday choice of low stakes
	Major          bool     // salience: major
	Illness        []string // diseases whose `facts.illness == "<id>"` the card reads
	Env            []string // household and material guards the `when` reads
}

// arcDef maps card files (base name globs, events/ and moments/) to a life arc.
type arcDef struct {
	id    string
	globs []string
}

// arcs is the mapping the Arc dimension uses; a card in no listed file belongs to no arc.
var arcs = []arcDef{
	{"love_family", []string{"love_family*", "more_family"}},
	{"schooling", []string{"schooling_*", "school_return"}},
	{"emigration", []string{"emigration*", "migrants", "migration"}},
	{"business", []string{"business*"}},
	{"work", []string{"work_arc_b", "career_*"}},
	{"illness", []string{"illness"}},
	{"late_life", []string{"late_life", "debt"}},
	{"kin", []string{"kin"}},
	{"assisted_dying", []string{"assisted_dying*"}},
	{"milestones", []string{"milestones*"}},
	{"prison", []string{"prison"}},                    // ADR 0015 confinement
	{"service", []string{"service"}},                  // ADR 0015 conscription
	{"hard_years", []string{"disasters_hard_years*"}}, // ADR 0027
	{"karma", []string{"karma_due"}},                  // ADR 0028
	{"world_shift", []string{"world_shift*"}},         // ADR 0031
	{"kin_duties", []string{"kin_duties"}},            // ADR 0029
	{"homeward", []string{"homeward"}},                // ADR 0032
	{"courts", []string{"courts_trials"}},
	{"women", []string{"women_arc"}},
}

func arcOf(file string) string {
	base := path.Base(file)
	for _, a := range arcs {
		for _, g := range a.globs {
			if ok, _ := path.Match(g, base); ok {
				return a.id
			}
		}
	}
	return ""
}

// corpus is the loaded content plus every card, flattened.
type corpus struct {
	b       *content.Bundle
	periods []period
	cards   []*card
}

func load(dir string) (*corpus, error) {
	fsys := os.DirFS(dir)
	b, err := content.Load(fsys)
	if err != nil {
		return nil, err
	}
	c := &corpus{b: b, periods: readPeriods(fsys)}
	files := cardFiles(fsys)
	rankCards := map[string][]string{} // card id -> occupations whose ranks list it
	occByID := map[string]*content.Occupation{}
	for _, o := range b.Occupations {
		occByID[o.ID] = o
		for _, r := range o.Ranks {
			for _, id := range r.Cards {
				rankCards[id] = appendUnique(rankCards[id], o.ID)
			}
		}
	}
	realmCosmo := map[string]string{}
	var realmIDs []string
	for _, r := range b.Afterlife.Realms {
		realmCosmo[r.ID] = r.Cosmology
		realmIDs = append(realmIDs, r.ID)
	}
	scenarios := map[string]*content.Scenario{}
	for _, s := range b.Scenarios {
		scenarios[s.ID] = s
	}
	var territoryIDs []string
	for _, t := range b.World.Territories {
		territoryIDs = append(territoryIDs, t.ID)
	}

	finish := func(cd *card, r refs, brief string, ages *window) {
		cd.File = files[cd.ID]
		// Territory: the brief, then the condition, then the file name of a per-Territory file.
		if brief != "" {
			t, p, _ := strings.Cut(brief, "/")
			cd.Territories = appendUnique(cd.Territories, t)
			cd.Periods = appendUnique(cd.Periods, p)
		}
		for _, v := range []string{"territory", "residence", "origin"} {
			for _, t := range r.eq[v] {
				cd.Territories = appendUnique(cd.Territories, t)
			}
		}
		if cd.Scenario != "" {
			if s := scenarios[cd.Scenario]; s != nil {
				for _, t := range s.Territories {
					if t != content.AllTerritories {
						cd.Territories = appendUnique(cd.Territories, t)
						continue
					}
					for _, id := range territoryIDs { // a scenario of every Territory counts in every row
						cd.Territories = appendUnique(cd.Territories, id)
					}
				}
				if len(cd.Periods) == 0 {
					w := window{lo: s.Years[0], hi: s.Years[1], hasLo: true, hasHi: true}
					cd.Periods = c.periodsOf(w)
				}
			}
		}
		if len(cd.Territories) == 0 && cd.File != "" {
			if t := territoryInName(cd.File, territoryIDs); t != "" {
				cd.Territories = []string{t}
			}
		}
		if len(cd.Periods) == 0 && r.years.bounded() {
			cd.Periods = c.periodsOf(r.years)
		}
		cd.AnyPeriod = len(cd.Periods) == 0
		if strings.HasPrefix(cd.File, "events/") || strings.HasPrefix(cd.File, "moments/") {
			cd.Arc = arcOf(cd.File)
		}
		for _, v := range r.factEq["illness"] { // `== ""` says "no illness", not a disease
			if v != "" {
				cd.Illness = appendUnique(cd.Illness, v)
			}
		}
		cd.Env = r.env
		// Life stage: the Moment's ages, else the condition's age window.
		w := r.ages
		if ages != nil {
			w = *ages
		}
		if lifeKind(cd.Kind) {
			if w.bounded() {
				for _, s := range stages {
					if w.overlaps(s.lo, s.hi) {
						cd.Stages = append(cd.Stages, s.id)
					}
				}
			}
			cd.AnyStage = len(cd.Stages) == 0
		}
		for _, f := range r.eq["faith"] {
			cd.Faiths = appendUnique(cd.Faiths, f)
		}
		for _, br := range r.eq["branch"] {
			cd.Faiths = appendUnique(cd.Faiths, "branch:"+br)
		}
		for _, o := range r.eq["occupation"] {
			cd.Occupations = appendUnique(cd.Occupations, o)
		}
		for _, o := range rankCards[cd.ID] {
			cd.Occupations = appendUnique(cd.Occupations, o)
		}
		for _, o := range cd.Occupations {
			if occ := occByID[o]; occ != nil && occ.Sector != "" {
				cd.Sectors = appendUnique(cd.Sectors, occ.Sector)
			}
		}
		for _, v := range []string{"pursuit", "secondary"} {
			for _, p := range r.eq[v] {
				cd.Pursuits = appendUnique(cd.Pursuits, p)
			}
		}
		for _, rl := range r.eq["realm"] {
			cd.Realms = appendUnique(cd.Realms, rl)
		}
		for _, rl := range r.eq["role"] {
			cd.Roles = appendUnique(cd.Roles, rl)
		}
		for _, rl := range cd.Realms {
			if co := realmCosmo[rl]; co != "" {
				cd.Cosmologies = appendUnique(cd.Cosmologies, co)
			}
		}
		for _, f := range r.facts {
			cd.FactsRead = appendUnique(cd.FactsRead, f)
		}
		c.cards = append(c.cards, cd)
	}

	for _, e := range b.Events {
		cd := &card{ID: e.ID, Status: e.Status, Sensitive: e.Sensitive, Weight: weight(e.Weight),
			Choices: len(e.Choices), Scenario: e.Scenario, Scenes: e.Scene}
		switch {
		case len(e.Realms) > 0:
			cd.Kind = kindAfterlifeEvent
		case len(e.Choices) > 0 || e.DebtDecision:
			cd.Kind = kindDecision
		default:
			cd.Kind = kindEvent
		}
		cd.Heavy, cd.Small, cd.Major = e.Heavy, e.Small, e.Salience == content.SalienceMajor
		cd.Pursuits = slices.Clone(e.Pursuits)
		cd.Realms = expandRealms(e.Realms, realmIDs)
		outcomes := slices.Clone(e.Outcomes)
		for _, ch := range e.Choices {
			outcomes = append(outcomes, ch.Outcomes...)
		}
		for _, o := range outcomes {
			if o.Faith != "" {
				cd.Conversions = appendUnique(cd.Conversions, o.Faith)
			}
			cd.FactsSet = addHook(cd.FactsSet, o.Facts)
		}
		finish(cd, parseWhen(e.When), e.Brief, nil)
	}
	for _, m := range b.Moments {
		cd := &card{ID: m.ID, Kind: kindMoment, Status: m.Status, Sensitive: m.Sensitive, Weight: weight(m.Weight),
			Tone: tone(m.Tone), Scenes: m.Scene}
		cd.FactsSet = addHook(cd.FactsSet, m.Facts)
		cd.Heavy = m.Heavy
		var ages *window
		if len(m.Ages) == 2 {
			ages = &window{lo: m.Ages[0], hi: m.Ages[1], hasLo: true, hasHi: true}
		}
		finish(cd, parseWhen(m.When), m.Brief, ages)
	}
	for _, m := range b.AfterlifeMoments {
		cd := &card{ID: m.ID, Kind: kindAfterlifeMoment, Status: m.Status, Sensitive: m.Sensitive,
			Weight: weight(m.Weight), Tone: tone(m.Tone), Scenes: m.Scene, Heavy: m.Heavy}
		cd.Realms = expandRealms(m.Realms, realmIDs)
		finish(cd, parseWhen(m.When), m.Brief, nil)
	}
	for _, role := range b.Afterlife.Roles {
		base := func(id, kind string, meta content.CardMeta, choices int) *card {
			cd := &card{ID: id, Kind: kind, Status: meta.Status, Sensitive: meta.Sensitive, Weight: 1,
				Choices: choices, Roles: []string{role.ID}, Scenes: meta.Scene, Heavy: meta.Heavy}
			if role.Realm != "" {
				cd.Realms = []string{role.Realm}
			}
			if role.Cosmology != "" {
				cd.Cosmologies = []string{role.Cosmology}
			}
			cd.File = "afterlife/roles"
			return cd
		}
		for _, q := range role.Quests {
			for _, s := range q.Steps {
				cd := base(s.ID, kindQuestStep, s.CardMeta, len(s.Choices))
				finish(cd, parseWhen(q.When), s.Brief, nil)
				cd.File = "afterlife/roles"
			}
		}
		for _, x := range role.Crossings {
			cd := base(x.ID, kindCrossing, x.CardMeta, len(x.Choices))
			finish(cd, refs{eq: map[string][]string{}}, x.Brief, nil)
			cd.File = "afterlife/roles"
		}
	}
	sort.SliceStable(c.cards, func(i, j int) bool { return c.cards[i].ID < c.cards[j].ID })
	return c, nil
}

func (c *corpus) periodsOf(w window) []string {
	var out []string
	for _, p := range c.periods {
		if w.overlaps(p.lo, p.hi) {
			out = append(out, p.id)
		}
	}
	return out
}

// readPeriods lists the brief buckets from the file names under briefs/.
func readPeriods(fsys fs.FS) []period {
	seen := map[string]bool{}
	var out []period
	_ = fs.WalkDir(fsys, "briefs", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || path.Ext(p) != ".yml" {
			return nil
		}
		id := strings.TrimSuffix(path.Base(p), ".yml")
		a, z, ok := strings.Cut(id, "-")
		lo, e1 := strconv.Atoi(a)
		hi, e2 := strconv.Atoi(z)
		if !ok || e1 != nil || e2 != nil || seen[id] {
			return nil
		}
		seen[id] = true
		out = append(out, period{id, lo, hi})
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].lo < out[j].lo })
	return out
}

// cardFiles maps every card id of events/ and moments/ to its file ("events/path_monk").
func cardFiles(fsys fs.FS) map[string]string {
	out := map[string]string{}
	for _, dir := range []string{"events", "moments"} {
		entries, _ := fs.ReadDir(fsys, dir)
		for _, en := range entries {
			if en.IsDir() || path.Ext(en.Name()) != ".yml" {
				continue
			}
			raw, err := fs.ReadFile(fsys, dir+"/"+en.Name())
			if err != nil {
				continue
			}
			var items []struct {
				ID string `yaml:"id"`
			}
			if yaml.Unmarshal(raw, &items) != nil {
				continue
			}
			name := dir + "/" + strings.TrimSuffix(en.Name(), ".yml")
			for _, it := range items {
				out[it.ID] = name
			}
		}
	}
	return out
}

// territoryInName finds the longest Territory id in a per-Territory file name (history_*, place_*).
func territoryInName(file string, ids []string) string {
	base := path.Base(file)
	if !strings.HasPrefix(base, "history_") && !strings.HasPrefix(base, "place_") {
		return ""
	}
	best := ""
	for _, id := range ids {
		if strings.Contains(base, id) && len(id) > len(best) {
			best = id
		}
	}
	return best
}

func expandRealms(patterns, ids []string) []string {
	var out []string
	for _, p := range patterns {
		if pre, ok := strings.CutSuffix(p, "*"); ok {
			for _, id := range ids {
				if strings.HasPrefix(id, pre) {
					out = appendUnique(out, id)
				}
			}
			continue
		}
		out = appendUnique(out, p)
	}
	return out
}

func addHook(set []string, h *content.FactHook) []string {
	if h == nil {
		return set
	}
	for _, f := range h.Set {
		set = appendUnique(set, f)
	}
	for f := range h.SetValues {
		set = appendUnique(set, f)
	}
	sort.Strings(set)
	return set
}

func weight(w float64) float64 {
	if w <= 0 {
		return 1
	}
	return w
}

func tone(t string) string {
	if t == "" {
		return "plain"
	}
	return t
}

func appendUnique(s []string, v string) []string {
	if slices.Contains(s, v) {
		return s
	}
	return append(s, v)
}
