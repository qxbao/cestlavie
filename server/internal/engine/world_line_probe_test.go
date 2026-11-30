// Loại đầu vào: Lives of one Soul seed born after 2025 in one Territory (several birth years and Territories), Souls of different seeds living the same years 2026–2075, Life lived wholly before 2025, Lives whose World Line holds a scenario versus Lives whose World Line does not (events drawn in the window), Soul alive in the last timeline year (End scene: cross the Kalpa or the Abiding/Buddhahood exit), Soul whose Afterlife mortal clock reaches the last year, Soul that never reaches the End, replay of a Soul across the Kalpa turn, Soul of a later Kalpa playing on (former-Kalpa memory Anomaly)

package engine_test

// Black-box probe for phase 5b (Future & World Line). It only goes through the public engine API
// (StartSoul / Advance / Choose / ReplaySoul and the read-only views) and content.Load.
//
// The phase adds public views that do not exist at the commit this probe was written on, so they are
// found by reflection instead of being named in code (the probe must compile before the phase):
//   - the Kalpa counter of a Soul: a method of *Soul whose name contains "Kalpa" and returns an int
//     (or, failing that, an int field "Kalpa…" of the last Chronicle record);
//   - the scenarios a Life lived through: a field of LifeRecord (the Chronicle) whose name contains
//     "Scenario" or "WorldLine", a []string or a slice of structs with an ID/Id field.
//
// Nothing else is assumed about ids: the End scene is found by trying every option of every decision
// a Soul meets once it is present at the End; the Kalpa-crosser Imprint is an Imprint whose id
// contains "kalpa"; a former-Kalpa Anomaly is an event whose id or condition mentions "kalpa".

import (
	"encoding/json"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

const wlFuture = 2025 // the authored future starts after this year

// ---- reflection over the new public views ----

func wlKalpa(s *engine.Soul) (int, bool) {
	v := reflect.ValueOf(s)
	t := v.Type()
	for i := range t.NumMethod() {
		m := t.Method(i)
		if !strings.Contains(m.Name, "Kalpa") {
			continue
		}
		mv := v.Method(i)
		if mv.Type().NumIn() != 0 || mv.Type().NumOut() != 1 {
			continue
		}
		switch out := mv.Call(nil)[0]; out.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			return int(out.Int()), true
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			return int(out.Uint()), true
		}
	}
	if recs := s.Chronicle(); len(recs) > 0 {
		rv := reflect.ValueOf(recs[len(recs)-1])
		for i := range rv.NumField() {
			f := rv.Type().Field(i)
			if strings.Contains(f.Name, "Kalpa") && rv.Field(i).CanInt() {
				return int(rv.Field(i).Int()), true
			}
		}
	}
	return 0, false
}

func wlMustKalpa(t *testing.T, s *engine.Soul) int {
	t.Helper()
	k, ok := wlKalpa(s)
	if !ok {
		t.Fatal("the Soul exposes no Kalpa counter (no method of *engine.Soul named …Kalpa… returning an int, no Kalpa field in the Chronicle)")
	}
	return k
}

var wlScenarioField = regexp.MustCompile(`Scenario|WorldLine`)

// wlScenarios returns the scenario ids a Chronicle record lists, and whether the record has such a list.
func wlScenarios(rec engine.LifeRecord) ([]string, bool) {
	rv := reflect.ValueOf(rec)
	for i := range rv.NumField() {
		f := rv.Type().Field(i)
		if !wlScenarioField.MatchString(f.Name) || f.Type.Kind() != reflect.Slice {
			continue
		}
		fv := rv.Field(i)
		var ids []string
		for j := range fv.Len() {
			e := reflect.Indirect(fv.Index(j))
			switch e.Kind() {
			case reflect.String:
				ids = append(ids, e.String())
			case reflect.Struct:
				for _, n := range []string{"ID", "Id", "Scenario"} {
					if x := e.FieldByName(n); x.IsValid() && x.Kind() == reflect.String {
						ids = append(ids, x.String())
						break
					}
				}
			}
		}
		sort.Strings(ids)
		return slices.Compact(ids), true
	}
	return nil, false
}

// ---- driving a Soul ----

type wlPolicy struct {
	stayAtGate bool // leave a chosen Rebirth Gate unused so the Afterlife keeps running
}

