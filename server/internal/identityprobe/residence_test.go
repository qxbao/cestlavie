// Loại đầu vào: rural Residence, urban Residence, historical Territory-year, contemporary Territory-year, projected Territory-year, 1954 North-to-South migration, illegal boat migration, contract labour to Cochinchina, contract labour to New Caledonia, Irish emigration, migration by move spend, origin and destination history briefs, brief gating ADR

package identityprobe_test

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/seedsearch"
)

type observedResidence struct {
	territory string
	setting   string
}

// Read the added public record through the same field-or-accessor adapter as
// the birth probe, so the starting revision can run this test too.
func residenceOf(l *engine.Life) observedResidence {
	view := reflect.ValueOf(l)
	r := output(view, "Residence", "CurrentResidence")
	if r.Kind() == reflect.Pointer && r.IsNil() {
		return observedResidence{}
	}
	setting := strings.ToLower(label(r))
	if setting != "urban" && setting != "rural" {
		setting = label(output(r, "Kind", "Type", "Setting", "Settlement", "Area", "Class"))
	}
	if setting == "" {
		if urban := output(r, "Urban", "IsUrban"); urban.Kind() == reflect.Bool {
			setting = "rural"
			if urban.Bool() {
				setting = "urban"
			}
		}
	}
	territory := label(output(r, "Territory", "TerritoryID"))
	if territory == "" {
		territory = label(output(view, "ResidenceTerritory", "CurrentTerritory", "TerritoryOfResidence"))
	}
	return observedResidence{territory, strings.ToLower(setting)}
}

func urbanShare(row *content.TerritoryYear) (float64, bool) {
	v := output(reflect.ValueOf(row), "UrbanShare", "Urbanisation", "Urbanization", "Urban", "UrbanPopulationShare", "UrbanisationRate", "UrbanizationRate", "UrbanRate", "UrbanPercent")
	if n := output(v, "V", "Value"); n.IsValid() {
		v = n
	}
	if !v.CanFloat() {
		return 0, false
	}
	p := v.Float()
	if p > 1 && p <= 100 {
		p /= 100
	}
	return p, p >= 0 && p <= 1
}

func TestResidenceBirthCohorts(t *testing.T) {
	c := identityContent(t)
	counts := make(map[string]int)
	for _, cohort := range []struct {
		kind string
		year int
	}{
		{"historical Territory-year", 1880},
		{"contemporary Territory-year", 2015},
		{"projected Territory-year", 2070},
	} {
		t.Run(cohort.kind, func(t *testing.T) {
			for _, territory := range c.World.Territories {
				p, ok := urbanShare(territory.At(cohort.year))
				if !ok {
					t.Errorf("%s in %d has no valid public urbanisation share", territory.ID, cohort.year)
					continue
				}
				// In the World Bank 2015 series, about 81% of the USA and 33% of India is urban.
				if cohort.year == 2015 && ((territory.ID == "usa" && p < .70) || (territory.ID == "india" && p > .45)) {
					t.Errorf("%s in 2015: urban share %.3f is outside the broad historical range", territory.ID, p)
				}
				b := engine.Birth{Territory: territory.ID, Year: cohort.year}
				const sample = 1024
				urban := 0
				for seed := uint64(1); seed <= sample; seed++ {
					r := residenceOf(startBirth(t, c, seed, b))
					if r.territory != b.Territory || (r.setting != "rural" && r.setting != "urban") {
						t.Fatalf("%s in %d, seed %d: invalid birth Residence %+v", territory.ID, cohort.year, seed, r)
					}
					counts[r.setting]++
					if r.setting == "urban" {
						urban++
					}
				}
				got := float64(urban) / sample
				tolerance := max(.015, 5*math.Sqrt(p*(1-p)/sample))
				if math.Abs(got-p) > tolerance {
					t.Errorf("%s in %d: %d/%d urban births (%.3f), published share %.3f ± %.3f", territory.ID, cohort.year, urban, sample, got, p, tolerance)
				}
			}
		})
	}
	for _, setting := range []string{"rural", "urban"} {
		t.Run(setting+" Residence", func(t *testing.T) {
			if counts[setting] == 0 {
				t.Errorf("no Life recorded %s Residence in the sampled cohorts", setting)
			}
		})
	}
}

type migrationCohort struct {
	kind, destination  string
	origins            []string
	birth, first, last int
	illegal            bool
	history            bool
}

var (
	boatPassage    = regexp.MustCompile(`(?i)(boat|sea passage|thuyền|tàu|ghe|vượt biển|vượt biên|ra khơi)`)
	contractLabour = regexp.MustCompile(`(?i)(contract|labou?r|plantation|hợp đồng|đồn điền|tuyển phu|mộ phu|lao động|cao su|chân phu)`)
)

