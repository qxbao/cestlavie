package engine_test

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

var update = flag.Bool("update", false, "rewrite the golden file")

func loadSample(t *testing.T) *content.Bundle {
	t.Helper()
	b, err := content.Load(os.DirFS("../../../content"))
	if err != nil {
		t.Fatalf("sample content must be valid: %v", err)
	}
	return b
}

// segment is a stretch of simulation between two choices.
type segment struct {
	Years  []engine.Year  `json:"years"`
	Choice string         `json:"choice,omitempty"`
	Result []engine.Entry `json:"result,omitempty"`
}

// play runs a whole Life, always taking the first option of every card.
func play(t *testing.T, c *content.Bundle, seed uint64, birth int) ([]segment, []string) {
	t.Helper()
	l := engine.Start(c, seed, birth)
	var segs []segment
	var log []string
	for {
		seg := segment{Years: l.Advance()}
		if l.Status() == engine.Dead {
			return append(segs, seg), log
		}
		d := l.Pending()
		if d == nil {
			t.Fatalf("Advance stopped without death or a decision card")
		}
		seg.Choice = d.Choices[0].ID
		res, err := l.Choose(seg.Choice)
		if err != nil {
			t.Fatal(err)
		}
		seg.Result = res
		log = append(log, seg.Choice)
		segs = append(segs, seg)
	}
}

// A sample Life runs birth → years with events → decision card → death.
func TestSampleLifeRunsToDeath(t *testing.T) {
	c := loadSample(t)
	segs, log := play(t, c, 7, 1900)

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

// Same seed + choice log + content version → event sequence identical to the golden file.
func TestGoldenReplay(t *testing.T) {
	c := loadSample(t)
	const seed, birth = 7, 1900
	segs, log := play(t, c, seed, birth)

	// Replaying the log must reproduce the original final segment (how the server rebuilds a Life).
	l, err := engine.Replay(c, seed, birth, log)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := l.Advance(), segs[len(segs)-1].Years; !reflect.DeepEqual(got, want) {
		t.Fatalf("replay differs from the original run")
	}

	got, err := json.MarshalIndent(map[string]any{
		"seed": seed, "birth_year": birth, "content_version": c.Version,
		"choices": log, "segments": segs,
	}, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join("testdata", "golden.json")
	if *update {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, append(got, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("golden file missing (run with -update): %v", err)
	}
	// Normalize CRLF: git on Windows may rewrite line endings of the golden file.
	if strings.ReplaceAll(string(want), "\r\n", "\n") != string(append(got, '\n')) {
		t.Fatalf("event sequence differs from golden %s; if the change is intended, rerun with -update", path)
	}
}
