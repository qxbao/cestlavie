package main

import (
	"bytes"
	"cestlavie/server/content/review"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
)

// shippedFiles holds every file of the shipped content, read from disk once per test binary: copying the tree
// to a temporary directory for every fixture (and removing it again) cost more than the lint itself.
var shippedFiles = sync.OnceValues(func() (map[string][]byte, error) {
	out := map[string][]byte{}
	root := os.DirFS("../../content")
	err := fs.WalkDir(root, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		raw, err := fs.ReadFile(root, p)
		out[p] = raw
		return err
	})
	return out, err
})

// tree is a private in-memory copy of the shipped content that a test may change (the file bytes are shared and
// are replaced, never modified in place). Lint reads it without touching the disk.
type tree struct {
	t  *testing.T
	fs fstest.MapFS
}

func shipped(t *testing.T) *tree {
	t.Helper()
	files, err := shippedFiles()
	if err != nil {
		t.Fatal(err)
	}
	m := make(fstest.MapFS, len(files)+4)
	for name, raw := range files {
		m[name] = &fstest.MapFile{Data: raw}
	}
	return &tree{t, m}
}

func (d *tree) read(name string) []byte {
	d.t.Helper()
	f, ok := d.fs[name]
	if !ok {
		d.t.Fatalf("%s is not in the content", name)
	}
	return f.Data
}

func (d *tree) write(name string, data []byte) {
	d.t.Helper()
	d.fs[name] = &fstest.MapFile{Data: data}
}

func (d *tree) lint(w io.Writer) error { return LintFS(d.fs, "content", w) }

// onDisk writes the tree to a temporary directory, for the code that works on a path (the release gate).
func (d *tree) onDisk() string {
	d.t.Helper()
	dir := d.t.TempDir()
	if err := os.CopyFS(dir, d.fs); err != nil {
		d.t.Fatal(err)
	}
	return dir
}

