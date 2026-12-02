package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const baseCard = `- id: bribe
  status: reviewed
  sensitive: true
  title: Cánh cửa quan trường
  text: Một giấy phép nằm trong tay {name}.
  when: age >= 18
  choices:
    - id: pay
      label: Đút lót
      outcomes:
        - weight: 3
          text: Giấy phép được cấp.
          effects: { wealth: -4 }
          odds:
            - { when: "underworld >= 30", mult: 1.5, why: bạn biết cách chuyển tiền kín đáo }
`

const baseI18n = `export const vi = {
  stats: {
    heat: "Hiềm nghi",
  },
  afterlife: {
    drop: "Buông bỏ",
  },
};
`

const briefPath = "content/briefs/uk/1900-1945.yml"
const baseBrief = `facts:
  - text: The first buses crossed the bridge.
    source: an_archive
    note:
      id: history-uk-bus
      status: draft
      text: Xe buýt chạy qua cầu.
`

// repo makes a git repository with the base files committed, then applies edit to the card file.
func repo(t *testing.T, editCard, editI18n func(string) string) string {
	t.Helper()
	dir := t.TempDir()
	write := func(rel, s string) {
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gitDo := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t", "-c", "core.autocrlf=false"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write("content/events/a.yml", baseCard)
	write(briefPath, baseBrief)
	write("web/src/i18n.ts", baseI18n)
	gitDo("init", "-q")
	gitDo("add", ".")
	gitDo("commit", "-q", "-m", "base")
	write("content/events/a.yml", editCard(baseCard))
	write("web/src/i18n.ts", editI18n(baseI18n))
	return dir
}

func same(s string) string { return s }

func TestPolishGuardrail(t *testing.T) {
	t.Parallel()
	t.Run("only note wording is polishable in a brief", func(t *testing.T) {
		t.Parallel()
		dir := repo(t, same, same)
		path := filepath.Join(dir, briefPath)
		for _, change := range []struct {
			from, to string
			allowed  bool
		}{
			{"Xe buýt chạy qua cầu.", "Xe buýt bắt đầu qua cầu.", true},
			{"The first buses", "The last buses", false},
			{"an_archive", "other_archive", false},
		} {
			if err := os.WriteFile(path, []byte(strings.Replace(baseBrief, change.from, change.to, 1)), 0o644); err != nil {
				t.Fatal(err)
			}
			r, err := run(dir, "HEAD")
			if err != nil {
				t.Fatal(err)
			}
			if change.allowed && (len(r.errors) != 0 || len(r.changed) != 1) {
				t.Fatalf("note wording should pass: %+v", r)
			}
			if !change.allowed && !strings.Contains(strings.Join(r.errors, "\n"), "is not player text") {
				t.Fatalf("%q should be guarded: %+v", change.from, r)
			}
		}
	})
	for _, tc := range []struct {
		name       string
		card, i18n func(string) string
		errs       []string // substrings expected among the errors (none = must pass)
		warns      []string
	}{
		{"wording only passes, sensitive and reviewed cards are pointed out", func(s string) string {
			return strings.Replace(s, "Giấy phép được cấp.", "Tờ giấy phép được đóng dấu ngay trong ngày.", 1)
		}, func(s string) string { return strings.Replace(s, `"Buông bỏ"`, `"Buông tay"`, 1) }, nil,
			[]string{"sensitive card bribe", "human-reviewed card bribe"}},
		{"a condition is not wording", func(s string) string { return strings.Replace(s, "age >= 18", "age >= 16", 1) }, same,
			[]string{"is not player text"}, nil},
		{"an id is not wording", func(s string) string { return strings.Replace(s, "- id: pay", "- id: bribe_pay", 1) }, same,
			[]string{"is not player text"}, nil},
		{"the status is not wording", func(s string) string { return strings.Replace(s, "status: reviewed", "status: draft", 1) }, same,
			[]string{"is not player text"}, nil},
		{"a lost placeholder", func(s string) string { return strings.Replace(s, "tay {name}.", "tay một viên chức.", 1) }, same,
			[]string{"placeholders changed"}, nil},
		{"an English system word", func(s string) string {
			return strings.Replace(s, "bạn biết cách chuyển tiền kín đáo", "Heat của bạn còn thấp", 1)
		}, same, []string{`English system word "Heat"`}, nil},
		{"an old-style tone mark", func(s string) string {
			return strings.Replace(s, "Giấy phép được cấp.", "Mọi việc êm xuôi, giấy phép được cấp hoà bình.", 1)
		}, same, []string{"old-style tone mark"}, nil},
		{"quỷ is not an old-style tone mark", func(s string) string {
			return strings.Replace(s, "Giấy phép được cấp.", "Quỷ sai đóng dấu, giấy phép được cấp.", 1)
		}, same, nil, nil},
		{"a proper name in lowercase", func(s string) string {
			return strings.Replace(s, "Giấy phép được cấp.", "Giấy phép được cấp ở Uổng tử thành.", 1)
		}, same, []string{`proper name "Uổng tử thành" must be written "Uổng Tử Thành"`}, nil},
		{"a common noun that is also a name stays lowercase", func(s string) string {
			return strings.Replace(s, "Giấy phép được cấp.", "Giấy phép được cấp trước miếu thổ địa.", 1)
		}, same, nil, nil},
		{"a moralising word is a warning", func(s string) string {
			return strings.Replace(s, "Giấy phép được cấp.", "Giấy phép được cấp, nhưng lương tâm bạn day dứt.", 1)
		}, same, nil, []string{"judges the choice"}},
		{"a fixed display name", same, func(s string) string { return strings.Replace(s, `"Hiềm nghi"`, `"Nghi ngờ"`, 1) },
			[]string{"fixed display names"}, nil},
		{"an i18n key", same, func(s string) string { return strings.Replace(s, "drop:", "dropIt:", 1) },
			[]string{"only the string value may change"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r, err := run(repo(t, tc.card, tc.i18n), "HEAD")
			if err != nil {
				t.Fatal(err)
			}
			all := strings.Join(r.errors, "\n")
			if len(tc.errs) == 0 && len(r.errors) > 0 {
				t.Fatalf("unexpected errors:\n%s", all)
			}
			for _, want := range tc.errs {
				if !strings.Contains(all, want) {
					t.Errorf("missing error %q in:\n%s", want, all)
				}
			}
			warns := strings.Join(r.warnings, "\n")
			for _, want := range tc.warns {
				if !strings.Contains(warns, want) {
					t.Errorf("missing warning %q in:\n%s", want, warns)
				}
			}
		})
	}
}

func TestLedgerSkipsWhatWasPolished(t *testing.T) {
	t.Parallel()
	dir := repo(t, same, same)
	due := func() string {
		t.Helper()
		var b strings.Builder
		if err := todo(dir, "polish", nil, &b); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	if got := due(); !strings.Contains(got, "  bribe\n") || !strings.Contains(got, "web/src/i18n.ts") {
		t.Fatalf("before any polish every unit is due:\n%s", got)
	}

	// Polish the card (or read it and leave it as is), then record the file: it is no longer due.
	var b strings.Builder
	if err := record(dir, "polish", []string{"../content/events/a.yml"}, nil, &b); err != nil {
		t.Fatal(err)
	}
	// The refine pass keeps its own ledger: the polished card is still due there until refined.
	var rb strings.Builder
	if err := todo(dir, "refine", []string{"content/events/a.yml"}, &rb); err != nil || !strings.Contains(rb.String(), "  bribe\n") {
		t.Fatalf("the refine ledger must not see the polish record: %v\n%s", err, rb.String())
	}
	if err := record(dir, "refine", []string{"content/events/a.yml"}, []string{"nope"}, &rb); err == nil {
		t.Fatal("-only with an unknown card must fail")
	}
	if got := due(); strings.Contains(got, "  bribe\n") || !strings.Contains(got, "web/src/i18n.ts") {
		t.Fatalf("a recorded card must be skipped, the rest stays due:\n%s", got)
	}
	// The guardrail ignores the ledger itself.
	if r, err := run(dir, "HEAD"); err != nil || len(r.errors) > 0 {
		t.Fatalf("the ledger must not trip the guardrail: %v %v", err, r.errors)
	}

	// Someone edits the card's wording later: it is due again.
	p := filepath.Join(dir, "content/events/a.yml")
	raw, _ := os.ReadFile(p)
	if err := os.WriteFile(p, []byte(strings.Replace(string(raw), "Giấy phép được cấp.", "Giấy phép về tay bạn.", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := due(); !strings.Contains(got, "  bribe\n") {
		t.Fatalf("a card edited after its polish must be due again:\n%s", got)
	}

	if got := due(); !strings.Contains(got, "  history-uk-bus\n") {
		t.Fatalf("a history note must be due before polish:\n%s", got)
	}
	if err := record(dir, "polish", []string{briefPath}, nil, &b); err != nil {
		t.Fatal(err)
	}
	p = filepath.Join(dir, briefPath)
	if err := os.WriteFile(p, []byte(strings.Replace(baseBrief, "The first buses", "The last buses", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := due(); strings.Contains(got, "  history-uk-bus\n") {
		t.Fatalf("an English fact edit must leave a recorded note current:\n%s", got)
	}
	if err := os.WriteFile(p, []byte(strings.Replace(baseBrief, "Xe buýt chạy qua cầu.", "Xe buýt bắt đầu qua cầu.", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := due(); !strings.Contains(got, "  history-uk-bus\n") {
		t.Fatalf("edited note wording must be due again:\n%s", got)
	}
}

func TestStatusChangeNeedsAVerdict(t *testing.T) {
	t.Parallel()
	toDraft := func(s string) string { return strings.Replace(s, "status: reviewed", "status: draft", 1) }
	dir := repo(t, toDraft, same)
	if r, _ := run(dir, "HEAD"); len(r.errors) == 0 {
		t.Fatal("a status change without a review verdict must be an error")
	}
	// The review page flagged the card: the same change is a human review, not the voice pass.
	verdicts := "- card: bribe\n  by: human\n  verdict: flag\n  note: Sai năm\n"
	if err := os.WriteFile(filepath.Join(dir, "content", "reviews", "unbucketed.yml"), []byte(verdicts), 0o644); err != nil {
		if err := os.MkdirAll(filepath.Join(dir, "content", "reviews"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "content", "reviews", "unbucketed.yml"), []byte(verdicts), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r, err := run(dir, "HEAD")
	if err != nil || len(r.errors) > 0 || len(r.info) != 1 {
		t.Fatalf("a flagged card going back to draft is a review, got err=%v errors=%v info=%v", err, r.errors, r.info)
	}
}