func (p wlPolicy) pick(stage engine.Stage, d *engine.Decision) string {
	has := func(id string) bool {
		return slices.ContainsFunc(d.Choices, func(o engine.ChoiceOption) bool { return o.ID == id })
	}
	switch {
	case stage == engine.StageGate && p.stayAtGate && has(engine.ChoiceStay):
		return engine.ChoiceStay
	case stage == engine.StageGate && !p.stayAtGate:
		for _, o := range d.Choices {
			if o.ID != engine.ChoiceStay {
				return o.ID
			}
		}
	case stage == engine.StagePotion && has(engine.ChoiceRefuse):
		return engine.ChoiceRefuse // keep the past-life memory
	case strings.HasPrefix(d.EventID, "atheism_") && has("hold"):
		return "hold"
	case strings.HasPrefix(d.EventID, "atheism_") && has("retreat"):
		return "retreat"
	}
	return d.Choices[0].ID
}

// wlLife is what one Life of a Soul showed.
type wlLife struct {
	no     int
	events map[string][]int // event id → years it was seen in
	last   int              // last calendar year seen
	died   bool             // an ordinary death before the End
}

// wlRun drives a Soul and records every Life's events.
type wlRun struct {
	c     *content.Bundle
	seed  uint64
	birth engine.Birth
	s     *engine.Soul
	log   []string
	lives map[int]*wlLife
}

func wlStart(t *testing.T, c *content.Bundle, seed uint64, b engine.Birth) *wlRun {
	t.Helper()
	s, err := engine.StartSoul(c, seed, b)
	if err != nil {
		t.Fatalf("StartSoul(%d, %+v): %v", seed, b, err)
	}
	o := s.Life().Origin()
	return &wlRun{c: c, seed: seed, birth: engine.Birth{Year: o.Year, Territory: o.Territory}, s: s, lives: map[int]*wlLife{}}
}

func (r *wlRun) life() *wlLife {
	n := r.s.Lives()
	if r.lives[n] == nil {
		r.lives[n] = &wlLife{no: n, events: map[string][]int{}}
	}
	return r.lives[n]
}

// step answers the pending decision with the policy, or advances; it reports false once the Soul
// can go no further.
func (r *wlRun) step(t *testing.T, p wlPolicy) bool {
	t.Helper()
	if r.s.Closed() {
		return false
	}
	d := r.s.Pending()
	if d == nil {
		inLife := r.s.Stage() == engine.StageLife
		ys := r.s.Advance()
		if inLife {
			l := r.life()
			for _, y := range ys {
				l.last = max(l.last, y.Year)
				for _, e := range y.Entries {
					l.events[e.EventID] = append(l.events[e.EventID], y.Year)
				}
				if y.Decision != nil {
					l.events[y.Decision.EventID] = append(l.events[y.Decision.EventID], y.Year)
				}
				if y.Died && y.Year < r.c.World.To {
					l.died = true
				}
			}
		}
		return len(ys) > 0 || r.s.Pending() != nil
	}
	if len(d.Choices) == 0 {
		return false
	}
	stage := r.s.Stage()
	id := p.pick(stage, d)
	if stage == engine.StageLife {
		l := r.life()
		yr := r.s.Life().Year()
		l.events[d.EventID] = append(l.events[d.EventID], yr)
	}
	res, err := r.s.Choose(id)
	if err != nil {
		t.Fatalf("seed %d: Choose(%q) at stage %s: %v", r.seed, id, stage, err)
	}
	if stage == engine.StageLife {
		l := r.life()
		for _, e := range res {
			l.events[e.EventID] = append(l.events[e.EventID], l.last)
		}
	}
	r.log = append(r.log, id)
	return true
}

// until steps the Soul until done reports true or the Soul stops; it reports whether done was reached.
func (r *wlRun) until(t *testing.T, p wlPolicy, limit int, done func() bool) bool {
	t.Helper()
	for range limit {
		if done() {
			return true
		}
		if !r.step(t, p) {
			return done()
		}
	}
	return done()
}

func (r *wlRun) firstLifeOver() bool { return r.s.Lives() > 1 || r.s.Stage() != engine.StageLife }

// wlFirstLife plays the first Life of a Soul to its end and returns its Chronicle record and events.
func wlFirstLife(t *testing.T, c *content.Bundle, seed uint64, b engine.Birth) (engine.LifeRecord, *wlLife) {
	t.Helper()
	r := wlStart(t, c, seed, b)
	if !r.until(t, wlPolicy{}, 5000, r.firstLifeOver) {
		t.Fatalf("seed %d, birth %+v: the first Life did not end", seed, b)
	}
	return r.s.Chronicle()[0], r.lives[1]
}

// ---- World Line ----

