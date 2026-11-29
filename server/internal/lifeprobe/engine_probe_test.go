// Loại đầu vào: chỉ số mở rộng (Wealth/Power/Renown/Heat/Underworld ties), 8 Skill theo GLOSSARY, đổi Pursuit giữa Kiếp, Pursuit không khả dụng theo Birth Standing (nô lệ Mỹ 1855, nông nô Nga 1855, đẳng cấp Ấn Độ), danh sách Figure qua các năm, phản bội của đồng phạm, Heat nguội dần, Renown âm, nhãn rủi ro của lựa chọn, dòng giải thích sau khi gieo, nhật ký Deed trung tính, Legacy sáu trục khi chết, nhịp thẻ quyết định, phát lại cùng seed
//
// Black-box probe for phase 3a (Life systems) through the public engine API. Only Start,
// Advance, Status, Pending, Year and Origin are called directly; every new entry point
// (Pursuit setter, Skills, Figures, Deeds, Legacy, Choose's result) is discovered by its
// exported name on *engine.Life with reflection, so the probe does not guess signatures.
// Values are read from the JSON form of what the engine returns, matched by the GLOSSARY
// terms (key names are compared lower-case with '_' and '-' removed).
package lifeprobe_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

var skillNames = []string{"scholarship", "commerce", "combat", "craft", "persuasion", "deception", "stealth", "spirituality"}

func load(t *testing.T) *content.Bundle {
	t.Helper()
	b, err := content.Load(os.DirFS("../../../content"))
	if err != nil {
		t.Fatalf("committed content must load: %v", err)
	}
	return b
}

// ---------- JSON helpers ----------

func norm(k string) string {
	return strings.NewReplacer("_", "", "-", "").Replace(strings.ToLower(k))
}

func toJSON(t *testing.T, v any) any {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("engine value must marshal to JSON: %v", err)
	}
	var out any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// findNum returns the first numeric value under a key whose normalised name matches.
func findNum(v any, match func(string) bool) (float64, bool) {
	switch x := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if f, ok := x[k].(float64); ok && match(norm(k)) {
				return f, true
			}
		}
		for _, k := range keys {
			if f, ok := findNum(x[k], match); ok {
				return f, true
			}
		}
	case []any:
		for _, e := range x {
			if f, ok := findNum(e, match); ok {
				return f, true
			}
		}
	}
	return 0, false
}

func eq(name string) func(string) bool { return func(k string) bool { return k == name } }

func keysOf(v any, into map[string]bool) {
	switch x := v.(type) {
	case map[string]any:
		for k, e := range x {
			into[norm(k)] = true
			keysOf(e, into)
		}
	case []any:
		for _, e := range x {
			keysOf(e, into)
		}
	}
}

func stringsOf(v any, into *[]string) {
	switch x := v.(type) {
	case string:
		*into = append(*into, x)
	case map[string]any:
		for _, e := range x {
			stringsOf(e, into)
		}
	case []any:
		for _, e := range x {
			stringsOf(e, into)
		}
	}
}

// stringUnder collects string values under keys whose normalised name matches.
func stringUnder(v any, match func(string) bool, into *[]string) {
	switch x := v.(type) {
	case map[string]any:
		for k, e := range x {
			if s, ok := e.(string); ok && match(norm(k)) {
				*into = append(*into, s)
			}
			stringUnder(e, match, into)
		}
	case []any:
		for _, e := range x {
			stringUnder(e, match, into)
		}
	}
}

// ---------- reflection over the public *engine.Life API ----------

var errType = reflect.TypeFor[error]()

func methods(l *engine.Life, re *regexp.Regexp) []reflect.Method {
	var out []reflect.Method
	tp := reflect.TypeOf(l)
	for i := 0; i < tp.NumMethod(); i++ {
		if m := tp.Method(i); re.MatchString(m.Name) {
			out = append(out, m)
		}
	}
	return out
}

func methodNames(l *engine.Life) string {
	var n []string
	tp := reflect.TypeOf(l)
	for i := 0; i < tp.NumMethod(); i++ {
		n = append(n, tp.Method(i).Name)
	}
	return strings.Join(n, ", ")
}