// overlaid is the sample content with the files of testdata/<overlay> laid over it, so a bad fixture only
// holds the file that is broken.
func overlaid(t *testing.T, overlay string) *tree {
	t.Helper()
	d := shipped(t)
	src := filepath.Join("testdata", overlay)
	err := filepath.WalkDir(src, func(p string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		d.write(filepath.ToSlash(rel), raw)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestLint(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		dir     string // a full content directory…
		overlay string // …or a directory of files laid over the sample content
		wantErr string // empty = must be clean
	}{
		{"sample content is clean", "../../content", "", ""},
		{"broken reference", "testdata/broken-ref", "", "broken reference then=\"does_not_exist\""},
		{"expression syntax error", "testdata/bad-expr", "", "when expression"},
		{"missing Territory–year", "testdata/world-missing-year", "", "missing year 1852"},
		{"Polity gap", "testdata/world-polity-gap", "", "Polity gap between"},
		{"Polity overlap", "testdata/world-polity-overlap", "", "Polity overlap between"},
		{"shares that do not sum to 1", "testdata/world-shares-sum", "", "shares sum to 0.9, not 1"},
		{"Pursuit grows an unknown Skill", "", "pursuit-bad-skill", "growth: unknown skill \"juggling\""},
		{"Pursuit availability expression error", "", "pursuit-bad-when", "when expression"},
		{"no default Pursuit", "", "no-default-pursuit", "exactly one Pursuit must be the default"},
		{"event needs an unknown Pursuit", "", "event-unknown-pursuit", "broken reference pursuits=\"no_such_pursuit\""},
		{"odds expression syntax error", "", "odds-bad-expr", "odds[0] expression"},
		{"Figure event with an unknown role", "", "figure-bad-role", "figure role \"dragon\" cannot be added"},
		{"outcome changes an unknown Skill", "", "effect-unknown-skill", "unknown skill \"juggling\""},
		{"outcome records an unknown Deed", "", "outcome-unknown-deed", "unknown deed \"no_such_deed\""},
		{"derived Wealth effect", "", "effect-wealth", "unknown stat \"wealth\""},
		{"event with a scene tag outside the vocabulary", "", "scene-unknown-tag", "unknown scene tag \"no_such_tag\""},
		{"Imprint lasts too many Lives", "", "imprint-bad-lives", "lives 5 is outside [1,3]"},
		{"common Imprint beyond its budget", "", "imprint-over-rarity", "mortality -40 is beyond what a common Imprint may do (10)"},
		{"Realm of an unknown Cosmology", "", "realm-unknown-cosmology", "unknown cosmology \"nowhere\""},
		{"Afterlife Money crosses Cosmologies", "", "money-cross-cosmology", "spending option \"invalid_guide\": target must be a Realm this Realm makes an Offer to"},
		{"Realm Offer leads to an unknown Realm", "", "realm-travel-unknown", "move to \"nowhere\": must lead to another Realm of the same Cosmology"},
		{"Sentence without a condition", "", "realm-sentence-no-when", "a Sentence needs a `when` and a text"},
		{"Realm Pursuit grows an unknown stat", "", "realm-pursuit-bad-stat", "growth: unknown stat \"luck\""},
		{"Rebirth Gate with fewer than two options", "", "gate-too-few-options", "needs at least 2 low options"},
		{"Faith judged twice", "", "judgment-faith-twice", "Faith \"hindu\" already has judgment rules"},
		{"Judgment sends to an unknown Realm", "", "judgment-unknown-realm", "\"nowhere\" is not a Realm of the Cosmology"},
		{"Judgment rules without a fallback", "", "judgment-no-fallback", "the last rule must have no condition"},
		{"second death leaves a positive Imprint", "", "second-death-imprint-positive", "must be a negative Imprint"},
		{"Afterlife event of an unknown Realm", "", "event-unknown-realm", "broken reference realms=\"nowhere\""},
		{"Afterlife event changes a Life stat", "", "event-realm-bad-stat", "unknown stat \"health\""},
		{"Conversion to an unknown Faith", "", "conversion-unknown-faith", "faith \"no_such_faith\" is not a Faith a Life can convert to"},
		{"quest step leads to a missing step", "", "role-quest-missing-step", "broken reference next=\"nowhere\""},
		{"crossing for a Role without mortal travel rights", "", "role-crossing-no-mortal", "no rank with the \"mortal\" travel right"},
		{"Role of an unknown Realm", "", "role-unknown-realm", "realm \"nowhere\" is not a Realm of the Cosmology"},
		{"rank with an unknown travel right", "", "role-bad-travel-right", "unknown travel right \"teleport\""},
		{"top rank cannot Abide", "", "role-top-no-abide", "the top rank needs the Offer to Abide on the throne"},
		{"Territory default Faith is none", "testdata/world-bad-default-faith", "", "default_faith \"none\" must be a Faith other than none"},
		{"brief of an unknown Territory", "", "brief-unknown-territory", "brief of unknown Territory \"atlantis\""},
		{"brief of an unknown period", "", "brief-bad-period", "brief period \"1999-2001\" is not one of"},
		{"brief fact without a source", "", "brief-no-source", "fact 0 has no source"},
		{"card follows an unknown brief", "", "card-unknown-brief", "broken reference brief=\"atlantis/1900-1945\""},
		{"card with an invalid status", "", "card-bad-status", "status \"done\" must be \"draft\", \"checked\" or \"reviewed\""},
		{"choice id reserved by the action log", "", "choice-reserved-id", "is reserved for the action log"},
		{"card without a status", "", "card-missing-status", "status \"\" must be \"draft\", \"checked\" or \"reviewed\""},
		{"sensitive that is not a boolean", "", "card-bad-sensitive", "cannot unmarshal"},
		{"scenario window starts in the fixed past", "", "scenario-bad-window", "the past up to 2025 is fixed"},
		{"scenario touches an unknown Territory", "", "scenario-unknown-territory", "unknown Territory \"atlantis\""},
		{"scenario with an unknown modifier", "", "scenario-bad-modifier", "unknown modifier \"luck\""},
		{"World Line Shift toward an unknown scenario", "", "world-unknown-scenario", "broken reference world scenario \"no_such_scenario\""},
		{"phone call from far away without an apart or abroad guard", "", "wording-remote-call", "wording remote_call: \"wording_remote_call\""},
		{"spouse wording without a spouse guard", "", "wording-spouse", "wording spouse_wording: \"wording_spouse\""},
		{"school wording without a schooling guard", "", "wording-school", "wording school_wording: \"wording_school\""},
		{"parents rejoicing without a living parent guard", "", "wording-parents", "wording parents_joy: \"wording_parents\""},
		{"suicide card offering a choice", "", "heavy-suicide-choice", "must not offer choices"},
		{"sexual violence card naming a method", "", "heavy-method-word", "must not name a method"},
		{"assisted dying card that is not planned by the illness arc", "", "assisted-dying-ungated", "must be planned"},
		{"Office table missing Polities", "", "office-missing-polity", "no Office row for the Polities: dai_nam (1850)"},
		{"invalid Occupation ladder", "testdata/bad-occupation", "", "must have 3–6 ranks\nwhen expression\nbroken reference credentials=\ninvalid or duplicate card"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var out bytes.Buffer
			var err error
			if tc.overlay != "" {
				err = overlaid(t, tc.overlay).lint(&out)
			} else {
				err = Lint(tc.dir, &out)
			}
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("must be clean, got: %v\n%s", err, out.String())
				}
				return
			}
			if err == nil {
				t.Fatalf("must report an error containing %q, but was clean", tc.wantErr)
			}
			for _, want := range strings.Split(tc.wantErr, "\n") {
				if !strings.Contains(out.String(), want) {
					t.Fatalf("%q missing from the report:\n%s", want, out.String())
				}
			}
			if n := strings.Count(out.String(), "ERROR"); n != 1 && tc.overlay != "" {
				t.Fatalf("a bad fixture must produce exactly its own error, got %d:\n%s", n, out.String())
			}
		})
	}
	t.Run("invalid investment catalogue", func(t *testing.T) {
		t.Parallel()
		d := shipped(t)
		catalogue := strings.ReplaceAll(string(d.read("investment.yml")), "\r\n", "\n")
		holdings, spends, ok := strings.Cut(catalogue, "spends:\n")
		if !ok {
			t.Fatal("the investment catalogue is missing its spends section")
		}
		holdings = strings.Replace(holdings, "real_price: 200", "real_price: -1", 1)
		spends = strings.ReplaceAll(spends, "    dark: true\n", "")
		spends = strings.Replace(spends, "habit: tobacco", "habit: missing_habit", 1)
		spends = strings.Replace(spends, "cost: 0.015\n    health_cost: 1", "cost: 0.015\n    health_cost: 0", 1)
		d.write("investment.yml", []byte(holdings+"spends:\n"+spends))
		var out bytes.Buffer
		if err := d.lint(&out); err == nil {
			t.Fatal("the invalid investment catalogue passed")
		}
		for _, want := range []string{
			"asset \"bicycle\" needs a positive price",
			"broken reference habit=\"missing_habit\"",
			"Habit \"tobacco\" needs a spending option that grants it",
			"habit \"gambling\" needs positive Money and Health costs",
			"both bright and dark spending options",
		} {
			if !strings.Contains(out.String(), want) {
				t.Fatalf("missing %q from the linter report:\n%s", want, out.String())
			}
		}
	})
}

