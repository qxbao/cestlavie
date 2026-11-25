package devreview

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const card = "# keep this comment\n- id: first\n  status: draft\n  title: Thẻ một\n  text: Nội dung.\n  weight: 1\n  outcomes:\n    - { weight: 1, text: Xong. }\n"

func serve(t *testing.T, dir, method, url, body, remote string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	Register(mux, dir)
	req := httptest.NewRequest(method, url, strings.NewReader(body))
	req.RemoteAddr = remote
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestApproveAndFlag(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "events"), 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "events", "a.yml")
	if err := os.WriteFile(file, []byte(card), 0o644); err != nil {
		t.Fatal(err)
	}
	local := "127.0.0.1:5000"

	if rec := serve(t, dir, "GET", Prefix+"cards", "", local); rec.Code != 200 || !strings.Contains(rec.Body.String(), "Thẻ một") {
		t.Fatalf("list: %d %s", rec.Code, rec.Body)
	}
	// A cross-site simple POST (text/plain, foreign Origin) must not reach the content.
	forged := httptest.NewRequest("POST", Prefix+"decision", strings.NewReader(`{"key":"first","action":"approve"}`))
	forged.RemoteAddr, forged.Header["Origin"] = local, []string{"https://evil.example"}
	forged.Header.Set("Content-Type", "text/plain")
	mux := http.NewServeMux()
	Register(mux, dir)
	if rec := httptest.NewRecorder(); func() int { mux.ServeHTTP(rec, forged); return rec.Code }() == 200 {
		t.Fatal("a cross-site text/plain POST must be rejected")
	}
	if rec := serve(t, dir, "POST", Prefix+"decision", `{"key":"first","action":"approve"}`, local); rec.Code != 200 {
		t.Fatalf("approve: %d %s", rec.Code, rec.Body)
	}
	raw, _ := os.ReadFile(file)
	if want := strings.Replace(card, "status: draft", "status: reviewed", 1); string(raw) != want {
		t.Fatalf("approve must change only the status line:\n%s", raw)
	}
	if rec := serve(t, dir, "POST", Prefix+"decision", `{"key":"first","action":"flag"}`, local); rec.Code != 400 {
		t.Fatalf("a flag without a note must be refused, got %d", rec.Code)
	}
	if rec := serve(t, dir, "POST", Prefix+"decision", `{"key":"first","action":"flag","note":"Sai năm"}`, local); rec.Code != 200 {
		t.Fatalf("flag: %d %s", rec.Code, rec.Body)
	}
	rec := serve(t, dir, "GET", Prefix+"cards", "", local)
	if !strings.Contains(rec.Body.String(), `"status":"draft"`) || !strings.Contains(rec.Body.String(), "Sai năm") {
		t.Fatalf("a flagged card goes back to draft with its note: %s", rec.Body)
	}
	if rec := serve(t, dir, "GET", Prefix+"cards", "", "203.0.113.9:80"); rec.Code != http.StatusForbidden {
		t.Fatalf("a non-local request must be refused, got %d", rec.Code)
	}
}