// getter finds a no-argument method matching re and returns its JSON form (nil if absent).
func getter(t *testing.T, l *engine.Life, re *regexp.Regexp) (any, bool) {
	t.Helper()
	for _, m := range methods(l, re) {
		if m.Type.NumIn() != 1 || m.Type.NumOut() == 0 {
			continue
		}
		out := reflect.ValueOf(l).Method(m.Index).Call(nil)
		if out[0].Kind() == reflect.Pointer && out[0].IsNil() {
			return nil, true
		}
		return toJSON(t, out[0].Interface()), true
	}
	return nil, false
}

// split separates the results of a call into the non-error values and the error.
func split(out []reflect.Value) ([]any, error) {
	var vals []any
	var err error
	for _, v := range out {
		if v.Type().Implements(errType) && v.Type().Kind() == reflect.Interface {
			if !v.IsNil() {
				err = v.Interface().(error)
			}
			continue
		}
		vals = append(vals, v.Interface())
	}
	return vals, err
}

func choose(t *testing.T, l *engine.Life, id string) any {
	t.Helper()
	m := reflect.ValueOf(l).MethodByName("Choose")
	if !m.IsValid() {
		t.Fatalf("*engine.Life has no Choose method (methods: %s)", methodNames(l))
	}
	vals, err := split(m.Call([]reflect.Value{reflect.ValueOf(id).Convert(m.Type().In(0))}))
	if err != nil {
		t.Fatalf("Choose(%q): %v", id, err)
	}
	return toJSON(t, vals)
}

var pursuitSetterRe = regexp.MustCompile(`(?i)^(set|change|choose|pick|select|switch|follow)?pursuits?$|^(Set|Change|Choose|Pick|Select|Switch|Follow)\w*Pursuit`)

// setPursuit calls the engine's Pursuit setter: string-kind parameters receive the main and
// secondary Pursuit ids (secondary empty), integer parameters the current year.
func setPursuit(t *testing.T, l *engine.Life, main string) error {
	t.Helper()
	for _, m := range methods(l, pursuitSetterRe) {
		ft := m.Type
		if ft.NumIn() < 2 || ft.NumOut() == 0 || !ft.Out(ft.NumOut()-1).Implements(errType) {
			continue
		}
		args := []reflect.Value{}
		strs := []string{main, ""}
		ok := true
		for i := 1; i < ft.NumIn(); i++ {
			in := ft.In(i)
			switch in.Kind() {
			case reflect.String:
				s := ""
				if len(strs) > 0 {
					s, strs = strs[0], strs[1:]
				}
				args = append(args, reflect.ValueOf(s).Convert(in))
			case reflect.Int, reflect.Int32, reflect.Int64:
				args = append(args, reflect.ValueOf(l.Year()).Convert(in))
			default:
				ok = false
			}
		}
		if !ok {
			continue
		}
		_, err := split(reflect.ValueOf(l).Method(m.Index).Call(args))
		return err
	}
	return fmt.Errorf("%w (methods: %s)", errNoSetter, methodNames(l))
}

var errNoSetter = errors.New("no Pursuit setter found on *engine.Life taking string ids and returning an error")

// pursuitIDs lists the Pursuit ids of the content bundle (an exported field named *Pursuit*);
// nil when the bundle has none (the Pursuit subtests then fail, the others still run).
func pursuitIDs(c *content.Bundle) []string {
	v := reflect.ValueOf(c).Elem()
	for i := 0; i < v.NumField(); i++ {
		f := v.Type().Field(i)
		if !f.IsExported() || !strings.Contains(strings.ToLower(f.Name), "pursuit") {
			continue
		}
		fv := v.Field(i)
		var ids []string
		switch fv.Kind() {
		case reflect.Map:
			for _, k := range fv.MapKeys() {
				if k.Kind() == reflect.String {
					ids = append(ids, k.String())
				}
			}
		case reflect.Slice:
			for j := 0; j < fv.Len(); j++ {
				e := reflect.Indirect(fv.Index(j))
				if e.Kind() == reflect.Struct {
					if id := e.FieldByName("ID"); id.IsValid() && id.Kind() == reflect.String {
						ids = append(ids, id.String())
					}
				}
			}
		}
		sort.Strings(ids)
		if len(ids) > 0 {
			return ids
		}
	}
	return nil
}

// ---------- playing a Life ----------

func yearsJSON(t *testing.T, years any) []any {
	t.Helper()
	list, _ := toJSON(t, years).([]any)
	return list
}

type stop struct {
	year    int
	figures any
}

