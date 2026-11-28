package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cestlavie/server/content"
)

// The report over the real content lists every catalog item (an item with no card must show as
// empty, never be missing), and the HTML page carries the data with no placeholder left.
func TestReportCoversEveryCatalogItem(t *testing.T) {
	out := t.TempDir()
	var stdout bytes.Buffer
	tmpl := "../../.agents/skills/content-coverage/assets/report.html"
	if err := run("../../content", "", "", out, tmpl, "../../.agents/skills/content-coverage/assets/targets.yml", "auto", "vi", &stdout); err != nil {
		t.Fatal(err)
	}
	jsons, _ := filepath.Glob(filepath.Join(out, "content-coverage-*.json"))
	htmls, _ := filepath.Glob(filepath.Join(out, "content-coverage-*.html"))
	if len(jsons) != 1 || len(htmls) != 1 {
		t.Fatalf("want one json and one html, got %v %v", jsons, htmls)
	}
	raw, _ := os.ReadFile(jsons[0])
	var rep Report
	if err := json.Unmarshal(raw, &rep); err != nil {
		t.Fatal(err)
	}
	b, err := content.Load(os.DirFS("../../content"))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{}
	for _, x := range b.World.Territories {
		want["territory"] = append(want["territory"], x.ID)
	}
	for _, x := range b.Pursuits {
		want["pursuit"] = append(want["pursuit"], x.ID)
	}
	for _, x := range b.Occupations {
		want["occupation"] = append(want["occupation"], x.ID)
	}
	want["faith"] = content.FaithIDs
	for _, x := range b.Scenarios {
		want["scenario"] = append(want["scenario"], x.ID)
	}
	for _, x := range b.Afterlife.Realms {
		want["realm"] = append(want["realm"], x.ID)
	}
	for _, x := range b.Afterlife.Roles {
		want["role"] = append(want["role"], x.ID)
	}
	for _, x := range b.Facts.Facts {
		want["fact"] = append(want["fact"], x.ID)
	}
	for _, x := range b.Life.Illness.Diseases {
		want["illness"] = append(want["illness"], x.ID)
	}
	want["heavy"] = content.HeavyTags
	for _, a := range arcs {
		want["arc"] = append(want["arc"], a.id)
	}
	for _, d := range rep.Dimensions {
		have := map[string]bool{}
		for _, r := range d.Rows {
			have[r.Key] = true
		}
		for _, id := range want[d.ID] {
			if !have[id] {
				t.Errorf("dimension %s misses %s", d.ID, id)
			}
		}
		delete(want, d.ID)
	}
	if len(want) > 0 {
		t.Errorf("dimensions missing from the report: %v", want)
	}
	cards := len(b.Events) + len(b.Moments) + len(b.AfterlifeMoments)
	for _, r := range b.Afterlife.Roles {
		cards += len(r.Crossings)
		for _, q := range r.Quests {
			cards += len(q.Steps)
		}
	}
	if rep.Totals.Cards != cards {
		t.Errorf("cards = %d, want %d", rep.Totals.Cards, cards)
	}
	page, _ := os.ReadFile(htmls[0])
	if strings.Contains(string(page), dataMark) || !strings.Contains(string(page), `"content_version":"`+b.Version) {
		t.Error("html page does not carry the report data")
	}
}
