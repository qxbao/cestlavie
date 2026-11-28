// Loại đầu vào: dịch tả, bệnh lao, thời chiến, tai nạn giao thông, ung thư, tử vong sơ sinh, hút thuốc và không hút, uống rượu, thuốc phiện, cờ bạc, quân nhân và dân thường, tử trận theo Ásatrú, chết oan khi còn trẻ qua Thập Điện, nguồn dữ liệu tử vong
//go:build slow

package engine_test

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

var (
	deathCholera = regexp.MustCompile(`(?i)(^|[^\p{L}])tả($|[^\p{L}])`)
	deathTB      = regexp.MustCompile(`(?i)bệnh lao|lao phổi|(^|[^\p{L}])lao[.。]?$`)
	deathCancer  = regexp.MustCompile(`(?i)ung thư|ác tính`)
	deathWar     = regexp.MustCompile(`(?i)tử trận|chiến tranh|chiến trường|giao tranh|trận mạc|bom đạn|binh đao`)
	deathRoad    = regexp.MustCompile(`(?i)giao thông|đụng xe|xe đâm|xe tông|va chạm xe|tai nạn xe|tai nạn đường bộ|xe cộ`)
	deathTobacco = regexp.MustCompile(`(?i)ung thư|tắc nghẽn phổi|khí phế thũng|bệnh phổi|tim mạch|nhồi máu|đột quỵ|hút thuốc|suy hô hấp`)
	deathUnjust  = regexp.MustCompile(`(?i)bị giết|sát hại|án oan|tử trận|chiến tranh|giao tranh|bom đạn|tai nạn|đắm đò|chết đuối`)
)

type deathProbeSample struct {
	year, age int
	line      string
	habit     bool
	job       string
	violence  bool
	merit     int
	devotion  int
	verdict   engine.Verdict
}

// Play through the same public choices and work actions used by the client. The cutoff limits the
// observation window, so a later death of a wartime birth cannot count as a wartime death.
func deathProbePlay(t *testing.T, c *content.Bundle, seed uint64, birth engine.Birth, cutoff int, habit, job string) deathProbeSample {
	t.Helper()
	soul, err := engine.StartSoul(c, seed, birth)
	if err != nil {
		t.Fatal(err)
	}
	life := soul.Life()
	for range 300 {
		for _, year := range soul.Advance() {
			if year.Year > cutoff {
				return deathProbeSample{}
			}
			if !year.Died {
				continue
			}
			sample := deathProbeSample{year: year.Year, age: year.Age, devotion: year.Stats.Devotion}
			for _, line := range year.Entries {
				if line.EventID == "death" {
					sample.line = strings.TrimSpace(line.Title + " " + line.Text)
				}
			}
			if habit != "" {
				sample.habit = slices.ContainsFunc(life.Investments().Habits, func(h engine.HabitHolding) bool { return h.ID == habit })
			}
			sample.job = life.Occupation().ID
			for _, deed := range life.Deeds() {
				switch deed.Kind {
				case "violence":
					sample.violence = true
				case "charity", "devotion", "service":
					sample.merit++
				}
			}
			if v := soul.Verdict(); v != nil {
				sample.verdict = *v
			}
			return sample
		}
		card := soul.Pending()
		if card == nil || life.Year() > cutoff {
			return deathProbeSample{}
		}
		if job != "" && life.Occupation().ID != job && life.Age() >= 18 {
			jobs, _ := life.WorkOptions()
			if slices.ContainsFunc(jobs, func(o engine.JobOffer) bool { return o.ID == job }) {
				if _, err := soul.ApplyWorkAction(engine.WorkAction(life.Year(), "apply", job)); err != nil {
					t.Fatal(err)
				}
				if soul.Pending() == nil {
					continue
				}
			}
		}
		if habit != "" && life.Age() >= 18 {
			view := life.Investments()
			if !slices.ContainsFunc(view.Habits, func(h engine.HabitHolding) bool { return h.ID == habit }) {
				for _, option := range view.Options {
					if option.ID == "start_"+habit && option.Affordable {
						if _, err := soul.Choose(option.ChoiceID); err != nil {
							t.Fatal(err)
						}
						break
					}
				}
			}
		}
		choice := card.Choices[0].ID
		if card.EventID == content.JobOfferID {
			choice = content.JobDeclineID
		}
		if strings.Contains(card.EventID, "atheism") {
			for _, option := range card.Choices {
				if option.ID == "hold" || option.ID == "retreat" {
					choice = option.ID
					break
				}
			}
		}
		if _, err := soul.Choose(choice); err != nil {
			t.Fatal(err)
		}
	}
	t.Fatalf("seed %d did not finish the requested observation window", seed)
	return deathProbeSample{}
}

