// Loại đầu vào: danh mục trang phục, nghề nông nghiệp, nghề công nghiệp, nghề dịch vụ, nghề sáng, nghề xám, nghề tối, nghề thiếu trang phục, nghề có trang phục ngoài danh mục, trang phục rỗng

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestWorkOutfitsContentProbe(t *testing.T) {
	const source = "../../content"
	read := func(name string, target any) {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join(source, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := yaml.Unmarshal(raw, target); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	var vocab struct {
		Outfits []string
	}
	read("scene_vocab.yml", &vocab)
	known := make(map[string]bool, len(vocab.Outfits))
	t.Run("OutfitCatalogue", func(t *testing.T) {
		for _, name := range vocab.Outfits {
			if strings.TrimSpace(name) == "" || known[name] {
				t.Errorf("outfit names must be nonempty and unique, got %q", name)
			}
			known[name] = true
		}
		if n := len(known); n < 7 || n > 13 {
			t.Errorf("got %d outfit names, want about ten", n)
		}
		var report bytes.Buffer
		if err := Lint(source, &report); err != nil {
			t.Errorf("authored content must pass contentlint: %v\n%s", err, &report)
		}
	})

	var catalogue struct {
		Occupations []struct {
			ID, Sector, Kind, Outfit string
		}
	}
	read("occupations.yml", &catalogue)
	t.Run("OccupationOutfitVariety", func(t *testing.T) {
		used := make(map[string]bool)
		for _, job := range catalogue.Occupations {
			if known[job.Outfit] {
				used[job.Outfit] = true
			}
		}
		if len(used) < 5 {
			t.Errorf("the Occupation catalogue uses only %d distinct declared outfits", len(used))
		}
	})
	for _, group := range []string{"agriculture", "industry", "services", "bright", "grey", "dark"} {
		t.Run(group, func(t *testing.T) {
			seen := 0
			var invalid []string
			for _, job := range catalogue.Occupations {
				if job.Sector != group && job.Kind != group {
					continue
				}
				seen++
				if !known[job.Outfit] {
					invalid = append(invalid, job.ID+"="+job.Outfit)
				}
			}
			if seen == 0 {
				t.Errorf("no Occupations in group %s", group)
			}
			if len(invalid) > 0 {
				t.Errorf("%d Occupations have outfits outside scene_vocab.yml: %s", len(invalid), strings.Join(invalid, ", "))
			}
		})
	}

	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(source)); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		outfit string
		omit   bool
	}{
		{name: "MissingOutfit", omit: true},
		{name: "UnknownOutfit", outfit: "unlisted_diving_suit"},
		{name: "EmptyOutfit"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var document map[string]any
			read("occupations.yml", &document)
			jobs, ok := document["occupations"].([]any)
			if !ok || len(jobs) == 0 {
				t.Fatal("the fixture needs a real Occupation")
			}
			job, ok := jobs[0].(map[string]any)
			if !ok {
				t.Fatal("expected an Occupation mapping")
			}
			if tc.omit {
				delete(job, "outfit")
			} else {
				job["outfit"] = tc.outfit
			}
			raw, err := yaml.Marshal(document)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "occupations.yml"), raw, 0o644); err != nil {
				t.Fatal(err)
			}
			var report bytes.Buffer
			err = Lint(dir, &report)
			if err == nil {
				t.Fatal("contentlint accepted an Occupation with an invalid outfit")
			}
			if !strings.Contains(strings.ToLower(report.String()+err.Error()), "outfit") {
				t.Fatalf("contentlint rejected the fixture without identifying its outfit problem: %v\n%s", err, &report)
			}
		})
	}
}
