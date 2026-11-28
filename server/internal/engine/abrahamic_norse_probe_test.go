// Loại đầu vào: Phán xét theo hệ phái Kitô giáo (Công giáo, Tin Lành, Chính Thống giáo) qua Tôn giáo hoặc Lãnh thổ, Phán xét của Hồi giáo, Tôn giáo của vũ trụ Bắc Âu (nếu có), nhật ký Hành vi (không có, sáng, tối/bạo lực nặng, tối kèm sám hối/xưng tội hoặc mọi loại Hành vi khác) × Sùng đạo (0–100) × tuổi chết (trẻ sơ sinh chưa rửa tội, trẻ em, người lớn, già), Cõi giới của từng Vũ trụ quan (Thiên đàng, Luyện ngục, Hỏa ngục chín vòng, Lâm bô, trạm thu thuế trên không, Barzakh, Jannah, Jahannam, Valhalla, Hel), thang Vai trò (Hỏa ngục, Thiên đàng, Luyện ngục, Jannah, Jahannam, Einherjar → Valkyrie, draugr) kèm nhiệm vụ và chuyến vượt cõi, thẻ nội dung (số lượng, trạng thái nháp, thẻ cảnh, nhạy cảm, chính tả tiếng Việt), Linh hồn thật chạy qua API với seed cố định ở Lãnh thổ Kitô giáo (Anh, Mỹ, Nga)

package engine_test

// Black-box probe of phase 4b-2 (Christianity in full, Islam and Norse thin). It only goes through
// content.Load and the public engine API (Judge, StartSoul, Advance, Choose and the Soul/Afterlife getters).
// Realm, Role and Faith ids are not assumed: Cosmologies are found by their Realms (the one with a Purgatory,
// the one with a Barzakh, the one with a Valhalla), Realms and ranks by English or Vietnamese keywords in id
// or name, and denominations by keywords in the Faith a Judgment reports (or the Faith it was asked for), so
// either new Faith ids or a Territory-driven denomination pass.

