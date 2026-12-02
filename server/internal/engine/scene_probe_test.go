// Loại đầu vào: Life year in each of the 17 Territories, Life across eras (1860 vs 2020), years across one Life (clock/season/weather), roster Figures with their age, Life with a changed Pursuit (props), Life year with a war event (overlay), Life decision card, untagged content card, content card with a scene tag, Afterlife year in a Realm, Afterlife year by Role rank, Afterlife year in a second Realm, stage scene decision (Judgment), Afterlife decision card, mortal crossing card, same seed played twice

package engine_test

// Black-box probe of the scene descriptors of phase 8a. It goes only through the public engine API
// (Start / StartSoul / Advance / Pending / Choose / SetPursuit) and content.Load. The descriptor's Go
// type and field names are not assumed: a Year or a Decision is marshalled to JSON, and its scene
// descriptor is the object-valued field whose name contains "scene". Its contents are compared as sets
// of tokens (keys with a set value, and string values), never by expected field names, except that a
// Figure in the scene is an object with a "role" and an "age".

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

const spContent = "../../../content"

var spTerritories = []string{
	"vietnam_north", "vietnam_north_central", "vietnam_south_central", "vietnam_south",
	"china", "india", "russia", "uk", "usa", "france", "japan", "korea_north", "korea_south", "indonesia", "norway",
	"germany_east", "germany_west",
}

// spScene returns the scene descriptor of a Year or a Decision as decoded JSON (nil if there is none).
func spScene(t *testing.T, v any) map[string]any {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if !strings.Contains(strings.ToLower(k), "scene") {
			continue
		}
		if obj, ok := m[k].(map[string]any); ok && len(obj) > 0 {
			return obj
		}
	}
	return nil
}

// spTokens lists what a descriptor says: every key whose value is set (non-empty string, true,
// non-zero number, non-empty list or object) and every string value.
func spTokens(v any) map[string]bool {
	out := map[string]bool{}
	var walk func(key string, v any)
	walk = func(key string, v any) {
		set := false
		switch x := v.(type) {
		case map[string]any:
			set = len(x) > 0
			for k, e := range x {
				walk(k, e)
			}
		case []any:
			set = len(x) > 0
			for _, e := range x {
				walk(key, e)
			}
		case string:
			set = x != ""
			if set {
				out["="+x] = true
			}
		case bool:
			set = x
		case float64:
			set = x != 0
		}
		if set && key != "" {
			out["key:"+key] = true
		}
	}
	walk("", v)
	return out
}

// spStrings lists the string values of a descriptor outside lists (its scalar setting, not Figures or props).
func spStrings(v any) map[string]bool {
	out := map[string]bool{}
	var walk func(v any)
	walk = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			for _, e := range x {
				walk(e)
			}
		case string:
			if x != "" {
				out[x] = true
			}
		}
	}
	walk(v)
	return out
}

type spFig struct {
	Role string
	Age  int
}

// spFigures finds the Figures a descriptor shows: objects carrying a "role" string and an "age" number.
func spFigures(v any) []spFig {
	var out []spFig
	var walk func(v any)
	walk = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			role, okR := x["role"].(string)
			age, okA := x["age"].(float64)
			if okR && okA {
				out = append(out, spFig{role, int(age)})
			}
			for _, e := range x {
				walk(e)
			}
		case []any:
			for _, e := range x {
				walk(e)
			}
		}
	}
	walk(v)
	return out
}

func spUnion(sets ...map[string]bool) map[string]bool {
	out := map[string]bool{}
	for _, s := range sets {
		for k := range s {
			out[k] = true
		}
	}
	return out
}

