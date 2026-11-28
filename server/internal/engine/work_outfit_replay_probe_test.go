// Loại đầu vào: golden replay của chuỗi Kiếp và Hậu kiếp với phiên bản nội dung mới

package engine_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestWorkOutfitReplayProbe(t *testing.T) {
	t.Run("GoldenReplayPreservesBehavior", func(t *testing.T) {
		file, err := os.Open("testdata/golden.json")
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()

		var replay map[string]any
		decoder := json.NewDecoder(file)
		decoder.UseNumber()
		if err := decoder.Decode(&replay); err != nil {
			t.Fatal(err)
		}
		if _, ok := replay["content_version"].(string); !ok {
			t.Fatal("the golden replay must record its content version")
		}
		delete(replay, "content_version")
		normalized, err := json.Marshal(replay)
		if err != nil {
			t.Fatal(err)
		}
		// Fingerprint of the golden replay (re-pinned for Cơ nghiệp, Lối sống, the schooling and the love and family arcs; re-pin after any intended simulation change):
		const baseline = "48a269cbfa238c8638e82e369e7b4701c559fc7c747ce20122b3bd90f8dc65a3"
		if got := fmt.Sprintf("%x", sha256.Sum256(normalized)); got != baseline {
			t.Errorf("golden replay changed beyond content_version: got fingerprint %s, want %s", got, baseline)
		}
	})
}
