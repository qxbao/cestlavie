// Loại đầu vào: Life alive in the last timeline year (born a few years before), Life born in the last timeline year, Life that dies before the last timeline year (elderly birth), birth in every Territory of the tables, timeline whose last year is moved in world.yml, replay of a Life that reaches the last year

package engine_test

// Black-box probe of the End of the Three Worlds hook for Lives (phase 4c). It only goes through
// the public engine API (Start / Advance / Choose / Replay) and content.Load. The id of the End
// event is not assumed: it is the event that every surviving Life meets in the last timeline year
// and that no Life meets in any other year. "The last timeline year" is the `to` field of
// content/world/world.yml.

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

const probeContentDir = "../../../content"

func probeLoad(t *testing.T, fsys string) *content.Bundle {
	t.Helper()
	b, err := content.Load(os.DirFS(fsys))
	if err != nil {
		t.Fatalf("content in %s must load: %v", fsys, err)
	}
	return b
}

// probeMovedTimeline copies content/ into a temporary directory with the last timeline year moved
// down to newTo: world.yml's `to` (and the last Polities that end on it), the Territory tables
// trimmed to the new range, and Rebirth Gate year ranges that end on the old last year.
// Nothing else is rewritten, so content that hard-codes the old year does not move with it.
func probeMovedTimeline(t *testing.T, oldTo, newTo int) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(probeContentDir)); err != nil {
		t.Fatal(err)
	}
	old := strconv.Itoa(oldTo)
	toField := regexp.MustCompile(`\bto:\s*` + old + `\b`)
	yearRow := regexp.MustCompile(`^\s+(\d{4}):`)
	gateRange := regexp.MustCompile(`(years:\s*\[\s*\d+\s*,\s*)` + old + `(\s*\])`)
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".yml") {
			return err
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		s := string(raw)
		rel, _ := filepath.Rel(dir, p)
		rel = filepath.ToSlash(rel)
		switch {
		case rel == "world/world.yml":
			s = toField.ReplaceAllString(s, "to: "+strconv.Itoa(newTo))
		case strings.HasPrefix(rel, "world/"):
			var keep []string
			for _, line := range strings.Split(s, "\n") {
				if m := yearRow.FindStringSubmatch(line); m != nil {
					if y, _ := strconv.Atoi(m[1]); y > newTo {
						continue
					}
				}
				keep = append(keep, line)
			}
			s = strings.Join(keep, "\n")
		default:
			s = gateRange.ReplaceAllString(s, "${1}"+strconv.Itoa(newTo)+"${2}")
		}
		return os.WriteFile(p, []byte(s), 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

// probeRun is what one Life showed, year by year.
type probeRun struct {
	seed     uint64
	birth    engine.Birth
	ids      map[int][]string // event ids seen in each year (entries, cards, choice outcomes)
	texts    map[string]string
	diedIn   int // the year of an ordinary death (0 = none)
	lastYear int
	log      []string
	final    probeFinal
}

// probeFinal is the state a Life is left in when the probe stops driving it.
type probeFinal struct {
	Status engine.Status
	Year   int
	Stats  engine.Stats
	Skills map[string]int
}

// probePlay runs a Life through the public API, always taking the first option, until it ends or
// dies an ordinary death (what follows a death, the Afterlife, is not part of this probe).
func probePlay(t *testing.T, c *content.Bundle, seed uint64, b engine.Birth) probeRun {
	t.Helper()
	l, err := engine.Start(c, seed, b)
	if err != nil {
		t.Fatalf("Start(seed %d, %+v): %v", seed, b, err)
	}
	r := probeRun{seed: seed, birth: b}
	probeDrive(t, l, &r)
	return r
}

func probeDrive(t *testing.T, l *engine.Life, r *probeRun) {
	t.Helper()
	r.ids, r.texts = map[int][]string{}, map[string]string{}
	defer func() { r.final = probeFinal{l.Status(), l.Year(), l.Stats(), l.Skills()} }()
	note := func(year int, id, text string) {
		r.ids[year] = append(r.ids[year], id)
		if text != "" {
			r.texts[id] = text
		}
	}
	seed, b := r.seed, r.birth
	for range 400 {
		ys := l.Advance()
		for _, y := range ys {
			r.lastYear = max(r.lastYear, y.Year)
			for _, e := range y.Entries {
				note(y.Year, e.EventID, e.Text)
			}
			if y.Decision != nil {
				note(y.Year, y.Decision.EventID, y.Decision.Text)
			}
			if y.Died {
				r.diedIn = y.Year
				return
			}
		}
		if l.Status() == engine.Dead {
			if r.diedIn == 0 { // a death by choice (assisted dying) ends the Life without a year marked Died
				r.diedIn = l.Year()
			}
			return
		}
		d := l.Pending()
		if d == nil {
			if len(ys) == 0 {
				return // the Life has ended in some other way (e.g. the End of the Three Worlds)
			}
			continue
		}
		if len(d.Choices) == 0 {
			t.Fatalf("seed %d: decision card %q has no choices", seed, d.EventID)
		}
		cardYear := l.Year()
		res, err := l.Choose(d.Choices[0].ID)
		if err != nil {
			t.Fatalf("seed %d: Choose: %v", seed, err)
		}
		r.log = append(r.log, d.Choices[0].ID)
		for _, e := range res {
			note(cardYear, e.EventID, e.Text)
		}
	}
	t.Fatalf("seed %d, birth %+v: the Life did not end within 400 Advance calls (last year %d)", seed, b, r.lastYear)
}

func (r probeRun) survived(to int) bool { return r.diedIn == 0 || r.diedIn >= to }

// endEventID finds the one event every survivor meets in year `to` and no run meets in another year.
// It returns "" when there is none.
func endEventID(runs []probeRun, to int) string {
	var cand []string
	first := true
	for _, r := range runs {
		if !r.survived(to) {
			continue
		}
		ids := slices.Clone(r.ids[to])
		if first {
			cand, first = ids, false
			continue
		}
		cand = slices.DeleteFunc(cand, func(id string) bool { return !slices.Contains(ids, id) })
	}
	cand = slices.DeleteFunc(cand, func(id string) bool {
		for _, r := range runs {
			for y, ids := range r.ids {
				if y != to && slices.Contains(ids, id) {
					return true
				}
			}
		}
		return false
	})
	sort.Strings(cand)
	cand = slices.Compact(cand)
	if len(cand) == 0 {
		return ""
	}
	return cand[0]
}

func probeRuns(t *testing.T, c *content.Bundle, births []engine.Birth, seeds int) []probeRun {
	t.Helper()
	var runs []probeRun
	for _, b := range births {
		for s := 1; s <= seeds; s++ {
			runs = append(runs, probePlay(t, c, uint64(s)*7919+uint64(b.Year), b))
		}
	}
	return runs
}

func assertNoYearPast(t *testing.T, runs []probeRun, to int) {
	t.Helper()
	for _, r := range runs {
		if r.lastYear > to {
			t.Fatalf("seed %d, birth %+v: the Life ran to %d, past the last timeline year %d", r.seed, r.birth, r.lastYear, to)
		}
	}
}

func assertSurvivorsMeetEnd(t *testing.T, runs []probeRun, to int, endID string) int {
	t.Helper()
	if endID == "" {
		t.Fatalf("no event is met by every Life alive in the last timeline year %d (and only then): the End of the Three Worlds does not fire", to)
	}
	n := 0
	for _, r := range runs {
		if !r.survived(to) {
			continue
		}
		n++
		if r.lastYear != to {
			t.Fatalf("seed %d, birth %+v: a Life alive in %d must end in %d, ended in %d", r.seed, r.birth, to, to, r.lastYear)
		}
		if !slices.Contains(r.ids[to], endID) {
			t.Fatalf("seed %d, birth %+v: the End of the Three Worlds (%q) did not fire in %d: %v", r.seed, r.birth, endID, to, r.ids[to])
		}
		if strings.TrimSpace(r.texts[endID]) == "" {
			t.Fatalf("the End of the Three Worlds (%q) must show a content-defined text", endID)
		}
	}
	return n
}

func TestEndOfTheThreeWorldsProbe(t *testing.T) {
	t.Parallel()
	c := probeLoad(t, probeContentDir)
	to := c.World.To

	alive := probeRuns(t, c, []engine.Birth{{Year: to - 4}}, 24)
	newborn := probeRuns(t, c, []engine.Birth{{Year: to}}, 12)
	elderly := probeRuns(t, c, []engine.Birth{{Year: to - 85}}, 24)
	all := slices.Concat(alive, newborn, elderly)
	endID := endEventID(slices.Concat(alive, elderly), to)

	t.Run("Life alive in the last timeline year", func(t *testing.T) {
		assertNoYearPast(t, alive, to)
		if n := assertSurvivorsMeetEnd(t, alive, to, endID); n == 0 {
			t.Fatal("test premise: some Lives born four years before the end must survive to it")
		}
		if endID == "death" || endID == "birth" {
			t.Fatalf("the End of the Three Worlds must be its own event, not %q", endID)
		}
	})

	t.Run("Life born in the last timeline year", func(t *testing.T) {
		assertNoYearPast(t, newborn, to)
		if n := assertSurvivorsMeetEnd(t, newborn, to, endID); n == 0 {
			t.Fatal("test premise: some newborns must be alive in the last year")
		}
	})

	t.Run("Life that dies before the last timeline year", func(t *testing.T) {
		assertNoYearPast(t, elderly, to)
		died := 0
		for _, r := range elderly {
			if r.survived(to) {
				continue
			}
			died++
			for y, ids := range r.ids {
				if slices.Contains(ids, endID) {
					t.Fatalf("seed %d: a Life dead in %d met the End of the Three Worlds in %d", r.seed, r.diedIn, y)
				}
			}
		}
		if died == 0 {
			t.Fatal("test premise: some Lives born 85 years before the end must die before it")
		}
		assertSurvivorsMeetEnd(t, elderly, to, endID)
	})

	t.Run("birth in every Territory of the tables", func(t *testing.T) {
		var runs []probeRun
		for _, tt := range c.World.Territories {
			for s := uint64(1); s <= 3; s++ {
				runs = append(runs, probePlay(t, c, s*104729, engine.Birth{Year: to - 2, Territory: tt.ID}))
			}
		}
		assertNoYearPast(t, runs, to)
		if n := assertSurvivorsMeetEnd(t, runs, to, endID); n == 0 {
			t.Fatal("test premise: some Lives must survive two years")
		}
	})

	t.Run("timeline whose last year is moved in world.yml", func(t *testing.T) {
		newTo := to - 5
		moved := probeLoad(t, probeMovedTimeline(t, to, newTo))
		if moved.World.To != newTo {
			t.Fatalf("test premise: moved world.yml must end in %d, got %d", newTo, moved.World.To)
		}
		runs := probeRuns(t, moved, []engine.Birth{{Year: newTo - 4}, {Year: newTo - 85}}, 16)
		assertNoYearPast(t, runs, newTo)
		if n := assertSurvivorsMeetEnd(t, runs, newTo, endID); n == 0 {
			t.Fatal("test premise: some Lives must survive to the moved last year")
		}
		// With the original timeline the same event does not happen in the moved year.
		for _, r := range all {
			if slices.Contains(r.ids[newTo], endID) {
				t.Fatalf("seed %d: with the last year %d the End fired in %d", r.seed, to, newTo)
			}
		}
		if _, err := engine.Start(moved, 1, engine.Birth{Year: to}); err == nil {
			t.Fatalf("a birth in %d must be refused once the timeline ends in %d", to, newTo)
		}
	})

	t.Run("replay of a Life that reaches the last year", func(t *testing.T) {
		var r *probeRun
		for _, group := range [][]probeRun{elderly, alive} {
			for i := range group {
				if r == nil && group[i].survived(to) && len(group[i].log) > 0 {
					r = &group[i]
				}
			}
		}
		if r == nil {
			t.Fatal("test premise: some Life alive in the last year must have met a decision card")
		}
		// Replay stops right after the last choice; driving it on must end where the original did.
		l, err := engine.Replay(c, r.seed, r.birth, r.log)
		if err != nil {
			t.Fatal(err)
		}
		again := probeRun{seed: r.seed, birth: r.birth}
		probeDrive(t, l, &again)
		if len(again.log) != 0 {
			t.Fatalf("the replayed Life met %d more decision cards than the original", len(again.log))
		}
		if !reflect.DeepEqual(again.final, r.final) {
			t.Fatalf("replayed Life ends differently:\n got %+v\nwant %+v", again.final, r.final)
		}
		if again.lastYear > to {
			t.Fatalf("the replayed Life ran past %d to %d", to, again.lastYear)
		}
	})
}
