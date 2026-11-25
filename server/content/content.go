// Package content loads and validates the game's declarative content (YAML + expr-lang).
//
// Load is the single gate shared by the server and the linter, so invalid content never
// reaches the engine. All problems are collected (errors.Join) with their file names.
package content

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"sort"
	"strings"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/vm"
	"gopkg.in/yaml.v3"
)

// Core stats (0–100). The names are used in YAML and in condition expressions.
const (
	StatHealth    = "health"
	StatHappiness = "happiness"
	StatRelations = "relations"
	StatKnowledge = "knowledge"
)

// Stats lists the core stats in a fixed order.
var Stats = []string{StatHealth, StatHappiness, StatRelations, StatKnowledge}

// Env is the environment condition expressions are evaluated in.
type Env struct {
	Age       int `expr:"age"`
	Year      int `expr:"year"`
	Health    int `expr:"health"`
	Happiness int `expr:"happiness"`
	Relations int `expr:"relations"`
	Knowledge int `expr:"knowledge"`
}

// Life is the shared configuration of a Life (life.yml).
type Life struct {
	MortalityTable string         `yaml:"mortality_table"`
	StartStats     map[string]int `yaml:"start_stats"`
	EventChance    float64        `yaml:"event_chance"`
	BirthText      string         `yaml:"birth_text"`
	DeathText      string         `yaml:"death_text"`
}

// Band is an age range with yearly death probability q.
type Band struct {
	From int     `yaml:"from"`
	To   int     `yaml:"to"`
	Q    float64 `yaml:"q"`
}

// MortalityTable is a simple mortality table by age band.
type MortalityTable struct {
	ID    string `yaml:"id"`
	Bands []Band `yaml:"bands"`
}

// Q returns the base death probability at the given age (ages past the last band are certain death).
func (t *MortalityTable) Q(age int) float64 {
	for _, b := range t.Bands {
		if age >= b.From && age <= b.To {
			return b.Q
		}
	}
	return 1
}

// Outcome is a weighted result.
type Outcome struct {
	Weight  float64        `yaml:"weight"`
	Text    string         `yaml:"text"`
	Effects map[string]int `yaml:"effects"`
	Then    string         `yaml:"then"` // id of a follow-up event (next year)
}

// Choice is one option of a decision card.
type Choice struct {
	ID       string    `yaml:"id"`
	Label    string    `yaml:"label"`
	Outcomes []Outcome `yaml:"outcomes"`
}

// Event is either automatic (Outcomes) or a decision card (Choices).
type Event struct {
	ID       string    `yaml:"id"`
	Title    string    `yaml:"title"`
	Text     string    `yaml:"text"`
	When     string    `yaml:"when"`
	Weight   float64   `yaml:"weight"`
	Once     bool      `yaml:"once"`
	Outcomes []Outcome `yaml:"outcomes"`
	Choices  []Choice  `yaml:"choices"`

	program *vm.Program
}

// Eligible reports whether the event's condition holds for env.
func (e *Event) Eligible(env Env) (bool, error) {
	if e.program == nil {
		return true, nil
	}
	out, err := expr.Run(e.program, env)
	if err != nil {
		return false, fmt.Errorf("event %q: %w", e.ID, err)
	}
	ok, _ := out.(bool)
	return ok, nil
}

// Bundle is all content, loaded and validated.
type Bundle struct {
	Version   string // content hash, stored with the Life so it can be reproduced
	Life      Life
	Mortality *MortalityTable
	Events    []*Event // ordered by id so results are deterministic
	byID      map[string]*Event
}

// Event looks an event up by id.
func (b *Bundle) Event(id string) *Event { return b.byID[id] }

