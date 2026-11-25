// Loại đầu vào: untagged sample content, event card with an unknown scene tag (flow list), unknown scene tag in a block list, known tag mixed with an unknown one, card with a known scene tag, Afterlife event card with an unknown scene tag

package main

// Black-box probe of the scene-tag vocabulary check of phase 8a, through Lint (the command's entry).
// Cards take tags as `scene: [market, night, fire]` (docs/game-design.md, Scenes and graphics); the
// vocabulary file is not assumed: a known tag is any of the design's examples that Lint accepts.

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var probeEventStart = regexp.MustCompile(`(?m)^- id: ([a-z0-9_]+)[ \t]*$`)

// probeTagFirstEvent copies the sample content and gives the first event of events/<file> the scene
// lines `tagLines` (already indented as event keys).
func probeTagFirstEvent(t *testing.T, file, tagLines string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("../../content")); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "events", file)
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	s := strings.ReplaceAll(string(raw), "\r\n", "\n")
	// Drop event-level tags the card may already have, so only the probe's tags count.
	var keep []string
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
		keep = append(keep, line)
	}
	s = strings.Join(keep, "\n")
	loc := probeEventStart.FindStringIndex(s)
	if loc == nil {
		t.Fatalf("no event in %s", file)
	}
	s = s[:loc[1]] + "\n" + tagLines + s[loc[1]:]
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func probeLint(dir string) (string, error) {
	var out bytes.Buffer
	err := Lint(dir, &out)
	return out.String(), err
}

func probeKnownTag(t *testing.T) string {
	t.Helper()
	for _, tag := range []string{"market", "night", "fire", "war", "flood", "famine"} {
		if _, err := probeLint(probeTagFirstEvent(t, "life_systems.yml", "  scene: ["+tag+"]")); err == nil {
			return tag
		}
	}
	t.Fatal("none of the design's example scene tags (market, night, fire…) is accepted on a card")
	return ""
}

func TestSceneTagsProbe(t *testing.T) {
	const bad = "no_such_scene_tag_zq"

	reject := func(t *testing.T, dir string) {
		t.Helper()
		out, err := probeLint(dir)
		if err == nil {
			t.Fatalf("an unknown scene tag must be rejected, but the content was clean:\n%s", out)
		}
		if !strings.Contains(out+err.Error(), bad) {
			t.Fatalf("the report must name the unknown tag %q:\n%s\n%v", bad, out, err)
		}
	}

	t.Run("untagged sample content", func(t *testing.T) {
		if out, err := probeLint("../../content"); err != nil {
			t.Fatalf("the sample content must be clean: %v\n%s", err, out)
		}
	})

	t.Run("card with a known scene tag", func(t *testing.T) {
		probeKnownTag(t)
	})

	t.Run("event card with an unknown scene tag (flow list)", func(t *testing.T) {
		reject(t, probeTagFirstEvent(t, "life_systems.yml", "  scene: ["+bad+"]"))
	})

	t.Run("unknown scene tag in a block list", func(t *testing.T) {
		reject(t, probeTagFirstEvent(t, "life_systems.yml", "  scene:\n    - "+bad))
	})

	t.Run("known tag mixed with an unknown one", func(t *testing.T) {
		known := probeKnownTag(t)
		reject(t, probeTagFirstEvent(t, "life_systems.yml", "  scene: ["+known+", "+bad+"]"))
	})

	t.Run("Afterlife event card with an unknown scene tag", func(t *testing.T) {
		reject(t, probeTagFirstEvent(t, "afterlife_courts.yml", "  scene: ["+bad+"]"))
	})
}