type deathProbeRate struct{ hits, total int }

func (r deathProbeRate) share() float64 { return float64(r.hits) / float64(r.total) }

func deathProbeRateFor(samples []deathProbeSample, from, to, minAge int, cause *regexp.Regexp) deathProbeRate {
	var r deathProbeRate
	for _, sample := range samples {
		if sample.year >= from && sample.year <= to && sample.age >= minAge {
			r.total++
			if cause.MatchString(sample.line) {
				r.hits++
			}
		}
	}
	return r
}

func deathProbeCohort(t *testing.T, c *content.Bundle, territory string, bornFrom, bornTo, until, n int) []deathProbeSample {
	t.Helper()
	samples := make([]deathProbeSample, 0, n)
	for i := range n {
		birth := engine.Birth{Year: bornFrom + i%(bornTo-bornFrom+1), Territory: territory}
		samples = append(samples, deathProbePlay(t, c, uint64(i+1), birth, until, "", ""))
	}
	return samples
}

func TestDeathCauseTerritoryEra(t *testing.T) {
	// The cause mix comes from the world data, not from cards: the fixture catalogue (ADR 0014) keeps shipped cards
	// and Moments out of the cohorts.
	c := loadFixture(t)
	oldUK := deathProbeCohort(t, c, "uk", 1850, 1890, 1910, 800)
	modernUS := deathProbeCohort(t, c, "usa", 1920, 1995, 2020, 2500)
	for _, disease := range []struct {
		name  string
		cause *regexp.Regexp
	}{
		{"dich_ta", deathCholera},
		{"benh_lao", deathTB},
	} {
		t.Run(disease.name, func(t *testing.T) {
			old := deathProbeRateFor(oldUK, 1850, 1910, 0, disease.cause)
			modern := deathProbeRateFor(modernUS, 1999, 2020, 0, disease.cause)
			if old.total < 100 || modern.total < 100 || old.hits < 2 || old.share() <= modern.share() {
				t.Errorf("%s should be more common in early Britain than modern USA: %d/%d versus %d/%d", disease.name, old.hits, old.total, modern.hits, modern.total)
			}
		})
	}
	t.Run("tai_nan_giao_thong", func(t *testing.T) {
		old := deathProbeRateFor(oldUK, 1850, 1885, 0, deathRoad)
		modern := deathProbeRateFor(modernUS, 1999, 2020, 0, deathRoad)
		if modern.hits < 2 || old.share() > modern.share() {
			t.Errorf("road crashes should appear in the modern mix and be rarer before mass motorisation: %d/%d versus %d/%d", old.hits, old.total, modern.hits, modern.total)
		}
	})
	t.Run("ung_thu", func(t *testing.T) {
		// NCHS, Deaths: Final Data for 2019 (NVSR 70(8)), gives malignant neoplasms
		// about 21% of US deaths. Use a broad band for the simulated cohort's age mix.
		modern := deathProbeRateFor(modernUS, 1999, 2020, 0, deathCancer)
		if modern.total < 100 || modern.share() < 0.08 || modern.share() > 0.38 {
			t.Errorf("modern USA cancer deaths %d/%d, want a share within 8–38%%", modern.hits, modern.total)
		}
	})
	t.Run("tu_vong_so_sinh", func(t *testing.T) {
		seen := false
		for _, sample := range oldUK {
			if sample.year != 0 && sample.age == 0 {
				seen = true
				if !deathProbeCause.MatchString(sample.line) {
					t.Fatalf("newborn death in %d has no visible cause: %q", sample.year, sample.line)
				}
			}
		}
		if !seen {
			t.Fatal("historical cohort contained no newborn deaths")
		}
	})
	t.Run("thoi_chien", func(t *testing.T) {
		war := deathProbeCohort(t, c, "russia", 1875, 1926, 1945, 2000)
		otherTerritory := deathProbeCohort(t, c, "usa", 1875, 1926, 1945, 2000)
		peace := deathProbeCohort(t, c, "russia", 1895, 1946, 1965, 2000)
		affected := deathProbeRateFor(war, 1941, 1945, 15, deathWar)
		for _, other := range []struct {
			label   string
			samples []deathProbeSample
			from    int
		}{
			{"USA 1941–1945", otherTerritory, 1941},
			{"Russia 1961–1965", peace, 1961},
		} {
			comparison := deathProbeRateFor(other.samples, other.from, other.from+4, 15, deathWar)
			if affected.hits < 2 || comparison.total == 0 || affected.share() <= comparison.share() {
				t.Errorf("wartime Russia should show a larger war share than %s: %d/%d versus %d/%d", other.label, affected.hits, affected.total, comparison.hits, comparison.total)
			}
		}
	})
	t.Run("nguon_du_lieu_tu_vong", func(t *testing.T) {
		raw, err := os.ReadFile("../../../docs/data-sources.md")
		if err != nil {
			t.Fatal(err)
		}
		mentions := regexp.MustCompile(`(?i)causes?[ -]of[ -]death|death[ -]causes?|cause[- ]specific mortality`)
		section := mentions.FindIndex(raw)
		if section == nil {
			t.Error("the World data sources document does not describe sources for the cause-of-death series")
			return
		}
		document := string(raw)
		start := 0
		if previousParagraph := strings.LastIndex(document[:section[0]], "\n\n"); previousParagraph >= 0 {
			start = previousParagraph + 2
		}
		end := strings.Index(document[section[1]:], "\n## ")
		if end < 0 {
			end = len(document) - section[1]
		}
		if references := document[start : section[1]+end]; !strings.Contains(references, "https://") &&
			!strings.Contains(references, "http://") && !strings.Contains(references, ".yml") {
			t.Error("the documented cause-of-death series is missing a source reference or a path to its data anchors")
		}
	})
}

