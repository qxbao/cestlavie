// Loại đầu vào: Phán xét theo Tôn giáo (Phật giáo, tín ngưỡng dân gian/thờ cúng tổ tiên, Hindu giáo, "không tôn giáo" ở Lãnh thổ dân gian), nhật ký Hành vi (không có, sáng, tối/bạo lực nặng, hỗn hợp) × Sùng đạo × tuổi chết (trẻ em chết sớm, trung niên, già), Vai trò được nhận khi Phán xét, Linh hồn thật chạy qua API với seed cố định (Kiếp → Phán xét → Hậu kiếp → Cửa luân hồi → Kiếp), lựa chọn canh Mạnh Bà (uống / từ chối) có Ký ức tiền kiếp > 0, Kiếp kế tiếp sau khi từ chối canh (Dị thường ký ức), Hậu kiếp đi lại giữa các Cõi giới (độ sâu Địa ngục), độ dài Hậu kiếp so với Kiếp (năm và số thẻ)

package engine_test

// Black-box probe of phase 4b-1 (the Underworld – Six Paths Cosmology in full). It only goes through
// content.Load and the public engine API (Judge, StartSoul, Advance, Choose, SetPursuit, Pending and the
// Soul/Afterlife getters). Realm and Role ids are not assumed: Realms are recognized by English or
// Vietnamese keywords in their id or name, and the Cosmology is the one Judgment gives the Buddhist Faith.