type wlLived struct {
	seed      uint64
	territory string
	from, to  int
	scen      []string
	life      *wlLife
}

func wlLiveMany(t *testing.T, c *content.Bundle, seeds []uint64, terrs []string, years []int) []wlLived {
	t.Helper()
	var out []wlLived
	for _, tr := range terrs {
		for _, y := range years {
			for _, seed := range seeds {
				rec, l := wlFirstLife(t, c, seed, engine.Birth{Year: y, Territory: tr})
				sc, ok := wlScenarios(rec)
				if !ok {
					t.Fatal("the Chronicle record of a Life lists no scenarios (no LifeRecord field named …Scenario… or …WorldLine…)")
				}
				out = append(out, wlLived{seed: seed, territory: tr, from: rec.BirthYear, to: rec.BirthYear + rec.Age, scen: sc, life: l})
			}
		}
	}
	return out
}

func wlTerritories(c *content.Bundle) []string {
	ts := c.World.Territories
	ids := []string{ts[0].ID, ts[len(ts)/2].ID, ts[len(ts)-1].ID}
	slices.Sort(ids)
	return slices.Compact(ids)
}

func wlSeeds(n int, mul uint64) []uint64 {
	var s []uint64
	for i := 1; i <= n; i++ {
		s = append(s, uint64(i)*mul)
	}
	return s
}

func TestWorldLineProbe(t *testing.T) {
	t.Parallel()
	c := csLoad(t)
	terrs := wlTerritories(c)
	lived := wlLiveMany(t, c, wlSeeds(12, 7919), terrs, []int{2026, 2034, 2045})

	t.Run("Lives of one Soul seed born after 2025 in one Territory", func(t *testing.T) {
		seen, pairs := 0, 0
		for i, a := range lived {
			seen += len(a.scen)
			for j, b := range lived {
				// Same Soul seed and Territory, b lived through every year a did: b lived through
				// every scenario a did, since both live in the same fixed future.
				if i == j || a.seed != b.seed || a.territory != b.territory || b.from > a.from || b.to < a.to {
					continue
				}
				if a.from == b.from && a.to == b.to {
					continue
				}
				pairs++
				for _, x := range a.scen {
					if !slices.Contains(b.scen, x) {
						t.Errorf("seed %d in %s: the Life of %d–%d lived through scenario %q, the Life of %d–%d (same Soul seed, same years and more) did not: %v",
							a.seed, a.territory, a.from, a.to, x, b.from, b.to, b.scen)
					}
				}
			}
		}
		if seen == 0 {
			t.Fatal("no Life born after 2025 lived through any scenario of its World Line")
		}
		if pairs == 0 {
			t.Fatal("test premise: some Lives of one seed must cover the years of another")
		}
	})

	t.Run("Souls of different seeds living the same years 2026–2075", func(t *testing.T) {
		// Living through every scenario window is enough: the timeline itself runs on past them (ADR 0026).
		windowsEnd := 0
		for _, s := range c.Scenarios {
			windowsEnd = max(windowsEnd, s.Years[1])
		}
		sets := map[string][]uint64{}
		for _, l := range lived {
			if l.from == 2026 && l.to >= windowsEnd && l.territory == terrs[0] {
				k := strings.Join(l.scen, ",")
				sets[k] = append(sets[k], l.seed)
			}
		}
		more := wlLiveMany(t, c, wlSeeds(30, 104729), terrs[:1], []int{2026})
		for _, l := range more {
			if l.to >= windowsEnd {
				k := strings.Join(l.scen, ",")
				sets[k] = append(sets[k], l.seed)
			}
		}
		n := 0
		for _, s := range sets {
			n += len(s)
		}
		if n < 5 {
			t.Fatalf("test premise: at least 5 Lives born in 2026 must reach %d, got %d", windowsEnd, n)
		}
		if len(sets) < 2 {
			t.Fatalf("%d Souls living 2026–%d in %s all lived through the same scenarios %v: the World Line does not depend on the Soul",
				n, windowsEnd, terrs[0], sets)
		}
	})

	t.Run("Life lived wholly before 2025", func(t *testing.T) {
		for _, seed := range wlSeeds(6, 31) {
			rec, _ := wlFirstLife(t, c, seed, engine.Birth{Year: 1900, Territory: terrs[0]})
			sc, _ := wlScenarios(rec)
			if rec.BirthYear+rec.Age <= wlFuture && len(sc) > 0 {
				t.Errorf("seed %d: a Life of %d–%d lists future scenarios %v", seed, rec.BirthYear, rec.BirthYear+rec.Age, sc)
			}
		}
	})

	t.Run("Lives whose World Line holds a scenario versus Lives whose World Line does not", func(t *testing.T) {
		all := slices.Concat(lived, wlLiveMany(t, c, wlSeeds(20, 6151), terrs, []int{2030}))
		by := map[string]int{}
		for _, l := range all {
			for _, x := range l.scen {
				by[x]++
			}
		}
		checked := 0
		for x, n := range by {
			if n < 4 || n == len(all) {
				continue // too few Lives with it, or none without it, to compare
			}
			checked++
			// An event of the scenario's own cards: drawn after 2025 by Lives that lived through it, never by others.
			own := map[string]bool{}
			for _, l := range all {
				if slices.Contains(l.scen, x) {
					for id, ys := range l.life.events {
						if slices.ContainsFunc(ys, func(y int) bool { return y > wlFuture }) {
							own[id] = true
						}
					}
				}
			}
			for _, l := range all {
				if !slices.Contains(l.scen, x) {
					for id := range l.life.events {
						delete(own, id)
					}
				}
			}
			if len(own) == 0 {
				t.Errorf("scenario %q (lived through by %d of %d Lives) draws no event of its own: no event is seen only by Lives whose World Line holds it", x, n, len(all))
			}
		}
		if checked == 0 {
			t.Fatalf("test premise: some scenario must be lived through by some Lives and not others: %v", by)
		}
	})
}