// Load reads content from fsys (rooted at the content/ directory). It returns a joined error on any problem.
func Load(fsys fs.FS) (*Bundle, error) {
	var errs []error
	add := func(file string, err error) { errs = append(errs, fmt.Errorf("%s: %w", file, err)) }

	b := &Bundle{byID: map[string]*Event{}}

	files, err := collect(fsys)
	if err != nil {
		return nil, err
	}
	b.Version = version(files)

	// life.yml
	if raw, ok := files["life.yml"]; !ok {
		add("life.yml", errors.New("file missing"))
	} else if err := decode(raw, &b.Life); err != nil {
		add("life.yml", err)
	}

	// mortality.yml
	var mt struct {
		Tables []*MortalityTable `yaml:"tables"`
	}
	if raw, ok := files["mortality.yml"]; !ok {
		add("mortality.yml", errors.New("file missing"))
	} else if err := decode(raw, &mt); err != nil {
		add("mortality.yml", err)
	}
	tables := map[string]*MortalityTable{}
	for _, t := range mt.Tables {
		if _, dup := tables[t.ID]; dup {
			add("mortality.yml", fmt.Errorf("mortality table %q has a duplicate id", t.ID))
		}
		tables[t.ID] = t
		if len(t.Bands) == 0 {
			add("mortality.yml", fmt.Errorf("table %q has no age bands", t.ID))
		}
		for _, bd := range t.Bands {
			if bd.From > bd.To || bd.Q < 0 || bd.Q > 1 {
				add("mortality.yml", fmt.Errorf("table %q: invalid band %d–%d q=%v", t.ID, bd.From, bd.To, bd.Q))
			}
		}
	}
	if t, ok := tables[b.Life.MortalityTable]; ok {
		b.Mortality = t
	} else {
		add("life.yml", fmt.Errorf("mortality_table %q does not exist", b.Life.MortalityTable))
	}
	if b.Life.EventChance < 0 || b.Life.EventChance > 1 {
		add("life.yml", fmt.Errorf("event_chance %v is outside [0,1]", b.Life.EventChance))
	}
	for _, s := range Stats {
		if v, ok := b.Life.StartStats[s]; !ok || v < 0 || v > 100 {
			add("life.yml", fmt.Errorf("start_stats missing or outside [0,100]: %s", s))
		}
	}
	for s := range b.Life.StartStats {
		if !validStat(s) {
			add("life.yml", fmt.Errorf("start_stats: unknown stat %q", s))
		}
	}

	// events/*.yml
	names := make([]string, 0)
	for name := range files {
		if strings.HasPrefix(name, "events/") {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	type src struct {
		file string
		ev   *Event
	}
	var all []src
	for _, name := range names {
		var evs []*Event
		if err := decode(files[name], &evs); err != nil {
			add(name, err)
			continue
		}
		for _, e := range evs {
			if e.ID == "" {
				add(name, errors.New("event is missing an id"))
				continue
			}
			if _, dup := b.byID[e.ID]; dup {
				add(name, fmt.Errorf("event %q has a duplicate id", e.ID))
				continue
			}
			b.byID[e.ID] = e
			all = append(all, src{name, e})
		}
	}
	sort.Slice(all, func(i, j int) bool { return all[i].ev.ID < all[j].ev.ID })
	for _, s := range all {
		b.Events = append(b.Events, s.ev)
		for _, err := range b.checkEvent(s.ev) {
			add(s.file, err)
		}
	}

	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return b, nil
}

func (b *Bundle) checkEvent(e *Event) []error {
	var errs []error
	bad := func(format string, a ...any) {
		errs = append(errs, fmt.Errorf("event %q: "+format, append([]any{e.ID}, a...)...))
	}
	if e.Weight <= 0 {
		bad("weight must be > 0")
	}
	if e.When != "" {
		p, err := expr.Compile(e.When, expr.Env(Env{}), expr.AsBool())
		if err != nil {
			bad("when expression %q is invalid: %v", e.When, err)
		}
		e.program = p
	}
	switch {
	case len(e.Outcomes) > 0 && len(e.Choices) > 0:
		bad("must have either outcomes or choices, not both")
	case len(e.Outcomes) == 0 && len(e.Choices) == 0:
		bad("needs outcomes or choices")
	}
	for i, o := range e.Outcomes {
		errs = append(errs, b.checkOutcome(e.ID, fmt.Sprintf("outcomes[%d]", i), o)...)
	}
	seen := map[string]bool{}
	for _, c := range e.Choices {
		if c.ID == "" || seen[c.ID] {
			bad("choice has a missing or duplicate id %q", c.ID)
		}
		seen[c.ID] = true
		if len(c.Outcomes) == 0 {
			bad("choice %q has no outcomes", c.ID)
		}
		for i, o := range c.Outcomes {
			errs = append(errs, b.checkOutcome(e.ID, fmt.Sprintf("choices[%s].outcomes[%d]", c.ID, i), o)...)
		}
	}
	return errs
}

func (b *Bundle) checkOutcome(eventID, where string, o Outcome) []error {
	var errs []error
	if o.Weight <= 0 {
		errs = append(errs, fmt.Errorf("event %q %s: weight must be > 0", eventID, where))
	}
	for s := range o.Effects {
		if !validStat(s) {
			errs = append(errs, fmt.Errorf("event %q %s: unknown stat %q", eventID, where, s))
		}
	}
	if o.Then != "" {
		if _, ok := b.byID[o.Then]; !ok {
			errs = append(errs, fmt.Errorf("event %q %s: broken reference then=%q", eventID, where, o.Then))
		}
	}
	return errs
}

func validStat(s string) bool { return slices.Contains(Stats, s) }

// decode parses YAML strictly: unknown keys are errors.
func decode(raw []byte, out any) error {
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(out); err != nil {
		return err
	}
	return nil
}

func collect(fsys fs.FS) (map[string][]byte, error) {
	files := map[string][]byte{}
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || (path.Ext(p) != ".yml" && path.Ext(p) != ".yaml") {
			return nil
		}
		raw, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		files[p] = raw
		return nil
	})
	return files, err
}

func version(files map[string][]byte) string {
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	h := sha256.New()
	for _, n := range names {
		h.Write([]byte(n))
		h.Write([]byte{0})
		h.Write(bytes.ReplaceAll(files[n], []byte("\r\n"), []byte("\n")))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))[:12]
}