func TestResidenceMigrationByCard(t *testing.T) {
	c := identityContent(t)
	for _, route := range []migrationCohort{
		{"1954 North-to-South migration/origin and destination history briefs", "vietnam_south", []string{"vietnam_north"}, 1929, 1954, 1956, false, true},
		{"illegal boat migration", "", []string{"vietnam_south", "vietnam_south_central"}, 1952, 1975, 1995, true, false},
		{"contract labour to Cochinchina", "vietnam_south", []string{"vietnam_north", "vietnam_north_central"}, 1900, 1915, 1945, false, false},
		{"contract labour to New Caledonia", "new_caledonia", []string{"vietnam_north", "vietnam_north_central"}, 1900, 1915, 1945, false, false},
		{"Irish emigration", "usa", []string{"ireland"}, 1850, 1865, 1900, false, false},
	} {
		t.Run(route.kind, func(t *testing.T) {
			if route.destination != "" && !knownResidenceTerritory(c, route.destination) {
				t.Skipf("%s has no Territory in the world catalogue", route.destination)
			}
			for _, origin := range route.origins {
				if !knownResidenceTerritory(c, origin) {
					t.Skipf("%s has no Territory in the world catalogue", origin)
				}
				b := engine.Birth{Territory: origin, Year: route.birth}
				if residenceOf(startBirth(t, c, 1, b)).territory == "" {
					t.Fatal("no public Residence to observe before taking a migration card")
				}
				// A migration card is one draw among the whole catalogue of its Territory and years: search the
				// seeds in parallel for the first Life that takes it (ADR 0014), as the route grows rarer with content.
				if _, ok := seedsearch.First(1, 8192, func(seed uint64) bool { return playMigrationCard(t, c, b, seed, route) }); ok {
					return
				}
			}
			t.Errorf("no replay from %v during %d–%d demonstrated %s", route.origins, route.first, route.last, route.kind)
		})
	}
}

func playMigrationCard(t *testing.T, c *content.Bundle, b engine.Birth, seed uint64, route migrationCohort) bool {
	t.Helper()
	l := startBirth(t, c, seed, b)
	var log []string
	pick := rand.New(rand.NewPCG(seed, 173))
	for l.Status() != engine.Dead && l.Year() <= route.last {
		years := l.Advance()
		d := l.Pending()
		if d == nil || len(d.Choices) == 0 || len(years) == 0 {
			break
		}
		year := years[len(years)-1].Year
		if year > route.last {
			break
		}
		choice := d.Choices[pick.IntN(len(d.Choices))]
		before := residenceOf(l)
		_, err := l.Choose(choice.ID)
		if err != nil {
			t.Fatalf("seed %d, card %s: %v", seed, d.EventID, err)
		}
		log = append(log, choice.ID)
		after := residenceOf(l)
		card := c.Event(d.EventID)
		if year < route.first || before.territory != b.Territory || after.territory == before.territory || card == nil {
			continue
		}
		if route.destination != "" && after.territory != route.destination {
			return false
		}
		prose := strings.Join([]string{card.ID, d.Title, d.Text, choice.Label}, " ")
		if route.illegal && (!boatPassage.MatchString(prose) || strings.HasPrefix(after.territory, "vietnam_") || !hasMigrationRisk(card, choice)) {
			return false
		}
		if strings.HasPrefix(route.kind, "contract labour") && !contractLabour.MatchString(prose) {
			return false
		}
		replayed := replayMovedResidence(t, c, b, seed, log, l)
		return !route.history || historyFollowsResidence(t, c, seed, l, replayed)
	}
	return false
}

func hasMigrationRisk(card *content.Event, choice engine.ChoiceOption) bool {
	switch choice.Risk {
	case engine.RiskMedium, engine.RiskHigh, engine.RiskReckless:
		return true
	}
	// A low-risk label can still represent a nonzero chance of a bad outcome.
	for _, option := range card.Choices {
		if option.ID != choice.ID {
			continue
		}
		for _, outcome := range option.Outcomes {
			if outcome.Bad && outcome.Weight > 0 {
				return true
			}
		}
	}
	return false
}

var moveSpend = regexp.MustCompile(`(?i)(\bmove\b|migrat|relocat|mov(e|ing)[_: -]|chuyển (nhà|chỗ ở|nơi ở|đến|vùng)|dọn (nhà|đến)|dời chỗ ở|di cư)`)

func TestResidenceMoveSpend(t *testing.T) {
	c := identityContent(t)
	t.Run("migration by move spend", func(t *testing.T) {
		for _, origin := range []string{"vietnam_south", "uk", "usa"} {
			b := engine.Birth{Territory: origin, Year: 1970}
			if residenceOf(startBirth(t, c, 1, b)).territory == "" {
				t.Fatal("no public Residence to observe before buying a move")
			}
			for seed := uint64(1); seed <= 64; seed++ {
				if playMoveSpend(t, c, b, seed) {
					return
				}
			}
		}
		t.Fatal("no affordable move quote changed Residence Territory in the sampled Lives")
	})
}

