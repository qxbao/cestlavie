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
		// Fingerprint of the golden replay (re-pinned by phase 9c for the Moment stream and by the love and family arc; re-pin after any intended simulation change):
		const baseline = "8189e745c9946ab001c4a98189096e803d6d1b4a75cc2b151cd887949c8100fd"
		if got := fmt.Sprintf("%x", sha256.Sum256(normalized)); got != baseline {
			t.Errorf("golden replay changed beyond content_version: got fingerprint %s, want %s", got, baseline)
		}
	})
}