func spSorted(s map[string]bool) []string {
	out := make([]string, 0, len(s))
	for k := range s {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// spMarker returns a token present in every descriptor of `in` and in no descriptor of `out` ("" if none).
func spMarker(in, out []map[string]bool) string {
	if len(in) == 0 {
		return ""
	}
	others := spUnion(out...)
	for _, tok := range spSorted(in[0]) {
		if others[tok] {
			continue
		}
		all := true
		for _, s := range in[1:] {
			if !s[tok] {
				all = false
				break
			}
		}
		if all {
			return tok
		}
	}
	return ""
}

type spYear struct {
	y      engine.Year
	scene  map[string]any
	roster []engine.Figure // the roster snapshot carried by this Year (nil if it carried none)
}

type spCard struct {
	d     engine.Decision
	scene map[string]any
}

type spLifeRun struct {
	years []spYear
	cards []spCard
}

// spPlayLife plays a Life through the public API, taking the first option of every card. From the first
// card at age >= 16 it sets the main Pursuit to `pursuit` ("" = never).
func spPlayLife(t *testing.T, c *content.Bundle, seed uint64, b engine.Birth, pursuit string) spLifeRun {
	t.Helper()
	l, err := engine.Start(c, seed, b)
	if err != nil {
		t.Fatalf("Start(%d, %+v): %v", seed, b, err)
	}
	var r spLifeRun
	switched := pursuit == ""
	for range 2000 {
		for _, y := range l.Advance() {
			r.years = append(r.years, spYear{y: y, scene: spScene(t, y), roster: y.Figures})
		}
		if l.Status() == engine.Dead {
			return r
		}
		d := l.Pending()
		if d == nil {
			return r // ended some other way (the End of the Three Worlds)
		}
		r.cards = append(r.cards, spCard{d: *d, scene: spScene(t, d)})
		if !switched && l.Age() >= 16 {
			switched = true
			if err := l.SetPursuit(l.Year(), pursuit, ""); err != nil {
				t.Fatalf("SetPursuit %s: %v", pursuit, err)
			}
		}
		if _, err := l.Choose(d.Choices[0].ID); err != nil {
			t.Fatal(err)
		}
	}
	t.Fatalf("seed %d %+v: the Life did not end", seed, b)
	return r
}

func spRequireScenes(t *testing.T, label string, r spLifeRun) {
	t.Helper()
	if len(r.years) == 0 {
		t.Fatalf("%s: no years", label)
	}
	for _, y := range r.years {
		if y.scene == nil {
			t.Fatalf("%s: year %d (age %d) carries no scene descriptor", label, y.y.Year, y.y.Age)
		}
	}
	for _, c := range r.cards {
		if c.scene == nil {
			t.Fatalf("%s: decision card %q carries no scene descriptor", label, c.d.EventID)
		}
	}
}

func spLoad(t *testing.T, dir string) *content.Bundle {
	t.Helper()
	b, err := content.Load(os.DirFS(dir))
	if err != nil {
		t.Fatalf("content in %s must load: %v", dir, err)
	}
	return b
}

// spEditEvents copies content/ into a temporary directory and rewrites every content/events/*.yml.
func spEditEvents(t *testing.T, edit func(string) string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(spContent)); err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(filepath.Join(dir, "events", "*.yml"))
	for _, p := range files {
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(edit(strings.ReplaceAll(string(raw), "\r\n", "\n"))), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

var spEventStart = regexp.MustCompile(`(?m)^- id: ([a-z0-9_]+)[ \t]*$`)

// spUntag removes the event-level scene tags (flow or block list) from an events file.
func spUntag(s string) string {
	var out []string
	skipping := false
	for _, line := range strings.Split(s, "\n") {
		if skipping && strings.HasPrefix(line, "    ") && strings.HasPrefix(strings.TrimSpace(line), "- ") {
			continue
		}
		skipping = false
		if strings.HasPrefix(line, "  scene:") {
			skipping = strings.TrimSpace(strings.TrimPrefix(line, "  scene:")) == ""
			continue
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

// spTag gives every event of an events file the scene tag `tag` (after removing the tags it had).
func spTag(tag string) func(string) string {
	return func(s string) string {
		return spEventStart.ReplaceAllString(spUntag(s), "- id: $1\n  scene: ["+tag+"]")
	}
}

// Candidate scene tags, from the vocabulary examples of docs/game-design.md (Scenes and graphics).
var spTagCandidates = []string{"market", "night", "fire", "war", "flood", "famine"}

// Soul path: seed 5, born 1900 in the UK, is judged into the shadows and takes up the sample Role
// (role_test.go); merit earned in the shadows promotes the ghost to clerk and opens a quest whose second
// step is a mortal crossing.
type spSoulRun struct {
	life       []map[string]any // scene of every Life year
	after      []map[string]any // scene of every Afterlife year (shadows)
	afterRank  map[string][]map[string]any
	torment    []map[string]any // Afterlife years in the Realm of torment, after the crossing
	cards      []spCard         // every decision (Life cards, Judgment, Afterlife cards)
	crossing   *spCard
	judgment   *spCard
	afterCards []spCard
}

func spPick(p *engine.Decision) string {
	switch p.EventID {
	case "atheism_doubt":
		return "hold"
	case "atheism_confirm":
		return "retreat"
	}
	if strings.HasPrefix(p.EventID, "offer:") { // stay: the Soul is led on by Sentences only
		return engine.OfferDecline
	}
	return p.Choices[0].ID
}

func spPlaySoul(t *testing.T) spSoulRun {
	t.Helper()
	c := loadSandbox(t)
	s, err := engine.StartSoul(c, 5, engine.Birth{Year: 1900, Territory: "uk"})
	if err != nil {
		t.Fatal(err)
	}
	r := spSoulRun{afterRank: map[string][]map[string]any{}}
	rank := func() string {
		if a := s.Afterlife(); a != nil && a.Role() != nil {
			return a.Role().Rank
		}
		return ""
	}
	setPursuit := func(id string) {
		if err := s.SetPursuit(s.Afterlife().Year(), id, ""); err != nil {
			t.Fatalf("SetPursuit %s: %v", id, err)
		}
	}
	answer := func(p *engine.Decision) {
		if _, err := s.Choose(spPick(p)); err != nil {
			t.Fatalf("Choose in stage %s: %v", s.Stage(), err)
		}
	}
	for range 5000 {
		stage := s.Stage()
		if stage == engine.StageAfterlife && r.after == nil && s.Afterlife().Year() == 0 {
			setPursuit("shadow_wander")
		}
		before := rank()
		ys := s.Advance()
		after := rank()
		for _, y := range ys {
			sc := spScene(t, y)
			if sc == nil {
				t.Fatalf("stage %s: year %d carries no scene descriptor", stage, y.Year)
			}
			switch stage {
			case engine.StageLife:
				r.life = append(r.life, sc)
			case engine.StageAfterlife:
				r.after = append(r.after, sc)
				if before == after && before != "" {
					r.afterRank[before] = append(r.afterRank[before], sc)
				}
			}
		}
		p := s.Pending()
		if p == nil {
			if s.Stage() != engine.StageAfterlife {
				t.Fatalf("stopped in stage %s without a decision", s.Stage())
			}
			continue
		}
		card := spCard{d: *p, scene: spScene(t, p)}
		r.cards = append(r.cards, card)
		switch {
		case p.EventID == "judgment":
			r.judgment = &card
		case strings.HasPrefix(p.EventID, "crossing:"):
			r.crossing = &card
		case s.Stage() == engine.StageAfterlife:
			r.afterCards = append(r.afterCards, card)
		}
		if r.crossing != nil {
			break
		}
		answer(p)
		if s.Stage() == engine.StageGate || s.Stage() == engine.StageImprint {
			t.Fatalf("the Soul left the Afterlife (stage %s) before its crossing", s.Stage())
		}
	}
	if r.crossing == nil {
		t.Fatal("the Soul never reached its mortal crossing")
	}
	// Answer the crossing, then go down to the Realm of torment and live a few of its years.
	answer(&r.crossing.d)
	for p := s.Pending(); p != nil; p = s.Pending() {
		answer(p)
	}
	if realm := s.Afterlife().Realm(); realm.ID != "shadow" {
		t.Fatalf("the Soul should still be in the shadow after its crossing, got %s", realm.ID)
	}
	setPursuit("shadow_sink") // merit drains until the Sentence takes the Soul down to torment
	for range 20 {
		if s.Stage() != engine.StageAfterlife || len(r.torment) >= 6 {
			break
		}
		for _, y := range s.Advance() {
			if y.RealmID == "torment" {
				r.torment = append(r.torment, spScene(t, y))
			}
		}
		for p := s.Pending(); p != nil && s.Stage() == engine.StageAfterlife; p = s.Pending() {
			answer(p)
		}
	}
	if len(r.torment) == 0 {
		t.Fatal("the Soul never lived a year in the Realm of torment")
	}
	return r
}

func spTokenSets(scenes []map[string]any) []map[string]bool {
	out := make([]map[string]bool, len(scenes))
	for i, s := range scenes {
		out[i] = spTokens(s)
	}
	return out
}

func TestSceneDescriptorProbe(t *testing.T) {
	t.Parallel()
	c := loadSandbox(t)

	t.Run("Life year in each of the 17 Territories", func(t *testing.T) {
		if got := len(c.World.Territories); got != len(spTerritories) {
			t.Fatalf("the probe expects the 17 Territories, content has %d", got)
		}
		for i, terr := range spTerritories {
			r := spPlayLife(t, c, uint64(11+i), engine.Birth{Year: 1930, Territory: terr}, "")
			spRequireScenes(t, terr, r)
		}
		// A Vietnamese village / stilt house and a Western street are different settings.
		vn := spPlayLife(t, c, 21, engine.Birth{Year: 1930, Territory: "vietnam_north"}, "")
		uk := spPlayLife(t, c, 21, engine.Birth{Year: 1930, Territory: "uk"}, "")
		if reflect.DeepEqual(spStrings(vn.years[0].scene), spStrings(uk.years[0].scene)) {
			t.Fatalf("a birth in Northern Vietnam and one in the UK the same year must have different settings: %v", vn.years[0].scene)
		}
	})

	t.Run("Life across eras (1860 vs 2020)", func(t *testing.T) {
		for _, terr := range []string{"vietnam_south", "usa"} {
			old := spPlayLife(t, c, 31, engine.Birth{Year: 1860, Territory: terr}, "")
			now := spPlayLife(t, c, 31, engine.Birth{Year: 2020, Territory: terr}, "")
			spRequireScenes(t, terr+" 1860", old)
			spRequireScenes(t, terr+" 2020", now)
			if reflect.DeepEqual(spStrings(old.years[0].scene), spStrings(now.years[0].scene)) {
				t.Fatalf("%s: a birth in 1860 and one in 2020 must not share the same setting: %v", terr, old.years[0].scene)
			}
		}
	})

	t.Run("years across one Life (clock, season, weather)", func(t *testing.T) {
		r := spPlayLife(t, c, 41, engine.Birth{Year: 1950, Territory: "india"}, "")
		spRequireScenes(t, "india", r)
		distinct := map[string]bool{}
		for _, y := range r.years {
			distinct[fmt.Sprint(spSorted(spStrings(y.scene)))] = true
		}
		if len(r.years) > 10 && len(distinct) < 2 {
			t.Fatalf("over %d years the time of day, season or weather never changes", len(r.years))
		}
	})

	t.Run("roster Figures with their age", func(t *testing.T) {
		seenRoles := map[string]bool{}
		shown := 0
		for _, seed := range []uint64{7, 8, 9} {
			r := spPlayLife(t, c, seed, engine.Birth{Year: 1920, Territory: "china"}, "")
			spRequireScenes(t, "china", r)
			for _, y := range r.years {
				for _, f := range y.roster {
					seenRoles[f.Role] = true
				}
			}
			for _, y := range r.years {
				if y.roster == nil {
					continue
				}
				for _, f := range spFigures(y.scene) {
					if !seenRoles[f.Role] {
						continue // not a roster role (e.g. the player's own silhouette)
					}
					shown++
					if !slices.ContainsFunc(y.roster, func(g engine.Figure) bool { return g.Alive && g.Role == f.Role && g.Age == f.Age }) {
						t.Fatalf("seed %d year %d: scene shows a %s aged %d who is not a living roster Figure of that age: roster %+v",
							seed, y.y.Year, f.Role, f.Age, y.roster)
					}
				}
			}
		}
		if shown == 0 {
			t.Fatal("no scene ever shows a roster Figure (role and age)")
		}
	})

	t.Run("Life with a changed Pursuit (props)", func(t *testing.T) {
		after := func(r spLifeRun) map[string]bool {
			var sets []map[string]bool
			for _, y := range r.years {
				if y.y.Age >= 18 && y.y.Age <= 30 {
					sets = append(sets, spTokens(y.scene))
				}
			}
			return spUnion(sets...)
		}
		var trade, study spLifeRun
		for seed := uint64(51); seed < 80; seed++ { // two Lives that both live past 30, born after the US draft (1940–1973) so service does not set the props
			trade = spPlayLife(t, c, seed, engine.Birth{Year: 1980, Territory: "usa"}, "trade")
			study = spPlayLife(t, c, seed, engine.Birth{Year: 1980, Territory: "usa"}, "study")
			if len(trade.years) > 31 && len(study.years) > 31 {
				break
			}
		}
		spRequireScenes(t, "trade", trade)
		spRequireScenes(t, "study", study)
		// Each Pursuit's prop (content/scene_vocab.yml pursuit_props: trade → market_stall, study → desk) shows in more
		// of that Life's years than in the other's. Cards may carry either prop too, so a token that appears in both
		// Lives is normal; the Pursuit shows in how often it appears.
		years := func(r spLifeRun, prop string) int {
			n := 0
			for _, y := range r.years {
				if y.y.Age >= 18 && y.y.Age <= 30 && spTokens(y.scene)["="+prop] {
					n++
				}
			}
			return n
		}
		tm, sm := years(trade, "market_stall"), years(study, "market_stall")
		td, sd := years(trade, "desk"), years(study, "desk")
		if tm <= sm || sd <= td {
			t.Fatalf("each Pursuit's prop must show more in its own Life: market_stall trade %d / study %d, desk study %d / trade %d\ntrade %v\nstudy %v",
				tm, sm, sd, td, spSorted(after(trade)), spSorted(after(study)))
		}
	})

	t.Run("Life year with a war event (overlay)", func(t *testing.T) {
		// The fixture's war card (testdata/fixture) carries the fire overlay; nothing else in the fixture does.
		fixture := loadSandboxFixture(t)
		war := regexp.MustCompile(`(?i)war|fire|battle`)
		found := false
		for seed := uint64(1); seed <= 12 && !found; seed++ {
			r := spPlayLife(t, fixture, seed, engine.Birth{Year: 1890, Territory: "uk"}, "military")
			spRequireScenes(t, "military", r)
			for _, y := range r.years {
				hit := y.y.Decision != nil && y.y.Decision.EventID == "fx_military_war"
				for _, e := range y.y.Entries {
					hit = hit || e.EventID == "fx_military_war"
				}
				if !hit {
					continue
				}
				found = true
				ok := false
				toks := spTokens(y.scene)
				if y.y.Decision != nil {
					toks = spUnion(toks, spTokens(spScene(t, y.y.Decision)))
				}
				for tok := range toks {
					ok = ok || war.MatchString(tok)
				}
				if !ok {
					t.Fatalf("seed %d year %d: the year of a war shows no war overlay: %v", seed, y.y.Year, y.scene)
				}
			}
		}
		if !found {
			t.Fatal("no probe Life met the war event")
		}
	})

	t.Run("untagged content card", func(t *testing.T) {
		u := spLoad(t, spEditEvents(t, spUntag))
		r := spPlayLife(t, u, 61, engine.Birth{Year: 1960, Territory: "vietnam_south_central"}, "")
		if len(r.cards) == 0 {
			t.Fatal("the Life met no card")
		}
		spRequireScenes(t, "untagged", r)
	})

	t.Run("content card with a scene tag", func(t *testing.T) {
		var tagged *content.Bundle
		var tag string
		for _, cand := range spTagCandidates {
			b, err := content.Load(os.DirFS(spEditEvents(t, spTag(cand))))
			if err == nil {
				tagged, tag = b, cand
				break
			}
		}
		if tagged == nil {
			t.Fatalf("no scene tag of %v is accepted on an event card (`scene: [tag]`)", spTagCandidates)
		}
		r := spPlayLife(t, tagged, 61, engine.Birth{Year: 1960, Territory: "vietnam_south_central"}, "")
		if len(r.cards) == 0 {
			t.Fatal("the Life met no card")
		}
		spRequireScenes(t, "tagged", r)
		for _, card := range r.cards {
			if !spTokens(card.scene)["="+tag] {
				t.Fatalf("card %q is tagged %q but its scene does not show it: %v", card.d.EventID, tag, card.scene)
			}
		}
	})

	soul := spPlaySoul(t)

	t.Run("Life decision card", func(t *testing.T) {
		n := 0
		for _, card := range soul.cards {
			if card.scene == nil {
				t.Fatalf("decision %q carries no scene descriptor", card.d.EventID)
			}
			n++
		}
		if n == 0 {
			t.Fatal("no decision")
		}
	})

	t.Run("stage scene decision (Judgment)", func(t *testing.T) {
		if soul.judgment == nil || soul.judgment.scene == nil {
			t.Fatal("the Judgment decision carries no scene descriptor")
		}
	})

	t.Run("Afterlife decision card", func(t *testing.T) {
		if len(soul.afterCards) == 0 {
			t.Fatal("the Soul met no Afterlife card")
		}
		for _, card := range soul.afterCards {
			if card.scene == nil {
				t.Fatalf("Afterlife card %q carries no scene descriptor", card.d.EventID)
			}
		}
	})

	t.Run("Afterlife year in a Realm", func(t *testing.T) {
		if len(soul.after) == 0 {
			t.Fatal("no Afterlife year")
		}
		if m := spMarker(spTokenSets(soul.after), spTokenSets(soul.life)); m == "" {
			t.Fatal("Afterlife years must carry a Realm backdrop that no Life year has")
		}
	})

	t.Run("Afterlife year in a second Realm", func(t *testing.T) {
		shadow, torment := spTokenSets(soul.after), spTokenSets(soul.torment)
		if spMarker(shadow, torment) == "" || spMarker(torment, shadow) == "" {
			t.Fatalf("the shadows and the Realm of torment must have different backdrops:\n%v\n%v", soul.after[0], soul.torment[0])
		}
	})

	t.Run("Afterlife year by Role rank", func(t *testing.T) {
		ghost, clerk := spTokenSets(soul.afterRank["ghost"]), spTokenSets(soul.afterRank["clerk"])
		if len(ghost) == 0 || len(clerk) == 0 {
			t.Fatalf("the probe Soul must spend whole stretches as ghost and as clerk (%d, %d)", len(ghost), len(clerk))
		}
		if spMarker(ghost, clerk) == "" || spMarker(clerk, ghost) == "" {
			t.Fatalf("the Soul silhouette must differ by rank:\nghost %v\nclerk %v", soul.afterRank["ghost"][0], soul.afterRank["clerk"][0])
		}
	})

	t.Run("mortal crossing card", func(t *testing.T) {
		cr := soul.crossing
		if cr.scene == nil {
			t.Fatal("the crossing carries no scene descriptor")
		}
		ct := spTokens(cr.scene)
		life, after := spUnion(spTokenSets(soul.life)...), spUnion(spTokenSets(soul.after)...)
		ghostly := false
		for tok := range ct {
			ghostly = ghostly || !life[tok] && !after[tok]
		}
		if !ghostly {
			t.Fatalf("the crossing must show something no Life and no Afterlife year shows (ghostly tint, translucent Soul): %v", cr.scene)
		}
		mortal := false
		for tok := range ct {
			mortal = mortal || strings.HasPrefix(tok, "=") && life[tok] && !after[tok]
		}
		if !mortal {
			t.Fatalf("the crossing must show the mortal setting of the Life, which no Afterlife year shows: %v", cr.scene)
		}
		soulShown := false
		for tok := range ct {
			soulShown = soulShown || after[tok] && !life[tok]
		}
		if !soulShown {
			t.Fatalf("the crossing must show the Soul as in the Afterlife: %v", cr.scene)
		}
	})

	t.Run("same seed played twice", func(t *testing.T) {
		again := spPlaySoul(t)
		a, _ := json.Marshal([]any{soul.life, soul.after, soul.crossing.scene})
		b, _ := json.Marshal([]any{again.life, again.after, again.crossing.scene})
		if string(a) != string(b) {
			t.Fatal("the same seed and choices must give the same scene descriptors")
		}
	})
}