func playMoveSpend(t *testing.T, c *content.Bundle, b engine.Birth, seed uint64) bool {
	t.Helper()
	l := startBirth(t, c, seed, b)
	var log []string
	for l.Status() != engine.Dead {
		l.Advance()
		if l.Status() == engine.Dead {
			break
		}
		before := residenceOf(l)
		beforeDecision := l.Pending()
		for _, quote := range l.Investments().Options {
			if !quote.Affordable || quote.Price <= 0 || !moveSpend.MatchString(quote.Kind+" "+quote.ID+" "+quote.Title) {
				continue
			}
			money := l.Money().Savings
			entries, err := l.Choose(quote.ChoiceID)
			if err != nil {
				t.Fatalf("affordable move quote %s failed: %v", quote.ID, err)
			}
			log = append(log, quote.ChoiceID)
			if pending := l.Pending(); pending != nil && len(pending.Choices) != 0 && !reflect.DeepEqual(pending, beforeDecision) {
				answer := pending.Choices[int(seed%uint64(len(pending.Choices)))].ID
				outcome, err := l.Choose(answer)
				if err != nil {
					t.Fatal(err)
				}
				entries = append(entries, outcome...)
				log = append(log, answer)
			}
			if residenceOf(l).territory == before.territory {
				return false
			}
			charged := l.Money().Savings < money
			for _, e := range entries {
				charged = charged || e.MoneyChange < 0
			}
			if !charged {
				t.Errorf("move quote %s changed Territory without a Money charge", quote.ID)
			}
			replayMovedResidence(t, c, b, seed, log, l)
			return true
		}
		d := l.Pending()
		if d == nil || len(d.Choices) == 0 {
			break
		}
		id := d.Choices[int(seed%uint64(len(d.Choices)))].ID
		if _, err := l.Choose(id); err != nil {
			t.Fatal(err)
		}
		log = append(log, id)
	}
	return false
}

func knownResidenceTerritory(c *content.Bundle, id string) bool {
	for _, territory := range c.World.Territories {
		if territory.ID == id {
			return true
		}
	}
	return false
}

func replayMovedResidence(t *testing.T, c *content.Bundle, b engine.Birth, seed uint64, log []string, l *engine.Life) *engine.Life {
	t.Helper()
	r := residenceOf(l)
	if !knownResidenceTerritory(c, r.territory) || (r.setting != "urban" && r.setting != "rural") {
		t.Fatalf("invalid Residence after migration: %+v", r)
	}
	if l.Origin().Territory != b.Territory {
		t.Fatalf("birth Territory changed to %s after moving to %s", l.Origin().Territory, r.territory)
	}
	replayed, err := engine.Replay(c, seed, b, log)
	if err != nil {
		t.Fatalf("migration action log does not replay (seed %d): %v", seed, err)
	}
	if got := residenceOf(replayed); got != r || replayed.Origin().Territory != b.Territory {
		t.Fatalf("seed %d: replayed Residence %+v, want %+v with the same Origin", seed, got, r)
	}
	return replayed
}

func historyFollowsResidence(t *testing.T, c *content.Bundle, seed uint64, live, replayed *engine.Life) bool {
	t.Helper()
	destination := residenceOf(live).territory
	seen := 0
	observe := func(id string, year int) {
		e := c.Event(id)
		if e == nil || e.Brief == "" {
			return
		}
		territory, period, _ := strings.Cut(e.Brief, "/")
		var first, last int
		if _, err := fmt.Sscanf(period, "%d-%d", &first, &last); err != nil {
			t.Fatalf("invalid period on %s: %s", id, e.Brief)
		}
		if territory != destination || year < first || year > last {
			t.Fatalf("seed %d: after migration to %s, %s from %s appeared in %d", seed, destination, id, e.Brief, year)
		}
		seen++
	}
	// Compare the batches after replay and observe every card while the moved
	// Life still resides in its destination, including automatic entries.
	for range 12 {
		years := live.Advance()
		if other := replayed.Advance(); !reflect.DeepEqual(years, other) {
			t.Fatalf("seed %d: the feed after migration changed on replay", seed)
		}
		if residenceOf(live).territory != destination {
			break
		}
		for _, y := range years {
			for _, entry := range y.Entries {
				observe(entry.EventID, y.Year)
			}
			if y.Decision != nil {
				observe(y.Decision.EventID, y.Year)
			}
		}
		d := live.Pending()
		if d == nil || len(d.Choices) == 0 {
			break
		}
		for _, l := range []*engine.Life{live, replayed} {
			if _, err := l.Choose(d.Choices[0].ID); err != nil {
				t.Fatal(err)
			}
		}
		if residenceOf(live).territory != destination {
			break
		}
	}
	return seen > 0
}

func TestResidenceBriefADR(t *testing.T) {
	t.Run("brief gating ADR", func(t *testing.T) {
		dir := filepath.Join("..", "..", "..", "docs", "adr")
		files, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range files {
			if f.IsDir() || filepath.Ext(f.Name()) != ".md" {
				continue
			}
			b, err := os.ReadFile(filepath.Join(dir, f.Name()))
			if err != nil {
				t.Fatal(err)
			}
			text := strings.ToLower(string(b))
			if strings.Contains(text, "brief") && strings.Contains(text, "birth") &&
				strings.Contains(text, "residence") && strings.Contains(text, "territory") {
				return
			}
		}
		t.Error("no ADR records the change from birth Territory to Residence Territory for history briefs")
	})
}