// ---- End of the Three Worlds and the Kalpa turn ----

type wlSnap struct {
	Stage     engine.Stage
	Lives     int
	Memory    int
	Closed    bool
	Kalpa     int
	Imprints  []engine.HeldImprint
	Pending   *engine.Decision
	Chronicle []engine.LifeRecord
	LifeYear  int
	LifeStats engine.Stats
}

func wlSnapOf(s *engine.Soul) string {
	k, _ := wlKalpa(s)
	sn := wlSnap{Stage: s.Stage(), Lives: s.Lives(), Memory: s.Memory(), Closed: s.Closed(), Kalpa: k,
		Imprints: s.Imprints(), Pending: s.Pending(), Chronicle: s.Chronicle()}
	if l := s.Life(); l != nil {
		sn.LifeYear, sn.LifeStats = l.Year(), l.Stats()
	}
	b, _ := json.Marshal(sn)
	return string(b)
}

func wlReplay(t *testing.T, r *wlRun, log []string) *engine.Soul {
	t.Helper()
	s, err := engine.ReplaySoul(r.c, r.seed, r.birth, log)
	if err != nil {
		t.Fatalf("seed %d: ReplaySoul(%d actions): %v", r.seed, len(log), err)
	}
	return s
}

// wlSettle advances a Soul (bounded) until it waits on a decision or closes.
func wlSettle(s *engine.Soul) {
	for range 400 {
		if s.Closed() || s.Pending() != nil {
			return
		}
		if len(s.Advance()) == 0 && s.Pending() == nil {
			return
		}
	}
}

func wlKalpaImprint(s *engine.Soul) bool {
	if strings.Contains(strings.ToLower(s.Arriving()), "kalpa") {
		return true
	}
	return slices.ContainsFunc(s.Imprints(), func(h engine.HeldImprint) bool { return strings.Contains(strings.ToLower(h.ID), "kalpa") })
}

// wlEndChoices tries every option of the decisions a Soul meets once it is present at the End.
// It returns the action logs that close the Soul (the Abiding/Buddhahood exit) and that cross the
// Kalpa (the Kalpa counter goes up), "" when not found.
func wlEndChoices(t *testing.T, r *wlRun, k0 int) (exit, cross []string) {
	t.Helper()
	cur := slices.Clone(r.log)
	for range 8 {
		s := wlReplay(t, r, cur)
		wlSettle(s)
		d := s.Pending()
		if s.Closed() || d == nil {
			return exit, cross
		}
		want := wlPolicy{stayAtGate: true}.pick(s.Stage(), d)
		next := ""
		for _, o := range d.Choices {
			try := append(slices.Clone(cur), o.ID)
			b := wlReplay(t, r, try)
			wlSettle(b)
			k, _ := wlKalpa(b)
			switch {
			case b.Closed() && exit == nil:
				exit = try
			case !b.Closed() && k > k0 && cross == nil:
				cross = try
			}
			if !b.Closed() && (next == "" || o.ID == want) {
				next = o.ID
			}
		}
		if (exit != nil && cross != nil) || next == "" {
			return exit, cross
		}
		cur = append(cur, next)
	}
	return exit, cross
}