type run struct {
	origin   engine.Origin
	years    []any // JSON of each simulated year, in order
	cards    []any // JSON of each pending decision card
	outcomes []any // JSON of each Choose result
	stops    []stop
	ageDead  int
	life     *engine.Life
}

var figuresRe = regexp.MustCompile(`^(Figures|Roster)$|Figures$`)

// reach starts a Life and plays (first option of every card) until the first card at age
// >= minAge has been chosen; it returns the Life ready for the next Advance, or nil if the
// Life died before.
func reach(t *testing.T, c *content.Bundle, seed uint64, b engine.Birth, minAge int, r *run) *engine.Life {
	t.Helper()
	l, err := engine.Start(c, seed, b)
	if err != nil {
		t.Fatal(err)
	}
	if r != nil {
		r.origin = l.Origin()
	}
	for {
		years := l.Advance()
		if r != nil {
			r.years = append(r.years, yearsJSON(t, years)...)
		}
		if l.Status() == engine.Dead {
			return nil
		}
		d := l.Pending()
		if d == nil || len(d.Choices) == 0 {
			t.Fatalf("Advance stopped without death or a decision card")
		}
		age := l.Age()
		if r != nil {
			r.cards = append(r.cards, toJSON(t, d))
		}
		out := choose(t, l, d.Choices[0].ID)
		if r != nil {
			r.outcomes = append(r.outcomes, out)
		}
		if age >= minAge {
			return l
		}
	}
}

// finish plays the rest of a Life to death, first option of every card.
func finish(t *testing.T, l *engine.Life, r *run) {
	t.Helper()
	r.life = l
	for i := 0; i < 1000; i++ {
		years := l.Advance()
		r.years = append(r.years, yearsJSON(t, years)...)
		if f, ok := getter(t, l, figuresRe); ok {
			r.stops = append(r.stops, stop{year: l.Year(), figures: f})
		}
		if l.Status() == engine.Dead {
			r.ageDead = l.Age()
			return
		}
		d := l.Pending()
		if d == nil || len(d.Choices) == 0 {
			t.Fatalf("Advance stopped without death or a decision card")
		}
		r.cards = append(r.cards, toJSON(t, d))
		r.outcomes = append(r.outcomes, choose(t, l, d.Choices[0].ID))
	}
	t.Fatal("Life did not end after 1000 stretches")
}

func statOf(y any, name func(string) bool) (float64, bool) {
	m, _ := y.(map[string]any)
	for k, v := range m {
		if norm(k) == "stats" {
			return findNum(v, name)
		}
	}
	return findNum(y, name)
}

func isUnderworld(k string) bool { return strings.Contains(k, "underworld") }

// population plays many full Lives: for each seed, the Life without a Pursuit change and one
// Life per Pursuit accepted at the first card from age 12 on.
type population struct {
	runs []*run
}

func simulate(t *testing.T, c *content.Bundle, ids []string, seeds int) population {
	t.Helper()
	births := []engine.Birth{{Year: 1900, Territory: "uk"}, {Year: 1955, Territory: "usa"}, {Year: 1990, Territory: "vietnam_south"}, {Year: 1880, Territory: "china"}}
	// Each seed plays on its own goroutine (parallel subtests; the group returns once all are done); the runs are
	// then joined in seed order, so the population is the same as a serial pass.
	bySeed := make([][]*run, seeds+1)
	t.Run("population", func(t *testing.T) {
		for s := 1; s <= seeds; s++ {
			t.Run(fmt.Sprintf("seed-%d", s), func(t *testing.T) {
				t.Parallel()
				b := births[s%len(births)]
				for _, id := range append([]string{""}, ids...) {
					r := &run{}
					l := reach(t, c, uint64(s), b, 12, r)
					if l == nil {
						break // died young: the same for every Pursuit
					}
					if id != "" {
						if err := setPursuit(t, l, id); errors.Is(err, errNoSetter) {
							break
						} else if err != nil {
							continue
						}
					}
					finish(t, l, r)
					bySeed[s] = append(bySeed[s], r)
				}
			})
		}
	})
	var p population
	for _, runs := range bySeed {
		p.runs = append(p.runs, runs...)
	}
	return p
}

// ---------- the probe ----------

