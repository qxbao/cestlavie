// Loại đầu vào: brief theo Lãnh thổ và giai đoạn (54 nhóm), nguồn chỉ có tên, nguồn có một liên kết, nguồn có nhiều liên kết, ghi chú qua quy trình duyệt

package devreview_test

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"cestlavie/server/content/review"
	"cestlavie/server/internal/devreview"
)

type briefFact struct {
	Text   string `yaml:"text"`
	Source string `yaml:"source"`
}

type reviewNote struct {
	Key     string                     `json:"key"`
	Brief   string                     `json:"brief"`
	Bucket  string                     `json:"bucket"`
	Status  string                     `json:"status"`
	Verdict string                     `json:"verdict"`
	Note    string                     `json:"note"`
	Text    string                     `json:"text"`
	Source  json.RawMessage            `json:"source"`
	Body    map[string]json.RawMessage `json:"body"`
}

var citationURL = regexp.MustCompile(`https?://[^\s"<>)\],]+`)
var vietnameseLetter = regexp.MustCompile(`[À-ÖØ-öø-ÿĂăĐđƠơƯưẠ-ỹ]`)

func normalizedWords(s string) string { return strings.Join(strings.Fields(s), " ") }

func (note reviewNote) preserves(source string) bool {
	if source == "" {
		return false
	}
	// The review API exposes the source either directly or as part of the reviewed record.
	for _, raw := range []json.RawMessage{note.Source, note.Body["source"], note.Body["sources"]} {
		var citation string
		if json.Unmarshal(raw, &citation) == nil && normalizedWords(citation) == normalizedWords(source) {
			return true
		}
		links := citationURL.FindAllString(source, -1)
		if len(links) == 0 {
			continue
		}
		cited := citationURL.FindAllString(string(raw), -1)
		allLinksCited := true
		for _, link := range links {
			found := false
			for _, got := range cited {
				if strings.TrimRight(got, `".;`) == strings.TrimRight(link, `".;`) {
					found = true
					break
				}
			}
			allLinksCited = allLinksCited && found
		}
		if allLinksCited {
			return true
		}
	}
	return false
}

func reviewRequest(t *testing.T, handler http.Handler, method, route, body string) []byte {
	t.Helper()
	req := httptest.NewRequest(method, "/dev/review/"+route, strings.NewReader(body))
	req.RemoteAddr = "127.0.0.1:5000"
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("%s review/%s returned %d: %s", method, route, res.Code, res.Body)
	}
	return res.Body.Bytes()
}

func reviewCatalogue(t *testing.T, handler http.Handler) []reviewNote {
	t.Helper()
	var notes []reviewNote
	if err := json.Unmarshal(reviewRequest(t, handler, http.MethodGet, "cards", ""), &notes); err != nil {
		t.Fatal(err)
	}
	return notes
}

func TestHistoryNotesFromBriefsThroughReview(t *testing.T) {
	const contentDir = "../../../content"
	mux := http.NewServeMux()
	devreview.Register(mux, contentDir)
	cards := reviewCatalogue(t, mux)
	byBucket := make(map[string][]reviewNote)
	for _, card := range cards {
		bucket := card.Brief
		if bucket == "" {
			bucket = card.Bucket
		}
		byBucket[bucket] = append(byBucket[bucket], card)
	}

	briefs, err := fs.Glob(os.DirFS(contentDir), "briefs/*/*.yml")
	if err != nil || len(briefs) == 0 {
		t.Fatalf("locate sourced fact briefs: %v (%d files)", err, len(briefs))
	}
	matched := make(map[string]briefFact)
	var coverage [3]int
	for _, name := range briefs {
		bucket := strings.TrimSuffix(strings.TrimPrefix(name, "briefs/"), ".yml")
		t.Run("brief/"+bucket, func(t *testing.T) {
			raw, err := fs.ReadFile(os.DirFS(contentDir), name)
			if err != nil {
				t.Fatal(err)
			}
			var brief struct{ Facts []briefFact }
			if err := yaml.Unmarshal(raw, &brief); err != nil {
				t.Fatal(err)
			}
			count := 0
			for _, card := range byBucket[bucket] {
				for _, fact := range brief.Facts {
					if !card.preserves(fact.Source) {
						continue
					}
					var text string
					_ = json.Unmarshal(card.Body["text"], &text)
					if text == "" {
						text = card.Text
					}
					if !vietnameseLetter.MatchString(text) || strings.Contains(normalizedWords(text), normalizedWords(fact.Text)) {
						t.Errorf("%s: expected a Vietnamese note for the brief fact", card.Key)
					}
					if card.Status != "draft" {
						// A legitimate review can advance the status after the notes land.
						verdicts, err := review.Verdicts(contentDir, card.Bucket)
						if err != nil {
							t.Fatal(err)
						}
						reviewer := map[string]string{"checked": "ai", "reviewed": "human"}[card.Status]
						approved := false
						for _, verdict := range verdicts {
							approved = approved || (verdict.Card == card.Key && verdict.By == reviewer && verdict.Verdict == "ok")
						}
						if !approved {
							t.Errorf("%s: expected draft or a recorded review, got %q", card.Key, card.Status)
						}
					}
					coverage[min(2, len(citationURL.FindAllString(fact.Source, -1)))]++
					matched[card.Key] = fact
					count++
					break
				}
			}
			if count == 0 {
				t.Error("the review catalogue has no note preserving a source from this brief")
			}
		})
	}
	for i, label := range []string{"nguồn chỉ có tên", "nguồn có một liên kết", "nguồn có nhiều liên kết"} {
		t.Run(label, func(t *testing.T) {
			if coverage[i] == 0 {
				t.Error("no reviewable note preserves this form of citation")
			}
		})
	}
	if len(matched) < 250 { // the phase-8 wave shipped about 300 notes; later waves only add
		t.Errorf("expected at least 250 distinct sourced history notes in the review catalogue, got %d", len(matched))
	}

	t.Run("ghi chú qua quy trình duyệt", func(t *testing.T) {
		for _, card := range cards {
			fact, ok := matched[card.Key]
			if !ok {
				continue
			}
			clone := t.TempDir()
			if err := os.CopyFS(clone, os.DirFS(contentDir)); err != nil {
				t.Fatal(err)
			}
			copyHandler := http.NewServeMux()
			devreview.Register(copyHandler, clone)
			for _, step := range []struct{ action, status, verdict, note string }{
				{"approve", "reviewed", "ok", ""},
				{"flag", "draft", "flag", "Kiểm tra lại nguồn trích dẫn."},
			} {
				body, err := json.Marshal(map[string]string{"key": card.Key, "action": step.action, "note": step.note})
				if err != nil {
					t.Fatal(err)
				}
				reviewRequest(t, copyHandler, http.MethodPost, "decision", string(body))
				found := false
				for _, changed := range reviewCatalogue(t, copyHandler) {
					found = found || (changed.Key == card.Key && changed.Status == step.status &&
						changed.Verdict == step.verdict && changed.Note == step.note && changed.preserves(fact.Source))
				}
				if !found {
					t.Fatalf("%s did not persist %s with status %s in the review catalogue", step.action, card.Key, step.status)
				}
			}
			return
		}
		t.Fatal("no sourced history note can be submitted to the existing review endpoint")
	})
}