func wlCheckEnd(t *testing.T, r *wlRun, k0 int) []string {
	t.Helper()
	exit, cross := wlEndChoices(t, r, k0)
	if exit == nil {
		t.Fatalf("seed %d: a Soul present at the End is never offered an exit that closes it (Abiding/Buddhahood)", r.seed)
	}
	if cross == nil {
		t.Fatalf("seed %d: a Soul present at the End is never offered to cross the Kalpa (the Kalpa counter never goes up from %d)", r.seed, k0)
	}
	// The exit closes the Soul into the Chronicle.
	s := wlReplay(t, r, exit)
	wlSettle(s)
	recs := s.Chronicle()
	if len(recs) == 0 || recs[len(recs)-1].Ending == "" {
		t.Errorf("seed %d: the Abiding/Buddhahood exit leaves the last Chronicle record without an ending: %+v", r.seed, recs)
	}
	if st := s.Stage(); st == engine.StageLife || st == engine.StageAfterlife {
		t.Errorf("seed %d: after the exit the Soul is still in stage %s", r.seed, st)
	}
	// Crossing: the counter goes up by exactly one, the Soul holds the Kalpa-crosser Imprint, and goes on.
	x := wlReplay(t, r, cross)
	wlSettle(x)
	if k := wlMustKalpa(t, x); k != k0+1 {
		t.Errorf("seed %d: crossing the Kalpa moved the counter from %d to %d (want %d)", r.seed, k0, k, k0+1)
	}
	if !wlKalpaImprint(x) {
		t.Errorf("seed %d: crossing the Kalpa gives no Kalpa-crosser Imprint (imprints %+v, arriving %q)", r.seed, x.Imprints(), x.Arriving())
	}
	return cross
}

// wlPresentAtEnd plays Souls from the given births until one of them is present at the End, in a
// Life (Life alive in the last year) or in an Afterlife (mortal clock reaching it).
func wlPresentAtEnd(t *testing.T, c *content.Bundle, births []engine.Birth, seeds []uint64, inAfterlife bool, limit int) []*wlRun {
	t.Helper()
	var out []*wlRun
	to := c.World.To
	for _, b := range births {
		for _, seed := range seeds {
			r := wlStart(t, c, seed, b)
			if inAfterlife {
				ok := r.until(t, wlPolicy{stayAtGate: true}, 20000, func() bool {
					a := r.s.Afterlife()
					return r.s.Lives() > 1 || r.s.Closed() || (a != nil && a.MortalYear() >= to)
				})
				l := r.lives[1]
				if !ok || r.s.Lives() > 1 || r.s.Closed() || l == nil || !l.died {
					continue
				}
			} else {
				r.until(t, wlPolicy{}, 5000, r.firstLifeOver)
				l := r.lives[1]
				if l == nil || l.died || l.last < to {
					continue
				}
			}
			out = append(out, r)
			if len(out) >= limit {
				return out
			}
		}
	}
	return out
}