import (
	"fmt"
	"math/rand/v2"
	"regexp"
	"slices"
	"strings"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

var (
	abPurgatoryRe = regexp.MustCompile(`(?i)purgator|luyện ngục|luyện tội|ngục luyện`)
	abHeavenRe    = regexp.MustCompile(`(?i)heaven|paradis|thiên đàng|thiên đường|thiên quốc|nước trời`)
	abHellRe      = regexp.MustCompile(`(?i)hell|inferno|circle|hỏa ngục|địa ngục|vòng`)
	abLimboRe     = regexp.MustCompile(`(?i)limbo|lâm bô|lim-?bô|ngục tổ tông|vùng biên`)
	abTollRe      = regexp.MustCompile(`(?i)toll|aerial|trạm`)
	abBarzakhRe   = regexp.MustCompile(`(?i)barzakh|ba-?giắc|ba-?zắc|cõi giữa|cõi chờ`)
	abJannahRe    = regexp.MustCompile(`(?i)jannah|janna|jenna|thiên đàng|thiên đường|vườn`)
	abJahannamRe  = regexp.MustCompile(`(?i)jahannam|jahanam|gehenna|hỏa ngục|địa ngục`)
	abValhallaRe  = regexp.MustCompile(`(?i)valhall|van-?ha-?la`)
	abHelRe       = regexp.MustCompile(`(?i)(^|[^a-z])hel($|[^a-z])|helheim|niflhel`)

	abCatholicRe   = regexp.MustCompile(`(?i)catholic|công giáo|thiên chúa giáo`)
	abProtestantRe = regexp.MustCompile(`(?i)protestant|tin lành|evangel`)
	abOrthodoxRe   = regexp.MustCompile(`(?i)orthodox|chính thống`)

	abDemonRe     = regexp.MustCompile(`(?i)demon|devil|ác quỷ|quỷ`)
	abDukeRe      = regexp.MustCompile(`(?i)duke|công tước`)
	abPrinceRe    = regexp.MustCompile(`(?i)prince|hoàng tử|thân vương|vương`)
	abLuciferRe   = regexp.MustCompile(`(?i)lucifer|lu-?xi-?phe|lu-?xi-?phơ|satan|sa-?tan`)
	abGuardianRe  = regexp.MustCompile(`(?i)guardian|hộ thủ|bản mệnh|thiên thần hộ`)
	abArchangelRe = regexp.MustCompile(`(?i)archangel|tổng lãnh|tổng thiên thần`)
	abEinherjarRe = regexp.MustCompile(`(?i)einherj|tử sĩ`)
	abValkyrieRe  = regexp.MustCompile(`(?i)valkyr|nữ thần chiến`)
	abDraugrRe    = regexp.MustCompile(`(?i)draug|xác sống|thây ma`)

	// Realms where a Soul is punished, in any Cosmology.
	abPunishRe = regexp.MustCompile(`(?i)hell|inferno|circle|naraka|jahannam|jahanam|gehenna|hungry|preta|địa ngục|hỏa ngục|ngục|ngạ quỷ|(^|[^a-z])hel($|[^a-z])|helheim|niflhel`)
)

// abPunished reports whether a Realm punishes the Soul (a hell of any Cosmology, but not Purgatory or Limbo).
func abPunished(c *content.Bundle, realmID string) bool {
	r := c.Afterlife.Realm(realmID)
	if r == nil {
		return false
	}
	s := r.ID + " " + r.Name
	return abPunishRe.MatchString(s) && !abPurgatoryRe.MatchString(s) && !abLimboRe.MatchString(s)
}

func abRealmsOf(c *content.Bundle, cosmo string) []*content.Realm {
	var out []*content.Realm
	for _, r := range c.Afterlife.Realms {
		if r.Cosmology == cosmo {
			out = append(out, r)
		}
	}
	return out
}

// abCosmoWith returns the Cosmology that has a Realm matching re ("" if none).
func abCosmoWith(c *content.Bundle, re *regexp.Regexp) string {
	for _, r := range c.Afterlife.Realms {
		if re.MatchString(r.ID + " " + r.Name) {
			return r.Cosmology
		}
	}
	return ""
}

func abIs(c *content.Bundle, realmID string, re *regexp.Regexp) bool {
	r := c.Afterlife.Realm(realmID)
	return r != nil && re.MatchString(r.ID+" "+r.Name)
}

// abJudge is one way to ask Judge for a Faith: a Territory and the Faith passed in.
type abJudge struct{ territory, faith string }

// abJudgesInto lists every (Territory, Faith) whose neutral Judgment lands in cosmo, keyed by the Faith Judge reports.
func abJudgesInto(c *content.Bundle, cosmo string) map[string]abJudge {
	out := map[string]abJudge{}
	for _, t := range c.World.Territories {
		for _, f := range content.FaithIDs {
			if f == "none" {
				continue
			}
			for _, age := range []int{40, 70} {
				v := engine.Judge(c, t.ID, f, false, 50, age, nil)
				if v == nil || v.Cosmology != cosmo {
					continue
				}
				key := v.Faith
				if key == "" {
					key = f
				}
				if _, ok := out[key]; !ok {
					out[key] = abJudge{t.ID, f}
				}
			}
		}
	}
	return out
}

// abDenomination finds the judge of the denomination matching re.
func abDenomination(judges map[string]abJudge, re *regexp.Regexp) (string, abJudge, bool) {
	keys := make([]string, 0, len(judges))
	for k := range judges {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		if re.MatchString(k) || re.MatchString(judges[k].faith) {
			return k, judges[k], true
		}
	}
	return "", abJudge{}, false
}

func abDeeds(kinds map[string]int) []engine.Deed {
	keys := make([]string, 0, len(kinds))
	for k := range kinds {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	var out []engine.Deed
	for _, k := range keys {
		for i := range kinds[k] {
			out = append(out, engine.Deed{Year: 1900 + i, Age: 20 + i, Kind: k, EventID: "probe"})
		}
	}
	return out
}

var abDarkKinds = map[string]bool{"theft": true, "violence": true, "fraud": true, "bribery": true}

// abDarkSets are dark Deed logs: heavy violence, heavy greed, and a dark base with three of every other Deed
// kind the content records (so repentance or confession Deeds, if the content adds them, are covered).
func abDarkSets(c *content.Bundle) [][]engine.Deed {
	sets := [][]engine.Deed{
		abDeeds(map[string]int{"violence": 8, "theft": 8}),
		abDeeds(map[string]int{"fraud": 6, "bribery": 6, "theft": 4}),
		abDeeds(map[string]int{"violence": 3, "theft": 3, "fraud": 2}),
	}
	for _, k := range c.Life.Deeds {
		if abDarkKinds[k] {
			continue
		}
		sets = append(sets, abDeeds(map[string]int{"violence": 3, "theft": 3, "fraud": 2, k: 3}))
	}
	return sets
}

type abVerdict struct {
	dev, age int
	deeds    int
	v        *engine.Verdict
}

// abGrid judges the Deed grid of the Underworld probe × Devotion × age for one judge.
func abGrid(c *content.Bundle, j abJudge, ages []int) []abVerdict {
	var out []abVerdict
	sets := append(uwDeedSets(c), abDarkSets(c)...)
	for _, deeds := range sets {
		for _, dev := range []int{0, 15, 30, 45, 60, 75, 90, 100} {
			for _, age := range ages {
				out = append(out, abVerdict{dev, age, len(deeds), engine.Judge(c, j.territory, j.faith, false, dev, age, deeds)})
			}
		}
	}
	return out
}

var abAdultAges = []int{20, 35, 50, 70, 90}

func TestAbrahamicNorseProbeChristianity(t *testing.T) {
	t.Parallel()
	c := uwLoad(t)
	christ := abCosmoWith(c, abPurgatoryRe)
	if christ == "" {
		t.Fatal("no Cosmology has a Purgatory Realm: Christianity is not written")
	}
	realms := abRealmsOf(c, christ)

	t.Run("realms_heaven_purgatory_limbo_tollhouses", func(t *testing.T) {
		for _, k := range []struct {
			kind string
			re   *regexp.Regexp
		}{{"Heaven", abHeavenRe}, {"Purgatory", abPurgatoryRe}, {"Hell", abHellRe}, {"Limbo", abLimboRe}} {
			if !slices.ContainsFunc(realms, func(r *content.Realm) bool { return k.re.MatchString(r.ID + " " + r.Name) }) {
				t.Errorf("Christian Cosmology %q has no %s Realm (Realms: %v)", christ, k.kind, uwIDs(realms))
			}
		}
	})

	t.Run("hell_nine_circles", func(t *testing.T) {
		depths := map[int]bool{}
		hells := 0
		for _, r := range realms {
			if r.Depth > 0 && !abPurgatoryRe.MatchString(r.ID+" "+r.Name) {
				depths[r.Depth] = true
			}
			if abHellRe.MatchString(r.ID+" "+r.Name) && !abPurgatoryRe.MatchString(r.ID+" "+r.Name) {
				hells++
			}
		}
		all := true
		for d := 1; d <= 9; d++ {
			all = all && depths[d]
		}
		if !all && hells < 9 {
			t.Errorf("Hell must have nine circles (Dante): depths %v, %d Hell Realms in %v", depths, hells, uwIDs(realms))
		}
	})

	judges := abJudgesInto(c, christ)
	if len(judges) == 0 {
		t.Fatalf("no Faith is judged into the Christian Cosmology %q", christ)
	}
	denoms := map[string]abJudge{}
	for _, d := range []struct {
		name string
		re   *regexp.Regexp
	}{{"catholic", abCatholicRe}, {"protestant", abProtestantRe}, {"orthodox", abOrthodoxRe}} {
		_, j, ok := abDenomination(judges, d.re)
		if !ok {
			t.Errorf("no %s denomination is judged into %q (Faiths judged there: %v)", d.name, christ, judges)
			continue
		}
		denoms[d.name] = j
	}
	grids := map[string][]abVerdict{}
	for n, j := range denoms {
		grids[n] = abGrid(c, j, abAdultAges)
	}

	t.Run("catholic_purgatory", func(t *testing.T) {
		g, ok := grids["catholic"]
		if !ok {
			t.Skip("no Catholic denomination")
		}
		lukewarm := false
		for _, x := range g {
			if abIs(c, x.v.Realm, abPurgatoryRe) && x.dev >= 15 && x.dev <= 60 {
				lukewarm = true
				break
			}
		}
		if !lukewarm {
			t.Errorf("no lukewarm Catholic adult (Devotion 15–60) is ever judged into Purgatory")
		}
	})

	t.Run("purgatory_catholics_only", func(t *testing.T) {
		// Only Faiths judged into the Christian Cosmology can reach its Purgatory.
		for _, j := range judges {
			for _, x := range abGrid(c, j, []int{1, 10, 35, 70}) {
				if !abIs(c, x.v.Realm, abPurgatoryRe) {
					continue
				}
				if !abCatholicRe.MatchString(x.v.Faith) && !abCatholicRe.MatchString(j.faith) {
					t.Fatalf("Faith %q (asked as %q in %s) is judged into Purgatory %q; only Catholics go there", x.v.Faith, j.faith, j.territory, x.v.Realm)
				}
			}
		}
	})

	t.Run("protestant_straight_to_heaven_or_hell", func(t *testing.T) {
		g, ok := grids["protestant"]
		if !ok {
			t.Skip("no Protestant denomination")
		}
		heaven, hell := false, false
		for _, x := range g {
			isHeaven := abIs(c, x.v.Realm, abHeavenRe) && !abIs(c, x.v.Realm, abPurgatoryRe)
			isHell := abIs(c, x.v.Realm, abHellRe) && !abIs(c, x.v.Realm, abPurgatoryRe) && !abIs(c, x.v.Realm, abLimboRe)
			if !isHeaven && !isHell {
				t.Fatalf("a Protestant adult (Devotion %d, age %d, %d Deeds) is judged into %q, neither Heaven nor Hell", x.dev, x.age, x.deeds, x.v.Realm)
			}
			heaven, hell = heaven || isHeaven, hell || isHell
		}
		if !heaven || !hell {
			t.Errorf("Protestant Judgment must reach both Heaven (%v) and Hell (%v)", heaven, hell)
		}
	})

	t.Run("orthodox_aerial_tollhouses", func(t *testing.T) {
		g, ok := grids["orthodox"]
		if !ok {
			t.Skip("no Orthodox denomination")
		}
		seen := false
		for _, x := range g {
			if abIs(c, x.v.Realm, abTollRe) || abTollRe.MatchString(x.v.Text) {
				seen = true
				break
			}
		}
		if !seen {
			t.Errorf("no Orthodox Judgment passes through the aerial toll-houses (neither the Realm nor the Judgment scene mentions them)")
		}
		for _, other := range []string{"catholic", "protestant"} {
			for _, x := range grids[other] {
				if abIs(c, x.v.Realm, abTollRe) {
					t.Errorf("a %s adult is judged into the Orthodox toll-houses %q", other, x.v.Realm)
					break
				}
			}
		}
	})

	t.Run("denominations_judge_differently", func(t *testing.T) {
		if len(denoms) < 3 {
			t.Skip("not all three denominations exist")
		}
		realmSet := func(g []abVerdict) string {
			m := map[string]bool{}
			for _, x := range g {
				m[x.v.Realm] = true
			}
			return strings.Join(uwKeys(m), ",")
		}
		cat, pro, ort := realmSet(grids["catholic"]), realmSet(grids["protestant"]), realmSet(grids["orthodox"])
		if cat == pro || cat == ort || pro == ort {
			t.Errorf("denominations reach the same Realms: Catholic {%s}, Protestant {%s}, Orthodox {%s}", cat, pro, ort)
		}
	})

	t.Run("deeds_and_devotion_shape_judgment", func(t *testing.T) {
		for n, j := range denoms {
			hellByDeeds, saveByDevotion := false, false
			for _, dev := range []int{0, 30, 60} {
				clean := engine.Judge(c, j.territory, j.faith, false, dev, 60, nil)
				for _, d := range abDarkSets(c) {
					dark := engine.Judge(c, j.territory, j.faith, false, dev, 60, d)
					if abIs(c, dark.Realm, abHellRe) && !abIs(c, clean.Realm, abHellRe) {
						hellByDeeds = true
					}
				}
			}
			for _, d := range abDarkSets(c) {
				low := engine.Judge(c, j.territory, j.faith, false, 0, 60, d)
				high := engine.Judge(c, j.territory, j.faith, false, 100, 60, d)
				if abIs(c, low.Realm, abHellRe) && !abIs(c, high.Realm, abHellRe) {
					saveByDevotion = true
				}
			}
			if !hellByDeeds {
				t.Errorf("%s: dark Deeds never turn a non-Hell verdict into Hell at the same Devotion", n)
			}
			if !saveByDevotion {
				t.Errorf("%s: no dark Life judged into Hell at Devotion 0 is saved by Devotion 100 (repentance/confession)", n)
			}
		}
	})

	t.Run("unbaptized_child_limbo", func(t *testing.T) {
		j, ok := denoms["catholic"]
		if !ok {
			t.Skip("no Catholic denomination")
		}
		for _, age := range []int{0, 1} {
			v := engine.Judge(c, j.territory, j.faith, false, 0, age, nil)
			if !abIs(c, v.Realm, abLimboRe) {
				t.Errorf("an unbaptized Catholic child (age %d, Devotion 0, no Deeds) is judged into %q, not Limbo", age, v.Realm)
			}
		}
		for n, g := range grids {
			for _, x := range g {
				if abIs(c, x.v.Realm, abLimboRe) && !abIs(c, x.v.Realm, abHellRe) {
					t.Errorf("a %s adult (age %d) is judged into Limbo %q, which is for children", n, x.age, x.v.Realm)
					break
				}
			}
		}
	})

	t.Run("dark_life_not_systematically_hell", func(t *testing.T) {
		ok := false
		for _, j := range denoms {
			for _, d := range abDarkSets(c) {
				for _, dev := range []int{0, 30, 60, 90, 100} {
					if v := engine.Judge(c, j.territory, j.faith, false, dev, 50, d); !abPunished(c, v.Realm) {
						ok = true
					}
				}
			}
		}
		if !ok {
			t.Errorf("every dark Christian Life goes to Hell whatever its Devotion (ADR 0002)")
		}
	})

	t.Run("role_ladders", func(t *testing.T) {
		var hellRole, heavenRole, purgRole *content.Role
		for _, r := range c.Afterlife.Roles {
			if r.Cosmology != christ {
				continue
			}
			top := r.Ranks[len(r.Ranks)-1]
			switch {
			case abLuciferRe.MatchString(top.ID + " " + top.Name):
				hellRole = r
			case abArchangelRe.MatchString(top.ID + " " + top.Name):
				heavenRole = r
			case abIs(c, r.Realm, abPurgatoryRe):
				purgRole = r
			}
		}
		rankHas := func(r *content.Role, re *regexp.Regexp) bool {
			return slices.ContainsFunc(r.Ranks[:len(r.Ranks)-1], func(k content.Rank) bool { return re.MatchString(k.ID + " " + k.Name) })
		}
		if hellRole == nil {
			t.Error("no Christian Role ladder tops out at Lucifer")
		} else {
			if len(hellRole.Ranks) < 5 {
				t.Errorf("Hell ladder %q has %d ranks, want damned soul → demon → duke → prince → Lucifer", hellRole.ID, len(hellRole.Ranks))
			}
			for _, k := range []struct {
				n  string
				re *regexp.Regexp
			}{{"demon", abDemonRe}, {"duke", abDukeRe}, {"prince", abPrinceRe}} {
				if !rankHas(hellRole, k.re) {
					t.Errorf("Hell ladder %q has no %s rank", hellRole.ID, k.n)
				}
			}
		}
		if heavenRole == nil {
			t.Error("no Christian Role ladder tops out at archangel")
		} else {
			if len(heavenRole.Ranks) < 3 {
				t.Errorf("Heaven ladder %q has %d ranks, want saved soul → guardian angel → archangel", heavenRole.ID, len(heavenRole.Ranks))
			}
			if !rankHas(heavenRole, abGuardianRe) {
				t.Errorf("Heaven ladder %q has no guardian angel rank", heavenRole.ID)
			}
		}
		if purgRole == nil {
			t.Error("no Role lives in Purgatory (the penitent soul)")
		} else {
			steps := 0
			for _, q := range purgRole.Quests {
				steps = max(steps, len(q.Steps))
			}
			if steps < 3 {
				t.Errorf("Purgatory Role %q has no atonement quest line of at least three steps", purgRole.ID)
			}
		}
	})
}

func TestAbrahamicNorseProbeIslamNorse(t *testing.T) {
	t.Parallel()
	c := uwLoad(t)

	t.Run("islam_realms_and_judgment", func(t *testing.T) {
		islam := abCosmoWith(c, abBarzakhRe)
		if islam == "" {
			t.Fatal("no Cosmology has a Barzakh Realm: Islam is not written")
		}
		realms := abRealmsOf(c, islam)
		for _, k := range []struct {
			n  string
			re *regexp.Regexp
		}{{"Jannah", abJannahRe}, {"Jahannam", abJahannamRe}} {
			if !slices.ContainsFunc(realms, func(r *content.Realm) bool { return k.re.MatchString(r.ID + " " + r.Name) }) {
				t.Errorf("Islamic Cosmology %q has no %s Realm (%v)", islam, k.n, uwIDs(realms))
			}
		}
		judges := abJudgesInto(c, islam)
		if len(judges) == 0 {
			t.Errorf("the muslim Faith is not judged into the Islamic Cosmology %q", islam)
		}
		reached := map[string]bool{}
		for _, j := range judges {
			for _, x := range abGrid(c, j, []int{5, 35, 70}) {
				reached[x.v.Realm] = true
			}
		}
		if len(reached) < 2 {
			t.Errorf("Islamic Judgment reaches only %v", uwKeys(reached))
		}
		var ladders []string
		for _, r := range c.Afterlife.Roles {
			if r.Cosmology == islam && len(r.Ranks) >= 2 && (abIs(c, r.Realm, abJannahRe) || abIs(c, r.Realm, abJahannamRe)) {
				ladders = append(ladders, r.Realm)
			}
		}
		jan := slices.ContainsFunc(ladders, func(id string) bool { return abIs(c, id, abJannahRe) && !abIs(c, id, abJahannamRe) })
		jah := slices.ContainsFunc(ladders, func(id string) bool { return abIs(c, id, abJahannamRe) })
		if !jan || !jah {
			t.Errorf("Islam needs one short ladder (≥ 2 ranks) in Jannah (%v) and one in Jahannam (%v)", jan, jah)
		}
	})

	t.Run("norse_realms_and_roles", func(t *testing.T) {
		norse := abCosmoWith(c, abValhallaRe)
		if norse == "" {
			t.Fatal("no Cosmology has a Valhalla Realm: Norse is not written")
		}
		realms := abRealmsOf(c, norse)
		if !slices.ContainsFunc(realms, func(r *content.Realm) bool { return abHelRe.MatchString(r.ID + " " + r.Name) }) {
			t.Errorf("Norse Cosmology %q has no Hel Realm (%v)", norse, uwIDs(realms))
		}
		valk, draugr := false, false
		for _, r := range c.Afterlife.Roles {
			if r.Cosmology != norse {
				continue
			}
			first, top := r.Ranks[0], r.Ranks[len(r.Ranks)-1]
			if abEinherjarRe.MatchString(first.ID+" "+first.Name) && abValkyrieRe.MatchString(top.ID+" "+top.Name) {
				valk = true
			}
			if slices.ContainsFunc(r.Ranks, func(k content.Rank) bool { return abDraugrRe.MatchString(k.ID + " " + k.Name) }) || abDraugrRe.MatchString(r.ID+" "+r.Name) {
				draugr = true
			}
		}
		if !valk {
			t.Error("no Norse ladder runs Einherjar → Valkyrie")
		}
		if !draugr {
			t.Error("no Norse draugr Role")
		}
		judges := abJudgesInto(c, norse)
		if len(judges) == 0 {
			t.Log("no Faith is judged into the Norse Cosmology (reached through Conversion or Anomaly only)")
			return
		}
		violent := abDeeds(map[string]int{"violence": 8, "theft": 4})
		for f, j := range judges {
			if v := engine.Judge(c, j.territory, j.faith, false, 30, 40, violent); !abIs(c, v.Realm, abValhallaRe) {
				t.Errorf("a violent Life of Faith %q is judged into %q, not Valhalla", f, v.Realm)
			}
		}
	})
}

// abCard is one card of the new Cosmologies with its player-facing strings.
type abCard struct {
	id   string
	meta content.CardMeta
	text []string
}

func TestAbrahamicNorseProbeContent(t *testing.T) {
	t.Parallel()
	c := uwLoad(t)
	cosmos := map[string]bool{}
	for _, re := range []*regexp.Regexp{abPurgatoryRe, abBarzakhRe, abValhallaRe} {
		if id := abCosmoWith(c, re); id != "" {
			cosmos[id] = true
		}
	}
	if len(cosmos) < 3 {
		t.Fatalf("the Christian, Islamic and Norse Cosmologies are not all written (found %v)", uwKeys(cosmos))
	}
	realmIn := map[string]bool{}
	for _, r := range c.Afterlife.Realms {
		if cosmos[r.Cosmology] {
			realmIn[r.ID] = true
		}
	}
	var cards []abCard
	for _, e := range c.Events {
		if !slices.ContainsFunc(e.Realms, func(id string) bool { return realmIn[id] }) {
			continue
		}
		txt := []string{e.Title, e.Text}
		for _, o := range e.Outcomes {
			txt = append(txt, o.Text)
		}
		for _, ch := range e.Choices {
			txt = append(txt, ch.Label)
			for _, o := range ch.Outcomes {
				txt = append(txt, o.Text)
			}
		}
		cards = append(cards, abCard{"event " + e.ID, e.CardMeta, txt})
	}
	var roles []*content.Role
	for _, r := range c.Afterlife.Roles {
		if !cosmos[r.Cosmology] {
			continue
		}
		roles = append(roles, r)
		for _, q := range r.Quests {
			for _, s := range q.Steps {
				txt := []string{s.Title, s.Text}
				for _, ch := range s.Choices {
					txt = append(txt, ch.Label, ch.Text)
				}
				cards = append(cards, abCard{"quest " + r.ID + "/" + q.ID + "/" + s.ID, s.CardMeta, txt})
			}
		}
		for _, cr := range r.Crossings {
			txt := []string{cr.Title, cr.Text, cr.FigureText, cr.RefusedText}
			for _, ch := range cr.Choices {
				txt = append(txt, ch.Label, ch.Text)
			}
			cards = append(cards, abCard{"crossing " + r.ID + "/" + cr.ID, cr.CardMeta, txt})
		}
	}

	t.Run("at_least_120_cards", func(t *testing.T) { // the phase-6 wave shipped about 150; later waves only add
		if n := len(cards); n < 120 {
			t.Errorf("the Christian, Islamic and Norse Cosmologies hold %d cards (events, quest steps, crossings), want at least 120", n)
		}
	})

	// Cards are written as draft; the AI pass and human review may move them on (checked, reviewed).
	t.Run("cards_draft_with_scene_tags", func(t *testing.T) {
		var bad []string
		for _, cd := range cards {
			if st := cd.meta.Status; (st != "draft" && st != "checked" && st != "reviewed") || len(cd.meta.Scene) == 0 {
				bad = append(bad, fmt.Sprintf("%s (status %q, scene %v)", cd.id, cd.meta.Status, cd.meta.Scene))
			}
		}
		if len(bad) > 0 {
			t.Errorf("%d new cards lack a valid status (draft, checked, reviewed) or scene tags, e.g. %v", len(bad), bad[:min(5, len(bad))])
		}
	})

	t.Run("sensitive_religious_figures", func(t *testing.T) {
		figure := regexp.MustCompile(`Thiên Chúa|Đức Chúa|Chúa Giê-?su|Chúa Trời|Chúa Ki-?tô|Giê-?su|Jesus|Đức Mẹ|Allah|Muhammad|Mô-?ha-?mét|Lucifer|Lu-?xi-?phe|Lu-?xi-?phơ|Sa-?tan|Odin|Ô-?đin|Thor|Heimdall|Baldr|Nữ thần Hel`)
		var bad []string
		for _, cd := range cards {
			if !cd.meta.Sensitive && figure.MatchString(strings.Join(cd.text, " ")) {
				bad = append(bad, cd.id)
			}
		}
		if len(bad) > 0 {
			t.Errorf("%d cards name a religious figure but are not sensitive: %v", len(bad), bad[:min(8, len(bad))])
		}
	})

	t.Run("vietnamese_text_rules", func(t *testing.T) {
		texts := map[string][]string{}
		for _, cd := range cards {
			texts[cd.id] = cd.text
		}
		for _, r := range c.Afterlife.Realms {
			if cosmos[r.Cosmology] {
				texts["realm "+r.ID] = []string{r.Name, r.Text}
			}
		}
		for _, r := range roles {
			txt := []string{r.Name, r.Text, r.Reign.Text, r.Reign.AbideText, r.Reign.Overthrow.Text}
			for _, k := range r.Ranks {
				txt = append(txt, k.Name, k.Text)
			}
			texts["role "+r.ID] = txt
		}
		for _, j := range c.Afterlife.Judgments {
			if cosmos[j.Cosmology] {
				for i, rule := range j.Rules {
					texts[fmt.Sprintf("judgment %v #%d", j.Faiths, i)] = []string{rule.Text}
				}
			}
		}
		oldTone := regexp.MustCompile(`(^|[^\p{L}])(\p{L}*?)(o[àáảãạèéẻẽẹ]|u[ỳýỷỹỵ])([^\p{L}]|$)`)
		english := regexp.MustCompile(`\b(Health|Happiness|Relationships|Knowledge|Wealth|Power|Renown|Heat|Devotion|Legacy|Deeds?|Karma|Scholarship|Commerce|Combat|Craft|Persuasion|Deception|Stealth|Spirituality)\b`)
		rape := regexp.MustCompile(`(?i)(^|[^\p{L}])hiếp`)
		okRape := regexp.MustCompile(`(?i)(ăn|uy|ức) hiếp`)
		var bad []string
		for id, txt := range texts {
			for _, s := range txt {
				for _, m := range oldTone.FindAllStringSubmatch(s, -1) {
					if !strings.HasSuffix(strings.ToLower(m[2]), "q") {
						bad = append(bad, fmt.Sprintf("%s: old tone-mark style %q", id, strings.TrimSpace(m[0])))
					}
				}
				if m := english.FindString(s); m != "" {
					bad = append(bad, fmt.Sprintf("%s: English word %q in Vietnamese text", id, m))
				}
				if rape.MatchString(okRape.ReplaceAllString(s, "")) {
					bad = append(bad, fmt.Sprintf("%s: 'hiếp'", id))
				}
			}
		}
		slices.Sort(bad)
		if len(bad) > 0 {
			t.Errorf("%d Vietnamese text problems, e.g. %v", len(bad), bad[:min(8, len(bad))])
		}
	})

	t.Run("quests_and_crossings_per_role", func(t *testing.T) {
		for _, r := range roles {
			if len(r.Quests) == 0 || len(r.Crossings) == 0 {
				t.Errorf("Role %q has %d quests and %d crossings, want at least one of each", r.ID, len(r.Quests), len(r.Crossings))
			}
		}
	})

	t.Run("roles_taken_up_at_judgment", func(t *testing.T) {
		seen := map[string]bool{}
		judged := map[string]bool{}
		for co := range cosmos {
			for _, j := range abJudgesInto(c, co) {
				judged[co] = true
				for _, x := range abGrid(c, j, []int{0, 5, 20, 35, 50, 70, 90}) {
					seen[x.v.Role] = true
				}
			}
		}
		for _, r := range roles {
			if !judged[r.Cosmology] {
				continue // a Cosmology reached only through Conversion or Anomaly
			}
			if !seen[r.ID] {
				t.Errorf("Role %q is never taken up by any Judgment over Faith × Deeds × Devotion × age", r.ID)
			}
		}
	})
}

func newProbeRand(seed uint64) *rand.Rand { return rand.New(rand.NewPCG(seed, 91)) }

func TestAbrahamicNorseProbePlayedSouls(t *testing.T) {
	t.Parallel()
	c := uwLoad(t)
	christ := abCosmoWith(c, abPurgatoryRe)
	if christ == "" {
		t.Fatal("no Cosmology has a Purgatory Realm: Christianity is not written")
	}
	realmIn := map[string]bool{}
	for _, r := range abRealmsOf(c, christ) {
		realmIn[r.ID] = true
	}
	cardRealm := map[string]bool{}
	for _, e := range c.Events {
		if slices.ContainsFunc(e.Realms, func(id string) bool { return realmIn[id] }) {
			cardRealm[e.ID] = true
		}
	}
	judged, visited := 0, map[string]bool{}
	faiths := map[string]bool{}
	cards := 0
	for i, seed := 0, uint64(5200); seed < 5200+48; seed, i = seed+1, i+1 {
		terr := []string{"uk", "usa", "russia"}[i%3]
		s, err := engine.StartSoul(c, seed, engine.Birth{Year: 1860 + int(seed%120), Territory: terr})
		if err != nil {
			t.Fatalf("StartSoul(%d, %s): %v", seed, terr, err)
		}
		p := &uwPlay{t: t, c: c, s: s, rng: newProbeRand(seed)}
		p.life()
		if s.Stage() != engine.StageJudgment {
			continue
		}
		v := s.Verdict()
		if !p.judgment() || v.Cosmology != christ {
			continue
		}
		judged++
		faiths[v.Faith] = true
		visited[v.Realm] = true
		p.afterlife(40, true, func(y engine.Year) {
			visited[y.RealmID] = true
			if y.Decision != nil && cardRealm[y.Decision.EventID] {
				cards++
			}
			for _, e := range y.Entries {
				if cardRealm[e.EventID] {
					cards++
				}
			}
		})
	}
	if judged < 15 {
		t.Fatalf("only %d of 48 Souls born in the UK, USA and Russia reached the Christian Cosmology %q", judged, christ)
	}
	if len(visited) < 3 {
		t.Errorf("played Christian Souls visited only %v", uwKeys(visited))
	}
	if cards < 10 {
		t.Errorf("played Christian Afterlives drew only %d Christian cards", cards)
	}
	t.Logf("%d Souls judged into %q by Faiths %v, Realms visited %v, %d cards", judged, christ, uwKeys(faiths), uwKeys(visited), cards)
}
