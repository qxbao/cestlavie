// Loại đầu vào: tử vong trong golden replay

package engine_test

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

// Match cause language on the existing death line. Allow a short label or narration.
var deathProbeCause = regexp.MustCompile(`(?i)bệnh|dịch|tai nạn|tả|\blao\b|ung thư|đột quỵ|suy thận|sa sút trí tuệ|quá liều|thiếu ăn|biến chứng|nhồi máu|suy tim|tim mạch|viêm|nhiễm|sốt|già yếu|tuổi già|tuổi cao|sinh non|sơ sinh|sản khoa|sinh nở|nạn đói|chết đói|chết đuối|xung đột|chiến|tử trận|bị giết|sát hại|bạo lực|ngộ độc|thiên tai|cháy|chấn thương`)

func TestDeathCauseGolden(t *testing.T) {
	t.Run("tu_vong_trong_golden_replay", func(t *testing.T) {
		raw, err := os.ReadFile("testdata/golden.json")
		if err != nil {
			t.Fatal(err)
		}
		var golden struct {
			Segments []struct {
				Stage string
				Years []struct {
					Year, Age int
					Died      bool
					Entries   []struct {
						EventID string `json:"event_id"`
						Title   string
						Text    string
					}
				}
			}
		}
		if err := json.Unmarshal(raw, &golden); err != nil {
			t.Fatal(err)
		}
		deaths := 0
		for _, segment := range golden.Segments {
			if segment.Stage != "life" {
				continue
			}
			for _, year := range segment.Years {
				if !year.Died {
					continue
				}
				deaths++
				var line string
				for _, entry := range year.Entries {
					if entry.EventID == "death" {
						line = strings.TrimSpace(entry.Title + " " + entry.Text)
						break
					}
				}
				if !deathProbeCause.MatchString(line) {
					t.Errorf("golden Life death in %d at age %d has no cause on its death line: %q", year.Year, year.Age, line)
				}
			}
		}
		if deaths == 0 {
			t.Fatal("golden replay contains no mortal death")
		}
	})
}