func TestKalpaProbe(t *testing.T) {
	t.Parallel()
	c := csLoad(t)
	to := c.World.To
	terr := c.World.Territories[0].ID

	var crossed []*wlRun

	t.Run("Soul alive in the last timeline year", func(t *testing.T) {
		runs := wlPresentAtEnd(t, c, []engine.Birth{{Year: to - 3, Territory: terr}, {Year: to - 3}}, wlSeeds(10, 7919), false, 2)
		if len(runs) == 0 {
			t.Fatal("test premise: some Lives born three years before the end must reach it")
		}
		for _, r := range runs {
			k0 := wlMustKalpa(t, r.s)
			cross := wlCheckEnd(t, r, k0)
			crossed = append(crossed, &wlRun{c: c, seed: r.seed, birth: r.birth, log: cross, lives: map[int]*wlLife{}})
		}
	})

	t.Run("Soul whose Afterlife mortal clock reaches the last year", func(t *testing.T) {
		var births []engine.Birth
		for _, y := range []int{to - 75, to - 85, to - 95} {
			births = append(births, engine.Birth{Year: y, Territory: terr})
		}
		runs := wlPresentAtEnd(t, c, births, wlSeeds(12, 15485863), true, 2)
		if len(runs) == 0 {
			t.Fatal("test premise: some Soul must die before the end and still be in its Afterlife when the mortal clock reaches it")
		}
		for _, r := range runs {
			k0 := wlMustKalpa(t, r.s)
			wlCheckEnd(t, r, k0)
		}
	})

	t.Run("Soul that never reaches the End", func(t *testing.T) {
		r := wlStart(t, c, 42, engine.Birth{Year: 1880, Territory: terr})
		k0 := wlMustKalpa(t, r.s)
		r.until(t, wlPolicy{}, 20000, func() bool { return r.s.Lives() > 2 || r.s.Closed() })
		if a := r.s.Afterlife(); a != nil && a.MortalYear() >= to {
			t.Skip("premise: this Soul's mortal clock reached the end")
		}
		if k := wlMustKalpa(t, r.s); k != k0 {
			t.Errorf("a Soul that never met the End moved from Kalpa %d to %d", k0, k)
		}
	})

	t.Run("replay of a Soul across the Kalpa turn", func(t *testing.T) {
		if len(crossed) == 0 {
			t.Fatal("no Soul crossed the Kalpa")
		}
		r := crossed[0]
		r.s = wlReplay(t, r, r.log)
		k1 := wlMustKalpa(t, r.s)
		lives := r.s.Lives()
		// Play on into the new Kalpa: the next Life starts, on a timeline that restarted.
		r.until(t, wlPolicy{}, 20000, func() bool { return r.s.Lives() > lives && r.s.Stage() == engine.StageLife })
		if r.s.Lives() <= lives {
			t.Fatalf("seed %d: after crossing the Kalpa no new Life starts (stage %s)", r.seed, r.s.Stage())
		}
		if y := r.s.Life().Origin().Year; y < c.World.From || y >= to {
			t.Errorf("seed %d: the first Life of the new Kalpa is born in %d, not on a timeline restarted at %d", r.seed, y, c.World.From)
		}
		if k := wlMustKalpa(t, r.s); k != k1 {
			t.Errorf("seed %d: the Kalpa counter moved from %d to %d without a new End", r.seed, k1, k)
		}
		for range 30 {
			r.step(t, wlPolicy{})
		}
		// Both sides play on to the next decision: an unlogged Advance after the last answer is not part of the log.
		wlSettle(r.s)
		want := wlSnapOf(r.s)
		replayed := wlReplay(t, r, r.log)
		wlSettle(replayed)
		if got := wlSnapOf(replayed); got != want {
			t.Fatalf("seed %d: ReplaySoul is not exact across the Kalpa turn:\n got %s\nwant %s", r.seed, got, want)
		}
	})

	t.Run("Soul of a later Kalpa playing on", func(t *testing.T) {
		var anomalies []string
		for _, e := range c.Events {
			if strings.Contains(strings.ToLower(e.ID+" "+e.When), "kalpa") {
				anomalies = append(anomalies, e.ID)
			}
		}
		if len(anomalies) == 0 {
			t.Fatal("no event's id or condition mentions the Kalpa: there is no former-Kalpa memory Anomaly")
		}
		// A first-Kalpa Life never meets it.
		for _, l := range wlLiveMany(t, c, wlSeeds(8, 3), []string{terr}, []int{1900, 2000}) {
			for _, id := range anomalies {
				if len(l.life.events[id]) > 0 {
					t.Errorf("seed %d: a Life of the first Kalpa met the former-Kalpa event %q", l.seed, id)
				}
			}
		}
		// Souls that crossed the Kalpa play on; some of their Lives meet it.
		met := 0
		runs := wlPresentAtEnd(t, c, []engine.Birth{{Year: to - 2, Territory: terr}}, wlSeeds(24, 104729), false, 24)
		runs = slices.Concat(runs, wlPresentAtEnd(t, c, []engine.Birth{{Year: to - 2}}, wlSeeds(24, 1299709), false, 24))
		for _, r := range runs {
			k0 := wlMustKalpa(t, r.s)
			_, cross := wlEndChoices(t, r, k0)
			if cross == nil {
				continue
			}
			r.s, r.log, r.lives = wlReplay(t, r, cross), cross, map[int]*wlLife{}
			lives := r.s.Lives()
			r.until(t, wlPolicy{}, 40000, func() bool { return r.s.Lives() > lives+2 || r.s.Closed() })
			for n, l := range r.lives {
				if n <= lives {
					continue
				}
				for _, id := range anomalies {
					if len(l.events[id]) > 0 {
						met++
					}
				}
			}
		}
		if met == 0 {
			t.Fatalf("no Life of a later Kalpa met a former-Kalpa memory Anomaly %v (%d Souls crossed and played on)", anomalies, len(runs))
		}
	})
}
