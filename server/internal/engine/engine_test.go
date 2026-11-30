package engine_test

import (
	"flag"
	"io/fs"
	"math"
	"os"
	"path"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"gopkg.in/yaml.v3"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

var update = flag.Bool("update", false, "rewrite the golden file")

// loadSandbox is loadSample with the Afterlife swapped for the small three-Realm sandbox of
// testdata/sample-afterlife (Realms shadow, blessed and torment, one Role ladder). The seam tests that walk a
// Soul from Realm to Realm by id use it, so they do not depend on the shipped Cosmology; the golden replay
// runs on the shipped content.
func loadSandbox(t *testing.T) *content.Bundle {
	t.Helper()
	files := sandboxFiles(t)
	overlay(t, files, "testdata/sample-afterlife", "testdata/extra-content")
	b, err := content.Load(files)
	if err != nil {
		t.Fatalf("sandbox content must be valid: %v", err)
	}
	return b
}

// sandboxFiles is the shipped content without the shipped Afterlife (and the Life files that only it needs), ready
// for the sandbox Afterlife of testdata/sample-afterlife.
func sandboxFiles(t *testing.T) fstest.MapFS {
	t.Helper()
	files := shippedContent(t)
	for name := range files {
		// the Cycle content is shared by every Afterlife; the rest of the shipped Afterlife is swapped out
		if strings.HasPrefix(name, "afterlife/") && name != "afterlife/cycle.yml" {
			delete(files, name)
		}
	}
	// The Life events that only the shipped Cosmologies need (the christening that Limbo reads, the Conversion
	// into the Norse Faith) would shift the seeded Lives of these scenarios, so they stay out of the sandbox too.
	for name := range files {
		// Afterlife Moments name the shipped Realms too
		if strings.HasPrefix(name, "events/afterlife_") || strings.HasPrefix(name, "moments/afterlife_") || milestoneFiles[name] ||
			strings.HasPrefix(name, "events/schooling_") || // the schooling arc forces a card in every childhood
			name == "events/imprint_lines.yml" || name == "events/imprint_lines_summits.yml" || // Hidden lines give the shipped Imprints (ADR 0030)
			strings.HasPrefix(name, "events/world_shift") { // a World Line Shift that averts gives Hộ thế (ADR 0033)
			delete(files, name)
		}
	}
	for _, name := range []string{"events/christian_rites.yml", "events/faith_norse.yml"} {
		if _, ok := files[name]; !ok {
			t.Fatalf("%s is missing from the shipped content", name)
		}
		delete(files, name)
	}
	return files
}

// loadFixture runs on the fixture catalogue of testdata/fixture (ADR 0014): the shipped content with the fixture
// cards and Moments added, then every random draw (Life, major and Afterlife cards, Moments and Afterlife Moments)
// narrowed to what the fixture defines. The shipped cards stay loaded only so that the shipped rules that name them
// (diagnoses, debt, plans of spend rows) still resolve; none is ever drawn, so adding shipped content never moves
// these tests. The Pursuit milestone cards, which the engine queues rather than draws, stay out as in loadSample.
func loadFixture(t *testing.T) *content.Bundle {
	t.Helper()
	files := shippedContent(t)
	for name := range milestoneFiles {
		delete(files, name)
	}
	return fixtureBundle(t, files, os.DirFS("testdata/fixture"))
}

// loadSandboxFixture is loadFixture with the sandbox Afterlife of testdata/sample-afterlife (see loadSandbox).
func loadSandboxFixture(t *testing.T) *content.Bundle {
	t.Helper()
	return fixtureBundle(t, sandboxFiles(t), os.DirFS("testdata/fixture"), os.DirFS("testdata/sample-afterlife"))
}

// fixtureBundle adds the fixture trees to files (a fixture file never shadows a shipped one) and loads them, keeping
// only the cards and Moments of the trees in the random draws.
func fixtureBundle(t *testing.T, files fstest.MapFS, trees ...fs.FS) *content.Bundle {
	t.Helper()
	ids := map[string]bool{}
	for _, src := range trees {
		err := fs.WalkDir(src, ".", func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			raw, err := fs.ReadFile(src, p)
			if err != nil {
				return err
			}
			if _, exists := files[p]; exists {
				t.Fatalf("fixture file %s shadows a shipped file", p)
			}
			files[p] = &fstest.MapFile{Data: raw}
			if strings.HasPrefix(p, "events/") || strings.HasPrefix(p, "moments/") {
				var cards []struct {
					ID string `yaml:"id"`
				}
				if err := yaml.Unmarshal(raw, &cards); err != nil {
					return err
				}
				for _, card := range cards {
					ids[card.ID] = true
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	b, err := content.Load(files)
	if err != nil {
		t.Fatalf("fixture content must be valid: %v", err)
	}
	b.KeepDraws(func(e *content.Event) bool { return ids[e.ID] })
	b.Moments = slices.DeleteFunc(b.Moments, func(m *content.Moment) bool { return !ids[m.ID] })
	b.AfterlifeMoments = slices.DeleteFunc(b.AfterlifeMoments, func(m *content.AfterlifeMoment) bool { return !ids[m.ID] })
	return b
}

// loadPinned loads the shipped game content without the schooling arc. The pinned fixtures (the migration and
// investment logs of the golden replay, which replay a hand-built action log on a fixed seed) hold exactly while the
// Life's early cards stay the same, and the arc forces a card in every childhood; the main golden chain, which
// runs on loadSample, covers the arc itself.
func loadPinned(t *testing.T) *content.Bundle {
	t.Helper()
	files := shippedContent(t)
	for name := range files {
		if milestoneFiles[name] || strings.HasPrefix(name, "events/schooling_") {
			delete(files, name)
		}
	}
	b, err := content.Load(files)
	if err != nil {
		t.Fatalf("pinned content must be valid: %v", err)
	}
	return b
}

// loadSample loads the game content plus the test-only sample events of testdata/extra-content, which
// the seeded scenarios of these tests rely on (they are not game content and never ship).
func loadSample(t *testing.T) *content.Bundle {
	t.Helper()
	files := shippedContent(t)
	// The Pursuit milestone cards would shift the seeded Lives and overwrite the Pursuits these scenarios set.
	for name := range milestoneFiles {
		delete(files, name)
	}
	overlay(t, files, "testdata/extra-content")
	b, err := content.Load(files)
	if err != nil {
		t.Fatalf("sample content must be valid: %v", err)
	}
	return b
}

// shippedYAML holds the YAML of the shipped content, read from disk once per test binary: a Load needs
// nothing else, and copying the tree to a temp dir for every test was a large share of the suite's time.
var shippedYAML = sync.OnceValues(func() (map[string][]byte, error) {
	out := map[string][]byte{}
	root := os.DirFS("../../../content")
	err := fs.WalkDir(root, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || (path.Ext(p) != ".yml" && path.Ext(p) != ".yaml") {
			return err
		}
		raw, err := fs.ReadFile(root, p)
		out[p] = raw
		return err
	})
	return out, err
})

// shippedContent returns a private in-memory copy of the shipped content tree that a test may add to,
// remove from or replace files in (the file bytes are shared and must not be modified in place).
func shippedContent(t *testing.T) fstest.MapFS {
	t.Helper()
	yaml, err := shippedYAML()
	if err != nil {
		t.Fatal(err)
	}
	files := make(fstest.MapFS, len(yaml)+8)
	for name, raw := range yaml {
		files[name] = &fstest.MapFile{Data: raw}
	}
	return files
}

// overlay adds the files of the given testdata directories to files; a file already present stays (the
// first directory wins, like os.CopyFS that skipped existing files).
func overlay(t *testing.T, files fstest.MapFS, dirs ...string) {
	t.Helper()
	for _, dir := range dirs {
		src := os.DirFS(dir)
		err := fs.WalkDir(src, ".", func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			if _, exists := files[p]; exists {
				return nil
			}
			raw, err := fs.ReadFile(src, p)
			files[p] = &fstest.MapFile{Data: raw}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

// segment is a stretch of simulation between two choices.
type segment struct {
	Years  []engine.Year  `json:"years"`
	Action string         `json:"action,omitempty"` // a Pursuit change made at the card
	Choice string         `json:"choice,omitempty"`
	Result []engine.Entry `json:"result,omitempty"`
}

// play runs a whole Life, always taking the first option of every card. From the first card at
// age >= switchAge (0 = never) the Life takes trade as main and study as secondary Pursuit.
func play(t *testing.T, c *content.Bundle, seed uint64, birth engine.Birth, switchAge int) ([]segment, []string, engine.Origin) {
	t.Helper()
	l, err := engine.Start(c, seed, birth)
	if err != nil {
		t.Fatal(err)
	}
	var segs []segment
	var log []string
	switched := switchAge == 0
	for {
		seg := segment{Years: l.Advance()}
		if l.Status() == engine.Dead {
			return append(segs, seg), log, l.Origin()
		}
		d := l.Pending()
		if d == nil {
			t.Fatalf("Advance stopped without death or a decision card")
		}
		if !switched && l.Age() >= switchAge {
			switched = true
			if err := l.SetPursuit(l.Year(), "trade", "study"); err != nil {
				t.Fatal(err)
			}
			seg.Action = engine.PursuitAction(l.Year(), "trade", "study")
			log = append(log, seg.Action)
		}
		seg.Choice = d.Choices[0].ID
		res, err := l.Choose(seg.Choice)
		if err != nil {
			t.Fatal(err)
		}
		seg.Result = res
		year := seg.Years[len(seg.Years)-1]
		if got, want := l.LifeHappiness()[year.Age], int32(l.Stats().Happiness); got != want {
			t.Fatalf("Happiness for %d after %s: got %d, want %d", year.Year, seg.Choice, got, want)
		}
		log = append(log, seg.Choice)
		segs = append(segs, seg)
	}
}

// A sample Life runs birth → years with events → decision card → death.
func TestSampleLifeRunsToDeath(t *testing.T) {
	t.Parallel()
	c := loadSample(t)
	segs, log, _ := play(t, c, 7, engine.Birth{Year: 1900, Territory: "uk"}, 0)

	if len(log) == 0 {
		t.Fatal("the sample Life must hit at least one decision card")
	}
	var years []engine.Year
	for _, s := range segs {
		years = append(years, s.Years...)
	}
	last := years[len(years)-1]
	if !last.Died {
		t.Fatalf("the last year must be the death year: %+v", last)
	}
	if years[0].Age != 0 || years[0].Year != 1900 {
		t.Fatalf("the first year must be the birth year 1900 at age 0: %+v", years[0])
	}
	events := 0
	for i, y := range years {
		if i > 0 && y.Year != years[i-1].Year+1 {
			t.Fatalf("years are not contiguous at %d", y.Year)
		}
		for _, v := range []int{y.Stats.Health, y.Stats.Happiness, y.Stats.Relations, y.Stats.Knowledge} {
			if v < 0 || v > 100 {
				t.Fatalf("stat outside [0,100] in year %d: %+v", y.Year, y.Stats)
			}
		}
		if len(y.Entries) > 0 {
			events++
		}
	}
	if events < 3 {
		t.Fatalf("too few events in the sample Life: %d", events)
	}
}

// Births follow the data: the year is uniform over the World range, the Territory follows the
// real births of that year, and Standing and Faith follow the Territory–year shares.
func TestBirthDrawFollowsTheData(t *testing.T) {
	t.Parallel()
	c := loadSample(t)
	w := c.World

	var sumYear float64
	const n = 4000
	for seed := uint64(1); seed <= n; seed++ {
		l, err := engine.Start(c, seed, engine.Birth{})
		if err != nil {
			t.Fatal(err)
		}
		y := l.Origin().Year
		// A random birth is never after the present, world.yml last_birth (ADR 0026).
		if y < w.From || y > w.LastBirth {
			t.Fatalf("birth year %d outside %d–%d", y, w.From, w.LastBirth)
		}
		sumYear += float64(y)
	}
	// Mean of a uniform year; the standard error is about 1, so 8 years is a wide margin.
	if mean, want := sumYear/n, float64(w.From+w.LastBirth)/2; math.Abs(mean-want) > 8 {
		t.Fatalf("mean birth year %.1f, want about %.1f (uniform)", mean, want)
	}

	// Territory by the real births of 1900.
	counts := map[string]int{}
	var total float64
	for _, tt := range w.Territories {
		total += tt.At(1900).Births
	}
	for seed := uint64(1); seed <= n; seed++ {
		l, _ := engine.Start(c, seed, engine.Birth{Year: 1900})
		counts[l.Origin().Territory]++
	}
	for _, tt := range w.Territories {
		p := tt.At(1900).Births / total
		if got := float64(counts[tt.ID]) / n; math.Abs(got-p) > 4*math.Sqrt(p*(1-p)/n)+0.002 {
			t.Fatalf("%s: drawn share %.3f, real births share %.3f", tt.ID, got, p)
		}
	}

	// Birth Standing in the USA of 1860: the table has a share of births enslaved.
	slaves := 0
	for seed := uint64(1); seed <= n; seed++ {
		l, _ := engine.Start(c, seed, engine.Birth{Year: 1860, Territory: "usa"})
		if l.Origin().Standing == "slave" {
			slaves++
		}
	}
	p := w.Territory("usa").At(1860).Standing[1]
	if p < 0.05 {
		t.Fatalf("test premise: USA 1860 should have a large enslaved share, table says %.3f", p)
	}
	if got := float64(slaves) / n; math.Abs(got-p) > 4*math.Sqrt(p*(1-p)/n) {
		t.Fatalf("USA 1860 enslaved births %.3f, table %.3f", got, p)
	}

	for _, cohort := range []struct {
		territory string
		year      int
		maleShare float64
	}{
		{"usa", 1860, 0.36},
		{"china", 2005, 0.66},
	} {
		// Deliberately distinct fixture shares catch a constant or the wrong Territory-year.
		w.Territory(cohort.territory).At(cohort.year).MaleBirthShare = cohort.maleShare
		male := 0
		for seed := uint64(1); seed <= n; seed++ {
			l, err := engine.Start(c, seed, engine.Birth{Year: cohort.year, Territory: cohort.territory})
			if err != nil {
				t.Fatal(err)
			}
			switch l.Origin().Sex {
			case "male":
				male++
			case "female":
			default:
				t.Fatalf("missing or unknown sex %q", l.Origin().Sex)
			}
		}
		if got := float64(male) / n; math.Abs(got-cohort.maleShare) > 0.035 {
			t.Fatalf("%s %d: male share %.3f, want %.3f ± 0.035", cohort.territory, cohort.year, got, cohort.maleShare)
		}
	}

	for _, cohort := range []struct {
		territory string
		year      int
		urban     float64
	}{
		{"usa", 1860, 0.24},
		{"usa", 2005, 0.81},
		{"china", 2005, 0.43},
	} {
		w.Territory(cohort.territory).At(cohort.year).UrbanShare = cohort.urban
		urban := 0
		for seed := uint64(1); seed <= n; seed++ {
			life, err := engine.Start(c, seed, engine.Birth{Territory: cohort.territory, Year: cohort.year})
			if err != nil {
				t.Fatal(err)
			}
			residence := life.Residence()
			if residence.Territory != cohort.territory {
				t.Fatalf("Residence %q differs from initial Territory %q", residence.Territory, cohort.territory)
			}
			switch residence.Kind {
			case "urban":
				urban++
			case "rural":
			default:
				t.Fatalf("unknown Residence kind %q", residence.Kind)
			}
		}
		if got := float64(urban) / n; math.Abs(got-cohort.urban) > 0.035 {
			t.Fatalf("%s %d: urban share %.3f, want %.3f ± 0.035", cohort.territory, cohort.year, got, cohort.urban)
		}
	}
}

func TestBirthNamesFollowTheFamily(t *testing.T) {
	t.Parallel()
	c := loadSample(t)
	for _, territory := range []string{"china", "russia"} {
		l, err := engine.Start(c, 27, engine.Birth{Year: 1926, Territory: territory})
		if err != nil {
			t.Fatal(err)
		}
		identity := l.Identity()
		father := l.Figures()[1]
		if identity.Name == "" || identity.BirthName.Surname != father.BirthName.Surname {
			t.Fatalf("%s: Life %q does not carry its father's surname (%q)", territory, identity.Name, father.Name)
		}
		if territory == "china" && (identity.BirthName.Native == "" || identity.BirthName.Pinyin == "" ||
			identity.Name == identity.BirthName.Native || identity.Name == identity.BirthName.Pinyin) {
			t.Fatalf("Chinese name needs three distinct forms: %+v", identity.BirthName)
		}
		if territory == "russia" && (identity.BirthName.Patronymic == "" || father.BirthName.Patronymic == "") {
			t.Fatalf("Russian names need patronymics: %q and %q", identity.Name, father.Name)
		}
	}
	// Hoa families lived in southern Vietnam before the World assigns a persecuted Standing there.
	for seed := uint64(1); seed <= 512; seed++ {
		l, err := engine.Start(c, seed, engine.Birth{Year: 1905, Territory: "vietnam_south"})
		if err != nil {
			t.Fatal(err)
		}
		father := l.Figures()[1].BirthName
		if father.Native == "" || l.Origin().Standing != "free" {
			continue
		}
		name := l.Identity().BirthName
		if name.Native == "" || name.Pinyin == "" || name.Surname != father.Surname {
			t.Fatalf("Hoa child %+v lost the name form or surname of its father %+v", name, father)
		}
		return
	}
	t.Fatal("no Hoa family in the southern Vietnam birth cohort of 1905")
}

func TestFirstLifeIdentityReplaysWithTheChosenName(t *testing.T) {
	t.Parallel()
	c := loadSample(t)
	var giftCounts [3]bool
	for seed := uint64(1); seed <= 24; seed++ {
		birth := engine.Birth{Year: 1926, Territory: "russia", Name: "  An Bình  "}
		s, err := engine.StartSoul(c, seed, birth)
		if err != nil {
			t.Fatal(err)
		}
		life := s.Life()
		id := life.Identity()
		if id.Name != "An Bình" || id.Sex != life.Origin().Sex || id.Temperament == "" || len(id.Gifts) > 2 {
			t.Fatalf("seed %d: incomplete birth identity: %+v", seed, id)
		}
		giftCounts[len(id.Gifts)] = true
		skills := life.Skills()
		raised := 0
		for _, skill := range content.Skills {
			if skills[skill] > c.Life.StartSkill {
				raised++
			}
		}
		if raised != len(id.Gifts) {
			t.Fatalf("%d starting Skills raised by %v", raised, id.Gifts)
		}
		replayed, err := engine.ReplaySoul(c, seed, birth, nil)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(replayed.Life().Identity(), id) {
			t.Fatalf("seed %d: replay changed the identity: %+v", seed, replayed.Life().Identity())
		}
	}
	if giftCounts != [3]bool{true, true, true} {
		t.Fatalf("expected 0, 1 and 2 Gifts to occur, got %v", giftCounts)
	}
}

// A year/Territory override is honoured, bad overrides are refused, and a Life rebuilt from its
// resolved origin is the same Life.
func TestBirthOverrideAndRebuild(t *testing.T) {
	t.Parallel()
	c := loadSample(t)

	l, err := engine.Start(c, 5, engine.Birth{Year: 1950, Territory: "vietnam_south"})
	if err != nil {
		t.Fatal(err)
	}
	if o := l.Origin(); o.Year != 1950 || o.Territory != "vietnam_south" || o.Polity != "french_cochinchina" && o.Polity != "cochinchina_republic" && o.Polity != "state_of_vietnam" {
		t.Fatalf("override not honoured: %+v", o)
	}
	for _, bad := range []engine.Birth{{Year: c.World.From - 1}, {Year: c.World.To + 1}, {Territory: "atlantis"}} {
		if _, err := engine.Start(c, 5, bad); err == nil {
			t.Fatalf("Start(%+v) must fail", bad)
		}
	}

	a, err := engine.Start(c, 99, engine.Birth{})
	if err != nil {
		t.Fatal(err)
	}
	o := a.Origin()
	b, err := engine.Start(c, 99, engine.Birth{Year: o.Year, Territory: o.Territory})
	if err != nil {
		t.Fatal(err)
	}
	if b.Origin() != o || !reflect.DeepEqual(a.Advance(), b.Advance()) {
		t.Fatalf("a Life rebuilt from its resolved origin differs: %+v vs %+v", o, b.Origin())
	}
}

// shippedFS is the game content as shipped but without the Pursuit milestone cards, for the scripted replays
// of the shipped content: those cards add decisions and shift the seeded Lives, so they are covered by one
// test of their own (TestPursuitMilestoneCards) and kept out of every scripted log.
func shippedFS() fs.FS { return hideFS{os.DirFS("../../../content")} }

type hideFS struct{ fs.FS }

var milestoneFiles = map[string]bool{"events/milestones.yml": true, "events/afterlife_milestones.yml": true}

func (h hideFS) Open(name string) (fs.File, error) {
	if milestoneFiles[name] {
		return nil, fs.ErrNotExist
	}
	f, err := h.FS.Open(name)
	if dir, ok := f.(fs.ReadDirFile); ok && err == nil {
		return hideDir{dir, name}, nil
	}
	return f, err
}

// hideDir lists a directory without the hidden files.
type hideDir struct {
	fs.ReadDirFile
	name string
}

func (d hideDir) ReadDir(n int) ([]fs.DirEntry, error) {
	entries, err := d.ReadDirFile.ReadDir(n)
	return slices.DeleteFunc(entries, func(e fs.DirEntry) bool { return milestoneFiles[path.Join(d.name, e.Name())] }), err
}
