//go:build balance

// Loại đầu vào: underworld absent, christianity absent, islam absent, norse absent

package main_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"cestlavie/server/content"
	"gopkg.in/yaml.v3"
)

func TestPhase9AfterDeathRejectsMissingCosmologies(t *testing.T) {
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	const gate = "TestAfterDeathDoesNotPunishDarkLives"
	for _, cosmology := range []string{"underworld", "christianity", "islam", "norse"} {
		t.Run(cosmology+"_absent", func(t *testing.T) {
			workspace := t.TempDir()
			fixture := filepath.Join(workspace, "content")
			if err := os.CopyFS(fixture, os.DirFS("../../content")); err != nil {
				t.Fatal(err)
			}
			redirectPhase9Judgments(t, fixture, cosmology)
			bundle, err := content.Load(os.DirFS(fixture))
			if err != nil {
				t.Fatalf("invalid probe content: %v", err)
			}
			if bundle.Afterlife.Cosmology(cosmology) == nil {
				t.Fatalf("fixture dropped %q from the Cosmology catalog", cosmology)
			}
			for _, judgment := range bundle.Afterlife.Judgments {
				if judgment.Cosmology == cosmology {
					t.Fatalf("fixture still permits Judgment into %q", cosmology)
				}
			}

			cmd := exec.CommandContext(t.Context(), binary, "-test.run=^"+gate+"$")
			cmd.Dir = filepath.Join(workspace, "tools", "balancesim")
			if err := os.MkdirAll(cmd.Dir, 0o755); err != nil {
				t.Fatal(err)
			}
			output, err := cmd.CombinedOutput()
			if err == nil {
				t.Fatalf("%s passed with no dark or bright Souls judged by %s\n%s", gate, cosmology, output)
			}
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 1 || !strings.Contains(string(output), "--- FAIL: "+gate+" (") {
				t.Fatalf("%s did not fail through a test assertion: %v\n%s", gate, err, output)
			}
		})
	}
}

// Preserve the catalog, Faiths, and denominations. Substitute another Cosmology's
// Judgment rules so only the absence of the selected Cosmology is guaranteed.
func redirectPhase9Judgments(t *testing.T, fixture, absent string) {
	t.Helper()
	type judgmentFile struct {
		Judgments []content.Judgment `yaml:"judgment"`
	}
	files := []string{"judgment.yml", "judgment_west.yml"}
	documents := make([]judgmentFile, len(files))
	var replacement content.Judgment
	wantReplacement := "underworld"
	if absent == "underworld" {
		wantReplacement = "christianity"
	}
	for i, name := range files {
		path := filepath.Join(fixture, "afterlife", name)
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := yaml.Unmarshal(data, &documents[i]); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		for _, judgment := range documents[i].Judgments {
			if judgment.Cosmology == wantReplacement && len(judgment.Branches) == 0 {
				replacement = judgment
			}
		}
	}
	if replacement.Cosmology == "" {
		t.Fatalf("no replacement Judgment for %s", absent)
	}
	for i, file := range files {
		changed := false
		for j := range documents[i].Judgments {
			judgment := &documents[i].Judgments[j]
			if judgment.Cosmology == absent {
				judgment.Cosmology, judgment.Rules = replacement.Cosmology, replacement.Rules
				changed = true
			}
		}
		if changed {
			data, err := yaml.Marshal(documents[i])
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(fixture, "afterlife", file), data, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
}