func TestDeathCauseHabitsAndJudgment(t *testing.T) {
	c, err := content.Load(os.DirFS("../../../content"))
	if err != nil {
		t.Fatal(err)
	}
	t.Run("hut_thuoc_va_khong_hut", func(t *testing.T) {
		birth := engine.Birth{Year: 1940, Territory: "usa"}
		var exposed, control deathProbeRate
		for i := uint64(1); i <= 450; i++ {
			smoker := deathProbePlay(t, c, i, birth, 2030, "tobacco", "")
			if !smoker.habit || smoker.age < 35 {
				continue
			}
			nonsmoker := deathProbePlay(t, c, i, birth, 2030, "", "")
			if nonsmoker.age < 35 {
				continue
			}
			exposed.total++
			control.total++
			if deathTobacco.MatchString(smoker.line) {
				exposed.hits++
			}
			if deathTobacco.MatchString(nonsmoker.line) {
				control.hits++
			}
		}
		if exposed.total < 100 || exposed.hits <= control.hits {
			t.Errorf("smokers should die more often from smoking-linked causes: %d/%d versus %d/%d", exposed.hits, exposed.total, control.hits, control.total)
		}
	})
	for _, habit := range []struct {
		name, id, territory string
		year                int
	}{
		{"uong_ruou", "alcohol", "uk", 1920},
		{"thuoc_phien", "opium", "china", 1900},
		{"co_bac", "gambling", "vietnam_south", 1930},
	} {
		t.Run(habit.name, func(t *testing.T) {
			birth := engine.Birth{Year: habit.year, Territory: habit.territory}
			for i := uint64(1); i <= 80; i++ {
				sample := deathProbePlay(t, c, i, birth, birth.Year+110, habit.id, "")
				if sample.habit {
					if !deathProbeCause.MatchString(sample.line) {
						t.Errorf("death with Habit %s has no cause on its death line: %q", habit.id, sample.line)
					}
					return
				}
			}
			t.Fatalf("no completed Life took up the Habit %s", habit.id)
		})
	}
	t.Run("quan_nhan_va_dan_thuong", func(t *testing.T) {
		// A fixture (ADR 0014): one plain decision every year is the whole catalogue, so every Life gets the chance
		// to apply for army service at 18 and the comparison does not shrink as shipped cards dilute the draws.
		files := shippedContent(t)
		for name := range milestoneFiles {
			delete(files, name)
		}
		yearly := fixtureBundle(t, files, fstest.MapFS{"events/fx_year.yml": {Data: []byte(`- id: fx_year
  status: draft
  title: Một năm
  text: Một năm nữa trôi qua.
  when: age >= 16
  weight: 1
  choices:
    - id: go_on
      label: Sống tiếp
      outcomes:
        - { weight: 1, text: Năm ấy trôi qua. }
`)}})
		yearly.Life.EventChance = 1
		birth := engine.Birth{Year: 1915, Territory: "russia"}
		var soldiers, civilians deathProbeRate
		for i := uint64(1); i <= 6000; i++ {
			for _, job := range []string{"army_service", ""} {
				sample := deathProbePlay(t, yearly, i, birth, 1945, "", job)
				if sample.year < 1941 || (sample.job == "army_service") != (job == "army_service") {
					continue
				}
				rate := &civilians
				if job != "" {
					rate = &soldiers
				}
				rate.total++
				if deathWar.MatchString(sample.line) {
					rate.hits++
				}
			}
		}
		// 6,000 Lives give about 130 soldiers and 200 civilians who died in 1941–45 (47% against 37% in war).
		if soldiers.total < 50 || civilians.total < 50 || soldiers.share() <= civilians.share() {
			t.Errorf("Occupation should increase wartime combat deaths for soldiers: %d/%d versus %d/%d", soldiers.hits, soldiers.total, civilians.hits, civilians.total)
		}
	})
	t.Run("tu_tran_theo_Asatru", func(t *testing.T) {
		// Keep the shipped Conversion and Judgment rules. A short event deck makes it practical
		// to find wartime Ásatrú deaths with no Deeds that independently qualify for Valhalla.
		campaign := *c
		conversion := c.Event("conversion_asatru")
		if conversion == nil {
			t.Fatal("missing the Ásatrú Conversion card")
		}
		campaign.Events = []*content.Event{conversion}
		birth := engine.Birth{Year: 1915, Territory: "russia"}
		battle, ordinary := false, false
		norse, warDeaths := 0, 0
		for i := uint64(1); i <= 1000 && !(battle && ordinary); i++ {
			sample := deathProbePlay(t, &campaign, i, birth, 1945, "", "")
			if sample.verdict.Cosmology != "norse" || sample.violence || (sample.devotion >= 70 && sample.merit >= 4) {
				continue
			}
			norse++
			if deathWar.MatchString(sample.line) {
				warDeaths++
				battle = battle || sample.verdict.Realm == "valhalla"
			} else if !deathUnjust.MatchString(sample.line) && deathProbeCause.MatchString(sample.line) {
				ordinary = ordinary || sample.verdict.Realm == "hel"
			}
		}
		if !battle || !ordinary {
			t.Errorf("among %d otherwise ineligible Norse deaths (%d in war), want a battle death reaching Valhalla (%v) and a natural death reaching Hel (%v)", norse, warDeaths, battle, ordinary)
		}
	})
	t.Run("chet_oan_khi_con_tre", func(t *testing.T) {
		birth := engine.Birth{Year: 1945, Territory: "vietnam_south"}
		for i := uint64(1); i <= 550; i++ {
			sample := deathProbePlay(t, c, i, birth, 1974, "", "")
			if sample.verdict.Cosmology == "underworld" && deathUnjust.MatchString(sample.line) && sample.verdict.Realm == "wrongly_dead" {
				return
			}
		}
		t.Error("no early unjust death judged by the Ten Courts reached Uổng Tử Thành")
	})
}