import (
	"fmt"
	"math/rand/v2"
	"os"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

const uwContentDir = "../../../content"

// The Faiths of the Underworld – Six Paths Cosmology (docs/game-design.md, Cosmologies).
var uwFaiths = []string{"buddhist", "folk", "hindu"}

// Territories whose "no religion" Lives are judged by a Faith of this Cosmology (world.yml default_faith).
var uwTerritories = []string{"vietnam_north", "vietnam_north_central", "vietnam_south_central", "vietnam_south", "china", "india"}

// Realm kinds listed in docs/game-design.md (Realms of the first Cosmologies), matched on id + name.
var uwRealmKinds = []struct {
	kind string
	re   *regexp.Regexp
}{
	{"ten_courts", regexp.MustCompile(`(?i)court|yama|thập điện|diêm|âm ty|minh phủ|âm phủ|địa phủ`)},
	{"hell", regexp.MustCompile(`(?i)hell|naraka|địa ngục|ngục`)},
	{"hungry_ghost", regexp.MustCompile(`(?i)hungry|preta|ngạ quỷ|quỷ đói`)},
	{"asura", regexp.MustCompile(`(?i)asura|a-?tu-?la|tu la`)},
	{"animal", regexp.MustCompile(`(?i)animal|beast|súc sinh|bàng sinh|loài vật|kiếp thú`)},
	{"heaven", regexp.MustCompile(`(?i)heaven|jade|celestial|thiên đình|thiên giới|thiên cung|cõi trời|ngọc hoàng`)},
	{"ancestors", regexp.MustCompile(`(?i)ancestor|pitr|tổ tiên|tiên tổ|ông bà`)},
	{"pure_land", regexp.MustCompile(`(?i)pure.?land|sukhavati|tịnh độ|cực lạc|niết bàn|nirvana`)},
}

var (
	uwHellRe   = regexp.MustCompile(`(?i)hell|naraka|địa ngục|ngục`)
	uwWrongRe  = regexp.MustCompile(`(?i)wrong|unjust|uổng tử|chết oan|thành oan|oan hồn|oan tử`)
	uwMengPoRe = regexp.MustCompile(`(?i)mạnh bà|meng.?po|nại hà|naihe|vong xuyên|canh lú|cháo lú|bát canh|chén canh`)
	uwRefuseRe = regexp.MustCompile(`(?i)từ chối|không uống|chẳng uống|khước từ|hắt|đổ (bát|chén|canh)|lén đổ|giả vờ|nhổ|giữ (lại )?ký ức|refuse`)
	uwDrinkRe  = regexp.MustCompile(`(?i)uống|nhấp|cạn|drink`)
	uwPastRe   = regexp.MustCompile(`(?i)tiền kiếp|kiếp trước|kiếp xưa|kiếp cũ|ký ức|nhớ lại|quen thuộc|từng sống|giấc mơ`)
)

func uwLoad(t *testing.T) *content.Bundle {
	t.Helper()
	c, err := content.Load(os.DirFS(uwContentDir))
	if err != nil {
		t.Fatalf("content must load: %v", err)
	}
	return c
}

// uwCosmology is the Cosmology Judgment gives the Buddhist Faith.
func uwCosmology(t *testing.T, c *content.Bundle) string {
	t.Helper()
	v := engine.Judge(c, "india", "buddhist", false, 50, 50, nil)
	if v == nil || v.Cosmology == "" {
		t.Fatalf("a Buddhist Life must be judged into a Cosmology: %+v", v)
	}
	return v.Cosmology
}

func uwRealms(c *content.Bundle, cosmo string) []*content.Realm {
	var out []*content.Realm
	for _, r := range c.Afterlife.Realms {
		if r.Cosmology == cosmo {
			out = append(out, r)
		}
	}
	return out
}

func uwKindOf(r *content.Realm, re *regexp.Regexp) bool { return re.MatchString(r.ID + " " + r.Name) }

// uwDeedSets is a grid of neutral Deed logs: none, one kind repeated, pairs, all bright, all dark.
func uwDeedSets(c *content.Bundle) [][]engine.Deed {
	mk := func(kinds map[string]int) []engine.Deed {
		var out []engine.Deed
		keys := make([]string, 0, len(kinds))
		for k := range kinds {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			for i := range kinds[k] {
				out = append(out, engine.Deed{Year: 1900 + i, Age: 20 + i, Kind: k, EventID: "probe"})
			}
		}
		return out
	}
	kinds := c.Life.Deeds
	sets := [][]engine.Deed{nil}
	for _, k := range kinds {
		for _, n := range []int{1, 3, 6, 12} {
			sets = append(sets, mk(map[string]int{k: n}))
		}
	}
	for i, a := range kinds {
		for _, b := range kinds[i+1:] {
			sets = append(sets, mk(map[string]int{a: 3, b: 3}))
		}
	}
	bright := map[string]int{}
	dark := map[string]int{}
	for _, k := range kinds {
		switch k {
		case "charity", "devotion", "service", "study":
			bright[k] = 5
		case "theft", "violence", "fraud", "bribery":
			dark[k] = 5
		}
	}
	return append(sets, mk(bright), mk(dark))
}

type uwVerdictKey struct {
	faith, realm, role string
}

// uwJudgeGrid judges the grid for one Faith and returns every verdict seen.
func uwJudgeGrid(c *content.Bundle, territory, faith string) map[uwVerdictKey][]string {
	out := map[uwVerdictKey][]string{}
	for _, deeds := range uwDeedSets(c) {
		for _, dev := range []int{0, 20, 40, 60, 80, 100} {
			for _, age := range []int{0, 4, 12, 35, 60, 90} {
				v := engine.Judge(c, territory, faith, false, dev, age, deeds)
				k := uwVerdictKey{v.Faith, v.Realm, v.Role}
				if len(out[k]) < 1 {
					out[k] = append(out[k], fmt.Sprintf("dev=%d age=%d deeds=%d cosmo=%s", dev, age, len(deeds), v.Cosmology))
				}
			}
		}
	}
	return out
}

func TestUnderworldProbeJudgment(t *testing.T) {
	t.Parallel()
	c := uwLoad(t)
	cosmo := uwCosmology(t, c)
	realms := uwRealms(c, cosmo)
	byID := map[string]*content.Realm{}
	for _, r := range realms {
		byID[r.ID] = r
	}

	t.Run("realm_kinds_of_the_cosmology", func(t *testing.T) {
		used := map[string]string{}
		for _, k := range uwRealmKinds {
			found := ""
			for _, r := range realms {
				if uwKindOf(r, k.re) && used[r.ID] == "" {
					found = r.ID
					break
				}
			}
			if found == "" {
				t.Errorf("Cosmology %q has no Realm for %s (Realms: %v)", cosmo, k.kind, uwIDs(realms))
				continue
			}
			used[found] = k.kind
		}
	})

	for _, faith := range uwFaiths {
		t.Run("faith_"+faith, func(t *testing.T) {
			seen := uwJudgeGrid(c, "india", faith)
			got := map[string]bool{}
			for k := range seen {
				if k.faith != faith {
					t.Errorf("Faith %q judged as %q", faith, k.faith)
				}
				if byID[k.realm] == nil {
					t.Errorf("Faith %q judged into Realm %q outside Cosmology %q", faith, k.realm, cosmo)
				}
				got[k.realm] = true
			}
			if len(got) < 4 {
				t.Errorf("Faith %q: Judgment over Deeds × Devotion × age reaches only %d Realms %v; full rules should spread Souls over several Realms", faith, len(got), uwKeys(got))
			}
		})
	}

	t.Run("no_religion_in_folk_territory", func(t *testing.T) {
		v := engine.Judge(c, "vietnam_north", "none", false, 30, 60, nil)
		if v.Faith != "folk" || v.Cosmology != cosmo || byID[v.Realm] == nil {
			t.Errorf("a no-religion Life in a folk Territory must be judged by folk religion into %q: %+v", cosmo, v)
		}
	})

	t.Run("dark_violent_life_not_systematically_hell", func(t *testing.T) {
		violent := []engine.Deed{}
		for i := range 8 {
			violent = append(violent, engine.Deed{Year: 1900 + i, Age: 25 + i, Kind: "violence", EventID: "probe"})
			violent = append(violent, engine.Deed{Year: 1900 + i, Age: 25 + i, Kind: "theft", EventID: "probe"})
		}
		ok := false
		var got []string
		for _, faith := range uwFaiths {
			for _, dev := range []int{0, 30, 60} {
				v := engine.Judge(c, "china", faith, false, dev, 45, violent)
				got = append(got, faith+"→"+v.Realm)
				if r := byID[v.Realm]; r != nil && !uwKindOf(r, uwHellRe) {
					ok = true
				}
			}
		}
		if !ok {
			t.Errorf("a violent dark Life goes to Hell under every Faith and Devotion (%v); ADR 0002 wants a place (e.g. Asura) where it fares equal or better", got)
		}
	})

	t.Run("child_early_death_city_of_wrongly_dead", func(t *testing.T) {
		var got []string
		ok := false
		for _, faith := range uwFaiths {
			for _, age := range []int{0, 3, 8} {
				v := engine.Judge(c, "vietnam_south", faith, false, 0, age, nil)
				got = append(got, fmt.Sprintf("%s/%d→%s", faith, age, v.Realm))
				r := byID[v.Realm]
				if r == nil {
					continue
				}
				if uwKindOf(r, uwWrongRe) || uwMentions(r, uwWrongRe) {
					ok = true
				}
			}
		}
		if !ok {
			t.Errorf("a child who died young is never judged into (or next to) the City of the Wrongly Dead: %v", got)
		}
	})

	t.Run("roles_taken_up_at_judgment", func(t *testing.T) {
		var roles []string
		for _, r := range c.Afterlife.Roles {
			if r.Cosmology == cosmo {
				roles = append(roles, r.ID)
			}
		}
		if len(roles) < 3 {
			t.Fatalf("Cosmology %q needs at least three Roles (Underworld, folk deities, Heavenly Court), has %v", cosmo, roles)
		}
		seen := map[string]bool{}
		for _, faith := range uwFaiths {
			for _, terr := range []string{"vietnam_north", "india"} {
				for k := range uwJudgeGrid(c, terr, faith) {
					seen[k.role] = true
				}
			}
		}
		for _, r := range roles {
			if !seen[r] {
				t.Errorf("Role %q is never taken up by any Judgment over Faith × Deeds × Devotion × age", r)
			}
		}
	})
}

// uwMentions reports whether a Realm describes or offers a Pursuit (by id/name) matching re, e.g. the City of the Wrongly Dead inside the Ten Courts.
func uwMentions(r *content.Realm, re *regexp.Regexp) bool {
	if re.MatchString(r.Text) {
		return true
	}
	for _, p := range r.Pursuits {
		if re.MatchString(p.ID + " " + p.Name + " " + p.To) {
			return true
		}
	}
	return false
}

func uwIDs(rs []*content.Realm) []string {
	var out []string
	for _, r := range rs {
		out = append(out, r.ID)
	}
	return out
}

func uwKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// ---------- driving Souls ----------

type uwPlay struct {
	t   *testing.T
	c   *content.Bundle
	s   *engine.Soul
	rng *rand.Rand
}

func uwStart(t *testing.T, c *content.Bundle, seed uint64) *uwPlay {
	t.Helper()
	r := rand.New(rand.NewPCG(seed, 77))
	b := engine.Birth{Year: 1850 + r.IntN(150), Territory: uwTerritories[r.IntN(len(uwTerritories))]}
	s, err := engine.StartSoul(c, seed, b)
	if err != nil {
		t.Fatalf("StartSoul(%d): %v", seed, err)
	}
	return &uwPlay{t: t, c: c, s: s, rng: r}
}

// pick answers a card at random, never confirming deliberate atheism.
func (p *uwPlay) pick(d *engine.Decision) string {
	if strings.Contains(d.EventID, "atheism") {
		for _, ch := range d.Choices {
			if ch.ID == "hold" || ch.ID == "retreat" {
				return ch.ID
			}
		}
	}
	return d.Choices[p.rng.IntN(len(d.Choices))].ID
}

func (p *uwPlay) choose(id string) {
	p.t.Helper()
	if _, err := p.s.Choose(id); err != nil {
		p.t.Fatalf("Choose(%q) in stage %s: %v", id, p.s.Stage(), err)
	}
}

// life plays the current Life to its death; it returns the cards answered and the cards and events seen.
func (p *uwPlay) life() (cards int, seen map[string]string) {
	p.t.Helper()
	seen = map[string]string{}
	for i := 0; i < 5000 && p.s.Stage() == engine.StageLife; i++ {
		for _, y := range p.s.Advance() {
			for _, e := range y.Entries {
				seen[e.EventID] = e.Title + " " + e.Text
			}
			if y.Decision != nil {
				seen[y.Decision.EventID] = y.Decision.Title + " " + y.Decision.Text
			}
		}
		if d := p.s.Pending(); d != nil && p.s.Stage() == engine.StageLife {
			cards++
			p.choose(p.pick(d))
		}
	}
	return cards, seen
}

// judgment leaves the Judgment scene; it reports false when the Soul did not enter an Afterlife.
func (p *uwPlay) judgment() bool {
	p.t.Helper()
	if p.s.Stage() != engine.StageJudgment {
		return false
	}
	p.choose(engine.ChoiceContinue)
	return p.s.Stage() == engine.StageAfterlife
}

// pursuitDef finds the content of an Afterlife Pursuit id among the Realm's and the Role ranks'.
func (p *uwPlay) pursuitDef(id string) *content.RealmPursuit {
	a := p.s.Afterlife()
	for i := range a.Realm().Pursuits {
		if a.Realm().Pursuits[i].ID == id {
			return &a.Realm().Pursuits[i]
		}
	}
	if rv := a.Role(); rv != nil {
		if r := p.c.Afterlife.Role(rv.ID); r != nil {
			for _, rk := range r.Ranks {
				for i := range rk.Pursuits {
					if rk.Pursuits[i].ID == id {
						return &rk.Pursuits[i]
					}
				}
			}
		}
	}
	return nil
}

// available returns the open Afterlife Pursuits that pass the filter.
func (p *uwPlay) available(keep func(*content.RealmPursuit) bool) []string {
	var out []string
	for _, pi := range p.s.Afterlife().Pursuits() {
		if !pi.Available {
			continue
		}
		if d := p.pursuitDef(pi.ID); d != nil && keep(d) {
			out = append(out, pi.ID)
		}
	}
	return out
}

// afterlife plays the Afterlife for up to maxYears, answering every card at random and, when explore is
// set, taking a random travel Pursuit every few years. It never asks for the Rebirth Gate itself.
// It returns the years played, the cards answered and whether the Afterlife ended on its own.
func (p *uwPlay) afterlife(maxYears int, explore bool, onYear func(engine.Year)) (years, cards int, ended bool) {
	p.t.Helper()
	lastTravel := 0
	for i := 0; i < 5000; i++ {
		if p.s.Stage() != engine.StageAfterlife {
			if a := p.s.Afterlife(); a != nil {
				years = a.Year()
			}
			return years, cards, true
		}
		if d := p.s.Pending(); d != nil {
			cards++
			p.choose(p.pick(d))
			continue
		}
		a := p.s.Afterlife()
		years = a.Year()
		if years >= maxYears {
			return years, cards, false
		}
		if explore && years-lastTravel >= 6 {
			lastTravel = years
			if to := p.available(func(d *content.RealmPursuit) bool { return d.To != "" }); len(to) > 0 {
				_ = p.s.SetPursuit(years+1, to[p.rng.IntN(len(to))], "")
				continue
			}
		}
		ys := p.s.Advance()
		for _, y := range ys {
			if onYear != nil {
				onYear(y)
			}
		}
		if len(ys) == 0 && p.s.Pending() == nil && p.s.Stage() == engine.StageAfterlife {
			return years, cards, false
		}
	}
	return years, cards, false
}

func uwMedian(v []int) float64 {
	if len(v) == 0 {
		return 0
	}
	s := slices.Clone(v)
	slices.Sort(s)
	if len(s)%2 == 1 {
		return float64(s[len(s)/2])
	}
	return float64(s[len(s)/2-1]+s[len(s)/2]) / 2
}

func TestUnderworldProbeAfterlifeLengthAndRealms(t *testing.T) {
	t.Parallel()
	c := uwLoad(t)
	cosmo := uwCosmology(t, c)

	var lifeAges, lifeCards, afterYears, afterCards []int
	visited := map[string]bool{}
	for seed := uint64(4100); seed < 4100+60; seed++ {
		p := uwStart(t, c, seed)
		lc, _ := p.life()
		if p.s.Stage() != engine.StageJudgment {
			continue
		}
		age := p.s.Life().Age()
		v := p.s.Verdict()
		if !p.judgment() || v.Cosmology != cosmo {
			continue
		}
		lifeAges, lifeCards = append(lifeAges, age), append(lifeCards, lc)
		visited[v.Realm] = true
		ay, ac, _ := p.afterlife(150, true, func(y engine.Year) {
			visited[y.RealmID] = true
		})
		afterYears, afterCards = append(afterYears, ay), append(afterCards, ac)
	}
	if len(lifeAges) < 20 {
		t.Fatalf("only %d of 60 Souls born in folk/Hindu Territories were judged into Cosmology %q", len(lifeAges), cosmo)
	}

	t.Run("afterlife_length_comparable_to_life", func(t *testing.T) {
		ly, lc, ay, ac := uwMedian(lifeAges), uwMedian(lifeCards), uwMedian(afterYears), uwMedian(afterCards)
		t.Logf("median Life: %.1f years, %.1f cards; median Afterlife: %.1f years, %.1f cards (n=%d)", ly, lc, ay, ac, len(lifeAges))
		if ay*3 < ly {
			t.Errorf("median Afterlife lasts %.1f years, less than a third of the median Life (%.1f)", ay, ly)
		}
		if ac*3 < lc {
			t.Errorf("median Afterlife has %.1f cards, less than a third of the median Life (%.1f)", ac, lc)
		}
		if ac < 8 {
			t.Errorf("median Afterlife has only %.1f cards; about 200 cards should give a Life-like count", ac)
		}
	})

	t.Run("realms_visited_by_play", func(t *testing.T) {
		if len(visited) < 4 {
			t.Errorf("60 played Souls visited only %v of the Cosmology's Realms", uwKeys(visited))
		}
	})

	t.Run("hell_depth_stat", func(t *testing.T) {
		// Find a fixed-seed Life that enters the Ten Courts before exercising the descent.
		// A change in Life cards may change the verdict for a particular seed.
		var p *uwPlay
		for seed := uint64(4119); seed < 4139; seed++ {
			candidate := uwStart(t, c, seed)
			candidate.life()
			if candidate.judgment() && candidate.s.Afterlife().Realm().ID == "ten_courts" {
				p = candidate
				break
			}
		}
		if p == nil {
			t.Fatal("none of the fixed seeds reached the Ten Courts for the descent")
		}
		levelOne := false
		for p.s.Stage() == engine.StageAfterlife && p.s.Afterlife().Year() < 150 {
			a := p.s.Afterlife()
			main := "courts_argue"
			destination := "hell_1"
			if levelOne {
				main, destination = "hell_defy", "hell_2"
			}
			if travel := p.available(func(d *content.RealmPursuit) bool { return d.To == destination }); len(travel) > 0 {
				main = travel[0]
			}
			if err := p.s.SetPursuit(a.Year(), main, ""); err != nil {
				t.Fatal(err)
			}
			for _, y := range p.s.Advance() {
				switch y.RealmID {
				case "hell_1":
					if y.Realm["depth"] != 1 {
						t.Fatalf("first level: depth = %d, want 1", y.Realm["depth"])
					}
					levelOne = true
				case "hell_2":
					if !levelOne || y.Realm["depth"] != 2 {
						t.Fatalf("second level: depth = %d after first level = %v, want 2 after 1", y.Realm["depth"], levelOne)
					}
					return
				}
			}
			if d := p.s.Pending(); d != nil && p.s.Stage() == engine.StageAfterlife {
				p.choose(p.pick(d))
			}
		}
		t.Fatalf("descent stopped before the second level (first level reached: %v)", levelOne)
	})
}

// ---------- Meng Po's soup ----------

type uwSoup struct {
	found        bool
	memBefore    int
	memAfter     int
	imprints     []string
	stats        engine.Stats
	nextLifeSeen map[string]string
}

// uwChooseSoup picks the drink or refuse choice of a decision about Meng Po's soup ("" if it has none).
func uwChooseSoup(d *engine.Decision, refuse bool) string {
	all := d.Title + " " + d.Text
	for _, ch := range d.Choices {
		all += " " + ch.Label
	}
	if !uwMengPoRe.MatchString(all) {
		return ""
	}
	var drink, ref string
	for _, ch := range d.Choices {
		if ch.ID == engine.ChoiceStay {
			continue
		}
		switch {
		case uwRefuseRe.MatchString(ch.Label):
			if ref == "" {
				ref = ch.ID
			}
		case uwDrinkRe.MatchString(ch.Label):
			if drink == "" {
				drink = ch.ID
			}
		}
	}
	if ref == "" {
		return ""
	}
	if refuse {
		return ref
	}
	if drink == "" {
		for _, ch := range d.Choices {
			if ch.ID != ref && ch.ID != engine.ChoiceStay {
				return ch.ID
			}
		}
	}
	return drink
}

// uwSoupRun plays one Soul to the Rebirth Gate and on to the next Life, drinking or refusing the soup.
func uwSoupRun(t *testing.T, c *content.Bundle, seed uint64, refuse bool) *uwSoup {
	t.Helper()
	p := uwStart(t, c, seed)
	p.life()
	if !p.judgment() {
		return nil
	}
	p.afterlife(25, false, nil)
	if p.s.Stage() == engine.StageAfterlife && p.s.Pending() == nil {
		a := p.s.Afterlife()
		if g := p.available(func(d *content.RealmPursuit) bool { return d.Gate }); len(g) > 0 {
			if err := p.s.SetPursuit(a.Year()+1, g[0], ""); err != nil {
				return nil
			}
		} else {
			return nil
		}
	}
	out := &uwSoup{}
	for i := 0; i < 2000 && p.s.Stage() != engine.StageLife; i++ {
		st := p.s.Stage()
		if st == engine.StageDissolved || st == engine.StageAbiding {
			return nil
		}
		d := p.s.Pending()
		if d == nil {
			if st != engine.StageAfterlife || len(p.s.Advance()) == 0 && p.s.Pending() == nil && p.s.Stage() == st {
				return nil
			}
			continue
		}
		if !out.found {
			if id := uwChooseSoup(d, refuse); id != "" {
				out.found = true
				out.memBefore = p.s.Memory()
				if a := p.s.Afterlife(); a != nil {
					out.memBefore = max(out.memBefore, a.Stats()[content.StatMemory])
				}
				p.choose(id)
				continue
			}
		}
		switch st {
		case engine.StageGate:
			p.choose(d.Choices[0].ID)
		case engine.StageImprint, engine.StageJudgment:
			p.choose(d.Choices[0].ID)
		default:
			p.choose(p.pick(d))
		}
	}
	if p.s.Stage() != engine.StageLife {
		return nil
	}
	out.memAfter = p.s.Memory()
	for _, h := range p.s.Imprints() {
		out.imprints = append(out.imprints, h.ID)
	}
	sort.Strings(out.imprints)
	out.stats = p.s.Life().Stats()
	p.rng = rand.New(rand.NewPCG(seed, 991)) // same choices in both branches of the next Life
	_, out.nextLifeSeen = p.life()
	return out
}

func uwStatsLower(a, b engine.Stats) bool { // some stat of a is below b
	return a.Health < b.Health || a.Happiness < b.Happiness || a.Relations < b.Relations || a.Knowledge < b.Knowledge ||
		a.Wealth < b.Wealth || a.Power < b.Power || a.Renown < b.Renown || a.Devotion < b.Devotion || a.Heat > b.Heat
}

func TestUnderworldProbeMengPoSoup(t *testing.T) {
	t.Parallel()
	c := uwLoad(t)
	type pair struct {
		seed          uint64
		drink, refuse *uwSoup
	}
	var pairs []pair
	soupSeen := false
	for seed := uint64(7300); seed < 7300+50 && len(pairs) < 30; seed++ {
		d := uwSoupRun(t, c, seed, false)
		if d == nil || !d.found {
			continue
		}
		soupSeen = true
		if d.memBefore <= 0 {
			continue
		}
		r := uwSoupRun(t, c, seed, true)
		if r == nil || !r.found {
			t.Errorf("seed %d: the soup decision is not met again on the refusing branch", seed)
			continue
		}
		pairs = append(pairs, pair{seed, d, r})
	}
	if !soupSeen {
		t.Fatal("no Soul met a Meng Po's soup decision (drink / refuse) between its Rebirth Gate and its next Life")
	}
	if len(pairs) == 0 {
		t.Fatal("no Soul reached Meng Po's soup with past-life memory above zero")
	}

	t.Run("drink_wipes_memory", func(t *testing.T) {
		for _, p := range pairs {
			if p.drink.memAfter != 0 {
				t.Errorf("seed %d: memory %d before the soup, %d after drinking it (want 0)", p.seed, p.drink.memBefore, p.drink.memAfter)
			}
		}
	})

	t.Run("refuse_keeps_memory", func(t *testing.T) {
		for _, p := range pairs {
			if p.refuse.memAfter <= 0 {
				t.Errorf("seed %d: memory %d before the soup, %d after refusing it (want it kept)", p.seed, p.refuse.memBefore, p.refuse.memAfter)
			}
		}
	})

	t.Run("refuse_has_a_cost", func(t *testing.T) {
		for _, p := range pairs {
			extra := false
			for _, id := range p.refuse.imprints {
				if !slices.Contains(p.drink.imprints, id) {
					extra = true
				}
			}
			if !extra && !uwStatsLower(p.refuse.stats, p.drink.stats) {
				t.Errorf("seed %d: refusing the soup costs nothing: same or better start (%+v vs %+v) and no extra Imprint (%v vs %v)",
					p.seed, p.refuse.stats, p.drink.stats, p.refuse.imprints, p.drink.imprints)
			}
		}
	})

	t.Run("refuse_makes_memory_anomaly_possible_next_life", func(t *testing.T) {
		inDrink := map[string]bool{}
		for _, p := range pairs {
			for id := range p.drink.nextLifeSeen {
				inDrink[id] = true
			}
		}
		var anomalies []string
		for _, p := range pairs {
			for id, txt := range p.refuse.nextLifeSeen {
				if !inDrink[id] && uwPastRe.MatchString(txt) {
					anomalies = append(anomalies, id)
				}
			}
		}
		if len(anomalies) == 0 {
			t.Errorf("over %d Souls, no Life after refusing the soup met a past-life memory Anomaly that Lives after drinking it never meet", len(pairs))
		}
	})
}