func TestLifeSystemsProbe(t *testing.T) {
	c := load(t)
	ids := pursuitIDs(c)
	needPursuits := func(t *testing.T) {
		if len(ids) < 2 {
			t.Fatalf("content.Bundle must expose at least 2 Pursuits (an exported field like Pursuits with ids) to exercise switching, got %v", ids)
		}
		l, err := engine.Start(c, 1, engine.Birth{Year: 1960, Territory: "uk"})
		if err != nil {
			t.Fatal(err)
		}
		if err := setPursuit(t, l, ids[0]); errors.Is(err, errNoSetter) {
			t.Fatal(err)
		}
	}
	pop := simulate(t, c, ids, 55)
	if len(pop.runs) < 20 {
		t.Fatalf("too few Lives reached adulthood to probe: %d", len(pop.runs))
	}

	t.Run("chỉ số mở rộng (Wealth/Power/Renown/Heat/Underworld ties)", func(t *testing.T) {
		y := pop.runs[0].years[len(pop.runs[0].years)-1]
		for _, s := range []string{"wealth", "power", "renown", "heat"} {
			if _, ok := statOf(y, eq(s)); !ok {
				t.Errorf("a simulated year must carry the %s stat: %v", s, y)
			}
		}
		if _, ok := statOf(y, isUnderworld); !ok {
			t.Errorf("a simulated year must carry Underworld ties: %v", y)
		}
	})

	t.Run("8 Skill theo GLOSSARY", func(t *testing.T) {
		r := pop.runs[0]
		src, ok := getter(t, r.life, regexp.MustCompile(`Skills?$`))
		if !ok {
			src = r.years[len(r.years)-1]
		}
		for _, s := range skillNames {
			if _, ok := findNum(src, eq(s)); !ok {
				t.Errorf("Skill %s (0–100) not exposed by the engine (Skills() or the year): %v", s, src)
			}
		}
	})

	t.Run("Renown âm", func(t *testing.T) {
		for _, r := range pop.runs {
			for _, y := range r.years {
				if v, ok := statOf(y, eq("renown")); ok && v < 0 {
					return
				}
			}
		}
		t.Errorf("Renown never went negative (notoriety) in %d sample Lives across all Pursuits", len(pop.runs))
	})

	t.Run("Heat nguội dần", func(t *testing.T) {
		for _, r := range pop.runs {
			for i := 1; i < len(r.years); i++ {
				prev, ok1 := statOf(r.years[i-1], eq("heat"))
				cur, ok2 := statOf(r.years[i], eq("heat"))
				m, _ := r.years[i].(map[string]any)
				// Quiet: no decision and no line that moves Heat (Moments and Figure lines do not count:
				// demanding a year with no line at all made the check hang on which seeds happen to have one).
				quiet := m["decision"] == nil
				ents, _ := m["entries"].([]any)
				for _, e := range ents {
					em, _ := e.(map[string]any)
					effs, _ := em["effects"].([]any)
					for _, ef := range effs {
						if efm, _ := ef.(map[string]any); efm["stat"] == "heat" {
							quiet = false
						}
					}
				}
				if ok1 && ok2 && quiet && cur < prev {
					return
				}
			}
		}
		t.Errorf("Heat never cooled in a year without events in %d sample Lives", len(pop.runs))
	})

	t.Run("đổi Pursuit giữa Kiếp", func(t *testing.T) {
		needPursuits(t)
		// Same seed, same birth, same choices up to the switch: different Pursuits must grow
		// different Skills/stats and open different events.
		growth := map[string]map[string]float64{}
		events := map[string]map[string]bool{}
		accepted := 0
		for s := uint64(1); s <= 30; s++ {
			for _, id := range ids {
				l := reach(t, c, s, engine.Birth{Year: 1960, Territory: "uk"}, 14, nil)
				if l == nil {
					break
				}
				before, _ := getter(t, l, regexp.MustCompile(`Skills?$`))
				if setPursuit(t, l, id) != nil {
					continue
				}
				accepted++
				r := &run{}
				for k := 0; k < 3 && l.Status() != engine.Dead; k++ { // a few stretches after the switch
					r.years = append(r.years, yearsJSON(t, l.Advance())...)
					if d := l.Pending(); d != nil {
						choose(t, l, d.Choices[0].ID)
					}
				}
				after, _ := getter(t, l, regexp.MustCompile(`Skills?$`))
				if growth[id] == nil {
					growth[id], events[id] = map[string]float64{}, map[string]bool{}
				}
				for _, sk := range skillNames {
					a, _ := findNum(after, eq(sk))
					b, _ := findNum(before, eq(sk))
					growth[id][sk] += a - b
				}
				for _, y := range r.years {
					var evs []string
					stringUnder(y, func(k string) bool { return k == "eventid" }, &evs)
					for _, e := range evs {
						events[id][e] = true
					}
				}
			}
		}
		if len(growth) < 2 {
			t.Fatalf("fewer than 2 Pursuits accepted for a free UK teenager (accepted %d calls; Pursuits %v)", accepted, ids)
		}
		skillDiff, eventDiff := false, false
		for a := range growth {
			for b := range growth {
				if a == b {
					continue
				}
				for _, sk := range skillNames {
					if growth[a][sk]-growth[b][sk] >= 9 { // summed over 30 seeds: ≥ 0.3 points per Life
						skillDiff = true
					}
				}
				for e := range events[a] {
					if !events[b][e] {
						eventDiff = true
					}
				}
			}
		}
		if !skillDiff {
			t.Errorf("switching Pursuit does not change which Skills grow: %v", growth)
		}
		if !eventDiff {
			t.Errorf("switching Pursuit does not change which events can fire")
		}
	})

	t.Run("Pursuit không khả dụng theo Birth Standing", func(t *testing.T) {
		needPursuits(t)
		// Same Territory–year, Lives at the same age: one born free, one born into a low
		// Standing. Some Pursuit must be accepted for the first and rejected for the second.
		type cand struct {
			b        engine.Birth
			standing string
		}
		for _, cs := range []cand{
			{engine.Birth{Year: 1850, Territory: "usa"}, "slave"},
			{engine.Birth{Year: 1850, Territory: "russia"}, "serf"},
			{engine.Birth{Year: 1900, Territory: "india"}, "caste"},
		} {
			acceptedBy := map[string]map[string]bool{}
			for s := uint64(1); s <= 3000 && len(acceptedBy) < 2; s++ {
				l0, err := engine.Start(c, s, cs.b)
				if err != nil {
					t.Fatal(err)
				}
				st := l0.Origin().Standing
				group := "free"
				if st == cs.standing {
					group = "low"
				} else if st != "free" {
					continue
				}
				if acceptedBy[group] != nil {
					continue
				}
				if reach(t, c, s, cs.b, 16, nil) == nil {
					continue
				}
				acceptedBy[group] = map[string]bool{}
				for _, id := range ids {
					l := reach(t, c, s, cs.b, 16, nil)
					if setPursuit(t, l, id) == nil {
						acceptedBy[group][id] = true
					}
				}
			}
			for id := range acceptedBy["free"] {
				if acceptedBy["low"] != nil && !acceptedBy["low"][id] {
					return // rejected by Standing alone
				}
			}
		}
		t.Errorf("no Pursuit is rejected for a slave/serf/low-caste teenager while accepted for a free one of the same Territory–year")
	})

	t.Run("danh sách Figure qua các năm", func(t *testing.T) {
		if _, ok := getter(t, pop.runs[0].life, figuresRe); !ok {
			t.Fatalf("*engine.Life exposes no Figures roster (methods: %s)", methodNames(pop.runs[0].life))
		}
		idOf := func(f map[string]any) string {
			for _, k := range []string{"id", "ID", "name", "Name"} {
				if v, ok := f[k]; ok {
					return fmt.Sprint(v)
				}
			}
			return ""
		}
		isDead := func(f map[string]any) bool {
			for k, v := range f {
				switch norm(k) {
				case "alive":
					return v == false
				case "dead":
					return v == true
				}
			}
			return false
		}
		maxN, aged, died, born, loyal := 0, false, false, false, false
		roles := map[string]bool{}
		for _, r := range pop.runs {
			seen := map[string]map[string]any{}
			var seenYear int
			for si, st := range r.stops {
				list, _ := st.figures.([]any)
				maxN = max(maxN, len(list))
				cur := map[string]map[string]any{}
				for _, e := range list {
					f, _ := e.(map[string]any)
					if f == nil {
						continue
					}
					var strs []string
					stringsOf(f, &strs)
					for _, s := range strs {
						roles[strings.ToLower(s)] = true
					}
					id := idOf(f)
					cur[id] = f
					old, had := seen[id]
					if si > 0 && !had {
						born = true
					}
					if !had {
						continue
					}
					if isDead(f) && !isDead(old) {
						died = true
					}
					a1, ok1 := findNum(old, eq("age"))
					a2, ok2 := findNum(f, eq("age"))
					if ok1 && ok2 && !isDead(f) && st.year > seenYear && a2-a1 >= float64(st.year-seenYear)-1 && a2 > a1 {
						aged = true
					}
					l1, ok1 := findNum(old, eq("loyalty"))
					l2, ok2 := findNum(f, eq("loyalty"))
					if ok1 && ok2 && l1 != l2 {
						loyal = true
					}
				}
				seen, seenYear = cur, st.year
			}
		}
		if maxN < 4 || maxN > 30 {
			t.Errorf("roster size %d; expected a persistent roster of about 20 Figures (4–30)", maxN)
		}
		for what, ok := range map[string]bool{"age across years": aged, "a death": died, "a new Figure (birth of a child)": born, "a loyalty change": loyal} {
			if !ok {
				t.Errorf("Figures never showed %s in %d sample Lives", what, len(pop.runs))
			}
		}
		var all []string
		for r := range roles {
			all = append(all, r)
		}
		joined := strings.Join(all, "|")
		for _, want := range []string{"parent|father|mother", "spouse|wife|husband", "child|son|daughter", "friend", "enemy|rival", "accomplice", "patron"} {
			if !regexp.MustCompile(want).MatchString(joined) {
				t.Errorf("no Figure of kind %q appeared in the sample Lives", want)
			}
		}
	})

	t.Run("phản bội của đồng phạm", func(t *testing.T) {
		betrayRe := regexp.MustCompile(`(?i)betray|phản bội|tố giác|khai ra`)
		for _, r := range pop.runs {
			for i := 1; i < len(r.years); i++ {
				raw, _ := json.Marshal(r.years[i])
				if !betrayRe.Match(raw) {
					continue
				}
				prev, ok1 := statOf(r.years[i-1], eq("heat"))
				cur, ok2 := statOf(r.years[i], eq("heat"))
				if ok1 && ok2 && cur > prev {
					return
				}
			}
		}
		t.Errorf("no accomplice betrayal that raises Heat occurred in %d sample Lives", len(pop.runs))
	})

	t.Run("nhãn rủi ro của lựa chọn", func(t *testing.T) {
		labels := map[string]bool{"low": true, "medium": true, "high": true, "reckless": true}
		seen := map[string]bool{}
		n := 0
		for _, r := range pop.runs {
			for _, card := range r.cards {
				m, _ := card.(map[string]any)
				chs, _ := m["choices"].([]any)
				for _, ch := range chs {
					n++
					var strs []string
					stringsOf(ch, &strs)
					found := ""
					for _, s := range strs {
						if labels[strings.ToLower(s)] {
							found = strings.ToLower(s)
						}
					}
					if found == "" {
						t.Fatalf("choice without a qualitative risk label (low/medium/high/reckless): %v", ch)
					}
					seen[found] = true
				}
			}
		}
		if n == 0 {
			t.Fatal("no decision cards seen")
		}
		if len(seen) < 2 {
			t.Errorf("risk labels never vary across %d choices: %v", n, seen)
		}
	})

	// A rolled outcome says why in one line; an outcome that was the only one possible was no roll and says nothing.
	t.Run("dòng giải thích sau khi gieo", func(t *testing.T) {
		n, explained := 0, 0
		for _, r := range pop.runs {
			for _, out := range r.outcomes {
				n++
				var ex []string
				stringUnder(out, func(k string) bool {
					return strings.Contains(k, "explan") || strings.Contains(k, "reason") || k == "why"
				}, &ex)
				for _, s := range ex {
					if strings.Contains(s, "\n") {
						t.Fatalf("an explanation must be one line: %v", out)
					}
					if strings.TrimSpace(s) != "" {
						explained++
						break
					}
				}
			}
		}
		if n == 0 || explained == 0 {
			t.Fatalf("no rolled outcome explained (%d outcomes, %d explained)", n, explained)
		}
	})

	t.Run("nhật ký Deed trung tính", func(t *testing.T) {
		moral := map[string]bool{"good": true, "evil": true, "moral": true, "morality": true, "karma": true, "sin": true, "virtue": true, "alignment": true, "goodness": true, "isgood": true, "isevil": true}
		total := 0
		for _, r := range pop.runs {
			d, ok := getter(t, r.life, regexp.MustCompile(`Deeds?$`))
			if !ok {
				t.Fatalf("*engine.Life exposes no Deed log (methods: %s)", methodNames(r.life))
			}
			list, _ := d.([]any)
			total += len(list)
			keys := map[string]bool{}
			keysOf(d, keys)
			for k := range keys {
				if moral[k] {
					t.Fatalf("Deeds carry a moral label %q: %v", k, d)
				}
			}
			var strs []string
			stringsOf(d, &strs)
			for _, s := range strs {
				if moral[strings.ToLower(s)] || strings.EqualFold(s, "bad") {
					t.Fatalf("Deeds carry a moral value %q", s)
				}
			}
		}
		if total == 0 {
			t.Errorf("no Deed recorded in %d sample Lives with choices", len(pop.runs))
		}
	})

	t.Run("Legacy sáu trục khi chết", func(t *testing.T) {
		type pt struct{ renown, mark float64 }
		var pts []pt
		for _, r := range pop.runs {
			lg, ok := getter(t, r.life, regexp.MustCompile(`Legacy$`))
			if !ok {
				t.Fatalf("*engine.Life exposes no Legacy (methods: %s)", methodNames(r.life))
			}
			keys := map[string]bool{}
			keysOf(lg, keys)
			for _, axis := range []string{"wealth", "power", "longevity", "happiness", "lineage"} {
				if !keys[axis] {
					t.Fatalf("Legacy at death lacks the %s axis: %v", axis, lg)
				}
			}
			markKey := false
			for k := range keys {
				if strings.Contains(k, "mark") || strings.Contains(k, "histor") {
					markKey = true
				}
				if k == "score" || k == "total" || k == "points" {
					t.Fatalf("Legacy must never be reduced to a single score, found %q", k)
				}
			}
			if !markKey {
				t.Fatalf("Legacy at death lacks the historical mark axis: %v", lg)
			}
			rn, ok1 := statOf(r.years[len(r.years)-1], eq("renown"))
			mk, ok2 := findNum(lg, func(k string) bool { return strings.Contains(k, "mark") || strings.Contains(k, "histor") })
			if ok1 && ok2 {
				pts = append(pts, pt{rn, mk})
			}
		}
		// Infamy counts toward historical mark like fame: notorious Lives do not score a lower
		// mark than Lives with no Renown at all.
		var neg, zero []float64
		for _, p := range pts {
			switch {
			case p.renown <= -10:
				neg = append(neg, p.mark)
			case p.renown >= -2 && p.renown <= 2:
				zero = append(zero, p.mark)
			}
		}
		mean := func(x []float64) float64 {
			s := 0.0
			for _, v := range x {
				s += v
			}
			return s / float64(len(x))
		}
		if len(neg) > 0 && len(zero) > 0 && mean(neg) <= mean(zero) {
			t.Errorf("infamy does not count toward historical mark: mean mark %.1f with Renown ≤ -10 vs %.1f with Renown ≈ 0", mean(neg), mean(zero))
		}
	})

	t.Run("nhịp thẻ quyết định", func(t *testing.T) {
		years, cards := 0, 0
		for _, r := range pop.runs {
			if r.ageDead >= 40 {
				years += r.ageDead
				cards += len(r.cards)
			}
		}
		if cards == 0 {
			t.Fatal("no Life lived to 40 with decision cards")
		}
		// Design: one card every 2–3 years on average; wide band to stay stable.
		if per := float64(years) / float64(cards); per < 1.5 || per > 5 {
			t.Errorf("one decision card every %.1f years on average; want about 2–3", per)
		}
	})

	t.Run("phát lại cùng seed", func(t *testing.T) {
		// Same seed + same birth + same choices + same Pursuit change → same Figures, Deeds,
		// Legacy and years.
		b := engine.Birth{Year: 1920, Territory: "usa"}
		seed := uint64(11)
		for reach(t, c, seed, b, 14, nil) == nil {
			seed++
		}
		snap := func() string {
			l := reach(t, c, seed, b, 14, nil)
			if len(ids) > 0 {
				_ = setPursuit(t, l, ids[len(ids)-1])
			}
			r := &run{}
			finish(t, l, r)
			f, _ := getter(t, l, figuresRe)
			d, _ := getter(t, l, regexp.MustCompile(`Deeds?$`))
			lg, _ := getter(t, l, regexp.MustCompile(`Legacy$`))
			raw, _ := json.Marshal([]any{r.years, r.stops, f, d, lg})
			return string(raw)
		}
		if a, b := snap(), snap(); a != b {
			t.Errorf("two plays with the same seed, choices and Pursuit change differ")
		}
	})
}