func TestLintRejectsInvalidOutfit(t *testing.T) {
	t.Parallel()
	base := shipped(t)
	raw := base.read("occupations.yml")
	outfit := []byte("    outfit: farmer\n")
	for _, tc := range []struct {
		name        string
		replacement []byte
		declare     bool
		want        string
	}{
		{"missing", nil, false, `Occupation "field_worker": missing outfit`},
		{"unknown", []byte("    outfit: astronaut\n"), false, `Occupation "field_worker": unknown outfit "astronaut"`},
		{"declared without a sprite", []byte("    outfit: astronaut\n"), true, `scene_vocab.yml: outfits: unsupported outfit "astronaut"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := &tree{t, maps.Clone(base.fs)}
			d.write("occupations.yml", bytes.Replace(raw, outfit, tc.replacement, 1))
			if tc.declare {
				vocab := d.read("scene_vocab.yml")
				withAstronaut := bytes.Replace(vocab, []byte(", artist]"), []byte(", artist, astronaut]"), 1)
				if bytes.Equal(vocab, withAstronaut) {
					t.Fatal("fixture did not extend the outfit vocabulary")
				}
				d.write("scene_vocab.yml", withAstronaut)
			}
			var report bytes.Buffer
			if err := d.lint(&report); err == nil || !strings.Contains(report.String(), tc.want) {
				t.Fatalf("want %s, got %v\n%s", tc.want, err, report.String())
			}
		})
	}
}

func TestLintRejectsMissingCauseMix(t *testing.T) {
	t.Parallel()
	d := shipped(t)
	raw := bytes.Clone(d.read("world/uk.yml"))
	// The generated mix is the last field of each annual row. Drop it from one year.
	if start := bytes.Index(raw, []byte(", cause_mix: ")); start >= 0 {
		end := start + bytes.IndexByte(raw[start:], '\n')
		raw = append(raw[:start], append([]byte("}"), raw[end:]...)...)
	}
	d.write("world/uk.yml", raw)
	var report bytes.Buffer
	if err := d.lint(&report); err == nil || !strings.Contains(report.String(), "cause_mix has unknown source") {
		t.Fatalf("contentlint accepted a Territory-year with no cause mix: %v\n%s", err, report.String())
	}
}

func TestLintRejectsRomanizedChineseNativeName(t *testing.T) {
	t.Parallel()
	d := shipped(t)
	raw := d.read("names/china.yml")
	broken := bytes.Replace(raw, []byte(`"native":"李"`), []byte(`"native":"Li"`), 1)
	if bytes.Equal(raw, broken) {
		t.Fatal("fixture did not replace a Chinese surname")
	}
	d.write("names/china.yml", broken)
	var report bytes.Buffer
	if err := d.lint(&report); err == nil || !strings.Contains(report.String(), "needs Han characters and pinyin") {
		t.Fatalf("contentlint did not reject a romanized native spelling: %v\n%s", err, report.String())
	}
}

// TestRelease: the release gate fails on drafts and passes once every card is reviewed.
func TestRelease(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	dir := overlaid(t, "card-unknown-brief-none").onDisk()
	// Start from no verdicts: the real review files carry humans' flags, which would reopen whole groups.
	if err := os.RemoveAll(filepath.Join(dir, "reviews")); err != nil {
		t.Fatal(err)
	}
	cards, err := review.List(dir)
	if err != nil || len(cards) == 0 {
		t.Fatalf("cards: %d, %v", len(cards), err)
	}
	set := func(statuses map[string]string) { // one pass over the content, whatever the number of cards
		t.Helper()
		if err := review.SetStatuses(dir, statuses); err != nil {
			t.Fatal(err)
		}
	}
	release := func() (string, error) {
		out.Reset()
		err := Release(dir, &out)
		return out.String(), err
	}

	// Any draft card: blocked.
	drafted := map[string]string{cards[0].Key: "draft"}
	set(drafted)
	if got, err := release(); err == nil || !strings.Contains(got, "draft: needs the AI pass") {
		t.Fatalf("release must fail on draft cards, got err=%v\n%s", err, got)
	}

	// Every card checked by the AI pass, but no human sample yet: blocked.
	checked := map[string]string{}
	for _, c := range cards {
		checked[c.Key] = "checked"
	}
	set(checked)
	if got, err := release(); err == nil || !strings.Contains(got, "the sample needs") {
		t.Fatalf("release must require a human sample per group, got err=%v\n%s", err, got)
	}

	// A human-reviewed sample of 20% of each group (and every sensitive card): open.
	need := map[string]int{}
	size := map[string]int{}
	for _, c := range cards {
		size[review.Group(c)]++
	}
	for g, n := range size {
		need[g] = (n*int(review.SampleShare*100) + 99) / 100
	}
	reviewed := map[string]string{}
	for _, c := range cards {
		if c.Sensitive || need[review.Group(c)] > 0 {
			reviewed[c.Key] = "reviewed"
			need[review.Group(c)]--
		}
	}
	set(reviewed)
	if got, err := release(); err != nil {
		t.Fatalf("release must pass with checked cards and a reviewed sample: %v\n%s", err, got)
	}

	// A human flag sends its whole group to a full review.
	flagged := cards[len(cards)-1]
	if err := review.Record(dir, flagged.Bucket, review.Verdict{Card: flagged.Key, By: "human", Verdict: "flag", Note: "Sai năm"}); err != nil {
		t.Fatal(err)
	}
	set(map[string]string{flagged.Key: "draft"})
	if got, err := release(); err == nil || !strings.Contains(got, "review it in full") {
		t.Fatalf("a flagged card must reopen its group in full, got err=%v\n%s", err, got)
	}
}

func TestLintRejectsSpendWiderThanItsPlannedCard(t *testing.T) {
	t.Parallel()
	d := shipped(t)
	raw := d.read("investment.yml")
	// The matchmaker row plans love_arranged_matchmaker (ages 16–32) a year on; opening the row up to 45 would take
	// the fee from Lives the card never reaches.
	wider := bytes.Replace(raw, []byte(`age >= 18 && age <= 31 && alive.partner == 0`), []byte(`age >= 18 && age <= 45 && alive.partner == 0`), 1)
	if bytes.Equal(raw, wider) {
		t.Fatal("fixture did not widen the matchmaker row")
	}
	d.write("investment.yml", wider)
	var report bytes.Buffer
	want := `spend "seek_partner_matchmaker" is open at ages 18–45, but the card "love_arranged_matchmaker"`
	if err := d.lint(&report); err == nil || !strings.Contains(report.String(), want) {
		t.Fatalf("want %s, got %v\n%s", want, err, report.String())
	}
}
