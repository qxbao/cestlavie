// Loại đầu vào: tỷ số giới tính theo Territory và năm, tên Việt theo thời kỳ, tên Hoa ở Việt Nam, tên Trung Quốc, tên và họ Nga thời Liên Xô, tên Ấn Độ theo Faith và Birth Standing, tên Mỹ và Anh theo thập niên, tên người bị nô lệ hóa và người được giải phóng, Temperament và Gifts, thẻ có sẵn cho cả hai giới tính

package identityprobe_test

import (
	"fmt"
	"math"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"unicode"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/seedsearch"
)

// Resolve public outputs that are being added by this change so the probe can run
// on the starting revision. Accept a field or an accessor on the public record.
func output(v reflect.Value, names ...string) reflect.Value {
	if !v.IsValid() {
		return reflect.Value{}
	}
	for _, name := range names {
		if m := v.MethodByName(name); m.IsValid() && m.Type().NumIn() == 0 && m.Type().NumOut() == 1 {
			return m.Call(nil)[0]
		}
		if row := reflect.Indirect(v); row.Kind() == reflect.Struct {
			if f := row.FieldByName(name); f.IsValid() && f.CanInterface() {
				return f
			}
		}
	}
	return reflect.Value{}
}

func identity(l *engine.Life, fields ...string) reflect.Value {
	for _, record := range []reflect.Value{reflect.ValueOf(l), reflect.ValueOf(l.Origin())} {
		if v := output(record, fields...); v.IsValid() {
			return v
		}
		if v := output(output(record, "Identity", "BirthIdentity"), fields...); v.IsValid() {
			return v
		}
	}
	return reflect.Value{}
}

func label(v reflect.Value) string {
	if !v.IsValid() {
		return ""
	}
	if v.Kind() == reflect.String {
		return strings.TrimSpace(v.String())
	}
	for _, f := range []string{"SinoVietnamese", "HanViet", "Vietnamese", "Vi", "Display", "DisplayName", "Full", "FullName", "Name", "ID"} {
		if s := output(v, f); s.Kind() == reflect.String && strings.TrimSpace(s.String()) != "" {
			return strings.TrimSpace(s.String())
		}
	}
	if v.CanInterface() {
		if s, ok := v.Interface().(fmt.Stringer); ok {
			return strings.TrimSpace(s.String())
		}
	}
	return ""
}

func birthSex(l *engine.Life) string {
	switch strings.ToLower(label(identity(l, "Sex"))) {
	case "male", "m", "nam":
		return "male"
	case "female", "f", "nữ":
		return "female"
	}
	return ""
}

func birthName(l *engine.Life) string {
	return label(identity(l, "Name", "FullName", "DisplayName", "BirthName"))
}

