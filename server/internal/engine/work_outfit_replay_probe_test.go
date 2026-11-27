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
		// Fingerprint the pre-outfit replay so refreshing the golden file cannot
		// hide a simulation change during Phase 9b-2.
		const baseline = "736b0966d54f198d745937675137d3a54ccb0b4cd832f5b6562297191eb6d0e5"
		if got := fmt.Sprintf("%x", sha256.Sum256(normalized)); got != baseline {
			t.Errorf("golden replay changed beyond content_version: got fingerprint %s, want %s", got, baseline)
		}
	})
}
