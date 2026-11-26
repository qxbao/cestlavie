package engine_test

import (
	"os"
	"path/filepath"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

// A card that follows a brief is drawn only in that brief's Territory and period, even when its own
// condition is always true: history cards of other buckets never reach a Life.
func TestBriefCardStaysInItsBucket(t *testing.T) {
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("../../../content")); err != nil {
		t.Fatal(err)
	}
	card := `- id: bucket_probe
  status: draft
  brief: vietnam_north/1945-1975
  title: Thử
  text: Thử.
  when: "true"
  weight: 1000
  outcomes:
    - weight: 1
      text: Thử.
`
	if err := os.WriteFile(filepath.Join(dir, "events", "zz_bucket_probe.yml"), []byte(card), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := content.Load(os.DirFS(dir))
	if err != nil {
		t.Fatal(err)
	}
	seen := func(b engine.Birth) (in, out int) {
		for seed := range uint64(12) { // some Lives end before 1945
			r := probePlay(t, c, seed+1, b)
			for year, ids := range r.ids {
				for _, id := range ids {
					if id != "bucket_probe" {
						continue
					}
					if b.Territory == "vietnam_north" && year >= 1945 && year <= 1975 {
						in++
					} else {
						out++
					}
				}
			}
		}
		return in, out
	}
	if in, out := seen(engine.Birth{Year: 1935, Territory: "vietnam_north"}); in == 0 || out != 0 {
		t.Fatalf("a Life in Tonkin from 1935 meets the 1945–1975 card %d times inside the period and %d times outside", in, out)
	}
	if _, out := seen(engine.Birth{Year: 1935, Territory: "china"}); out != 0 {
		t.Fatalf("a Life in China met a Tonkin card %d times", out)
	}
}