func identityContent(t *testing.T) *content.Bundle {
	t.Helper()
	c, err := content.Load(os.DirFS("../../../content"))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func startBirth(t *testing.T, c *content.Bundle, seed uint64, b engine.Birth) *engine.Life {
	t.Helper()
	l, err := engine.Start(c, seed, b)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func maleBirthShare(row *content.TerritoryYear) float64 {
	v := output(reflect.ValueOf(row), "SexRatioAtBirth", "SRB", "BirthSexRatio", "SexRatioBirth", "SexRatio", "MaleBirthShare", "BirthMaleShare", "MaleShare", "MaleBirthFraction", "MaleBirthPercent")
	if !v.IsValid() {
		return 0
	}
	if n := output(v, "V", "Value"); n.IsValid() {
		v = n
	}
	var n float64
	switch {
	case v.CanFloat():
		n = v.Float()
	case v.CanInt():
		n = float64(v.Int())
	case v.CanUint():
		n = float64(v.Uint())
	}
	// Source data can express this as a share, boys per girl, or boys per 100 girls.
	switch {
	case n >= .4 && n <= .6:
		return n
	case n >= 40 && n <= 60:
		return n / 100
	case n >= .8 && n <= 1.4:
		return n / (1 + n)
	case n >= 80 && n <= 140:
		return n / (100 + n)
	default:
		return 0
	}
}

func TestBirthSexRatios(t *testing.T) {
	c := identityContent(t)
	for _, territory := range c.World.Territories {
		// Include reconstruction, observed data, and the projected timeline, including a
		// cohort with a historically elevated ratio (China in the mid-2000s).
		for _, year := range []int{1860, 2005, 2075} {
			t.Run(fmt.Sprintf("Territory-year/%s/%d", territory.ID, year), func(t *testing.T) {
				b := engine.Birth{Territory: territory.ID, Year: year}
				if birthSex(startBirth(t, c, 1, b)) == "" {
					t.Fatal("a newborn Life has no recorded male or female sex")
				}
				want := maleBirthShare(territory.At(year))
				if want == 0 {
					t.Fatal("cannot read the male birth share from the public Territory-year data")
				}
				n := 5000
				if territory.ID == "china" && year == 2005 {
					n = 16000
				}
				male := 0
				for i := range uint64(n) {
					switch birthSex(startBirth(t, c, 1+i, b)) {
					case "male":
						male++
					case "female":
					default:
						t.Fatalf("seed %d returned no recorded sex", 1+i)
					}
				}
				got := float64(male) / float64(n)
				tolerance := 5 * math.Sqrt(want*(1-want)/float64(n))
				if math.Abs(got-want) > tolerance {
					t.Errorf("male birth share %.4f, want %.4f ± %.4f (%d births)", got, want, tolerance, n)
				}
			})
		}
	}
}

func TestBirthNameCohorts(t *testing.T) {
	c := identityContent(t)
	cases := []struct {
		kind, territory, faith, standing string
		year, words                      int
	}{
		{kind: "Vietnamese historical middle name", territory: "vietnam_north", year: 1860, words: 2},
		{kind: "Vietnamese historical middle name", territory: "vietnam_north_central", year: 1930, words: 2},
		{kind: "Vietnamese contemporary names", territory: "vietnam_south_central", year: 2010, words: 2},
		{kind: "Vietnamese and Hoa historical cohort", territory: "vietnam_south", year: 1905, words: 2},
		{kind: "Chinese imperial era", territory: "china", year: 1880, words: 2},
		{kind: "Chinese post-1949 names", territory: "china", year: 1955, words: 2},
		{kind: "Russian pre-Soviet names", territory: "russia", year: 1880, words: 3},
		{kind: "Russian Soviet names", territory: "russia", year: 1925, words: 3},
		{kind: "Indian Hindu free births", territory: "india", faith: "hindu", standing: "free", year: 2020, words: 1},
		{kind: "Indian Hindu caste Standing", territory: "india", faith: "hindu", standing: "caste", year: 2020, words: 1},
		{kind: "Indian Muslim births", territory: "india", faith: "muslim", year: 2020, words: 1},
		{kind: "Indian Christian births", territory: "india", faith: "christian", year: 2020, words: 1},
		{kind: "Indian other Faiths", territory: "india", faith: "other", year: 2020, words: 1},
		{kind: "US enslaved births", territory: "usa", standing: "slave", year: 1859, words: 1},
		{kind: "US free births during slavery", territory: "usa", standing: "free", year: 1859, words: 2},
		{kind: "US Reconstruction births under persecuted Standing", territory: "usa", standing: "persecuted", year: 1870, words: 1},
		{kind: "US 1910s birth names", territory: "usa", year: 1915, words: 2},
		{kind: "US 2010s birth names", territory: "usa", year: 2015, words: 2},
		{kind: "UK Victorian birth names", territory: "uk", year: 1885, words: 2},
		{kind: "UK 1990s birth names", territory: "uk", year: 1997, words: 2},
		{kind: "UK 2010s birth names", territory: "uk", year: 2015, words: 2},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("%s/%s/%d", tc.kind, tc.territory, tc.year), func(t *testing.T) {
			b := engine.Birth{Territory: tc.territory, Year: tc.year}
			names := map[string]bool{}
			sexes := map[string]bool{}
			mothersWithPatronymic, fathersWithPatronymic := 0, 0
			middle, viReading := 0, 0
			const sample = 48
			count := 0
			for seed := uint64(1); seed <= 12000 && count < sample; seed++ {
				l := startBirth(t, c, seed, b)
				o := l.Origin()
				if (tc.faith != "" && o.Faith != tc.faith) || (tc.standing != "" && o.Standing != tc.standing) {
					continue
				}
				count++
				name := birthName(l)
				if len(strings.Fields(name)) < tc.words {
					t.Fatalf("seed %d (%s, %s): expected a birth name with at least %d parts, got %q", seed, o.Faith, o.Standing, tc.words, name)
				}
				names[name] = true
				sexes[birthSex(l)] = true
				if len(strings.Fields(name)) >= 3 {
					middle++
				}
				if strings.ContainsAny(strings.ToLower(name), "ăâđêôơư") {
					viReading++
				}
				if tc.territory == "china" && strings.ContainsFunc(name, func(r rune) bool { return unicode.Is(unicode.Han, r) }) {
					t.Fatalf("displayed Chinese name uses Han characters in place of its Vietnamese reading: %q", name)
				}
				if tc.territory == "russia" {
					for _, f := range l.Figures() {
						parts := strings.Fields(strings.ToLower(f.Name))
						if len(parts) < 3 {
							t.Fatalf("Russian Figure %s lacks the expected given name, patronymic and surname: %q", f.Role, f.Name)
						}
						p := parts[len(parts)-2]
						if f.Role == content.RoleMother && strings.HasSuffix(p, "na") {
							mothersWithPatronymic++
						}
						if f.Role == content.RoleFather && strings.HasSuffix(p, "ich") {
							fathersWithPatronymic++
						}
					}
				}
			}
			if count != sample || len(names) < 8 || !sexes["male"] || !sexes["female"] {
				t.Errorf("observed %d births, %d names, and sexes %v in the selected cohort", count, len(names), sexes)
			}
			if strings.HasPrefix(tc.territory, "vietnam_") && middle == 0 {
				t.Error("no Vietnamese name contains a family, middle and given name")
			}
			if tc.territory == "china" && viReading == 0 {
				t.Error("no displayed Chinese name contains a vowel or consonant specific to Vietnamese orthography")
			}
			if tc.territory == "russia" && (mothersWithPatronymic == 0 || fathersWithPatronymic == 0) {
				t.Error("no examples of both feminine and masculine Russian patronymics among Figures")
			}
		})
	}
	for _, tc := range []struct {
		territory   string
		early, late int
		earlyNames  []string
		lateNames   []string
	}{
		{"usa", 1915, 2015, []string{"Mary", "Helen", "Dorothy"}, []string{"Emma", "Olivia", "Sophia"}},
		{"uk", 1997, 2015, []string{"Chloe", "Emily", "Jessica"}, []string{"Amelia", "Olivia", "Isla"}},
	} {
		t.Run("given name frequency by decade/"+tc.territory, func(t *testing.T) {
			// Compare popular female names of each period in the SSA and ONS tables.
			// The probe doesn't expect an exact rank, share, or sequence of seeds.
			var earlyHits, lateHits [2]int
			const sample = 600
			for i, year := range []int{tc.early, tc.late} {
				b := engine.Birth{Territory: tc.territory, Year: year}
				seen := 0
				for seed := uint64(1); seed <= 5000 && seen < sample; seed++ {
					l := startBirth(t, c, seed, b)
					if birthSex(l) != "female" {
						continue
					}
					seen++
					name := strings.Fields(birthName(l))
					if len(name) == 0 {
						t.Fatalf("no name for %s birth in %d (seed %d)", tc.territory, year, seed)
					}
					if slices.Contains(tc.earlyNames, name[0]) {
						earlyHits[i]++
					}
					if slices.Contains(tc.lateNames, name[0]) {
						lateHits[i]++
					}
				}
				if seen != sample {
					t.Fatalf("found only %d named female births in %d", seen, year)
				}
			}
			if earlyHits[0] <= earlyHits[1] || lateHits[1] <= lateHits[0] {
				t.Errorf("given names did not follow the change in decade popularity: %v counts %v, %v counts %v in %d and %d", tc.earlyNames, earlyHits, tc.lateNames, lateHits, tc.early, tc.late)
			}
		})
	}
}

func TestBirthTemperamentAndGifts(t *testing.T) {
	c := identityContent(t)
	temperaments := map[string]bool{}
	gifted := 0
	for seed := uint64(1); seed <= 1024; seed++ {
		l := startBirth(t, c, seed, engine.Birth{Year: 2000})
		temperament := label(identity(l, "Temperament"))
		gifts := identity(l, "Gifts")
		if temperament == "" || (gifts.Kind() != reflect.Slice && gifts.Kind() != reflect.Array) {
			t.Fatalf("newborn record lacks a Temperament or Gifts list (seed %d)", seed)
		}
		temperaments[temperament] = true
		if gifts.Len() > 2 {
			t.Fatalf("seed %d drew %d Gifts, want at most two", seed, gifts.Len())
		}
		if gifts.Len() == 0 {
			continue
		}
		gifted++
		boosted := false
		for skill, level := range l.Skills() {
			if level > c.Life.StartSkill {
				boosted = true
			}
			for i := range gifts.Len() {
				giftSkill := label(output(gifts.Index(i), "Skill", "SkillID"))
				if giftSkill == skill && level <= c.Life.StartSkill {
					t.Errorf("seed %d: Gift for %s leaves the starting Skill at %d", seed, skill, level)
				}
			}
		}
		if !boosted {
			t.Errorf("seed %d drew %d Gifts but no starting Skill was raised", seed, gifts.Len())
		}
	}
	if len(temperaments) < 5 || len(temperaments) > 6 || gifted == 0 {
		t.Errorf("sample has %d Temperaments and %d gifted Lives, want 5–6 Temperaments and some Gifts", len(temperaments), gifted)
	}
}

func TestExistingBirthCardsBothSexes(t *testing.T) {
	c := identityContent(t)
	birth := engine.Birth{Year: 1900, Territory: "vietnam_north"}
	// toStranger plays a Life of the sex with its first options up to the kind_stranger card and answers it; it
	// returns the Figures the answer added, or false when the Life never met the card.
	toStranger := func(seed uint64, sex string) ([]engine.Figure, bool) {
		l := startBirth(t, c, seed, birth)
		if birthSex(l) != sex {
			return nil, false
		}
		for range 64 {
			l.Advance()
			d := l.Pending()
			if d == nil || len(d.Choices) == 0 {
				return nil, false
			}
			before := len(l.Figures())
			if _, err := l.Choose(d.Choices[0].ID); err != nil {
				t.Errorf("cannot answer card %s: %v", d.EventID, err)
				return nil, false
			}
			if d.EventID == "kind_stranger" {
				return l.Figures()[before:], true
			}
		}
		return nil, false
	}
	for _, sex := range []string{"female", "male"} {
		t.Run(sex, func(t *testing.T) {
			// The card is one draw among the shipped catalogue: search the seeds in parallel (ADR 0014).
			seed, ok := seedsearch.First(1, 4096, func(seed uint64) bool { _, ok := toStranger(seed, sex); return ok })
			if !ok {
				t.Fatal("no Life of this sex could reach and answer the existing kind_stranger card")
			}
			added, _ := toStranger(seed, sex)
			for _, f := range added {
				if f.Role == content.RolePatron && len(strings.Fields(f.Name)) >= 2 {
					return
				}
			}
			t.Fatalf("the existing kind_stranger card produced no named patron: %v", added)
		})
	}
}
