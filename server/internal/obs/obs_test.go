package obs_test

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cestlavie/server/internal/obs"
)

// The middleware counts requests by procedure and code, the metrics endpoint serves them, and the log line never
// carries the query, cookies or the raw path of a page.
func TestRequestMetricsAndLog(t *testing.T) {
	var logs bytes.Buffer
	mux := http.NewServeMux()
	mux.HandleFunc("POST /cestlavie.v1.LifeService/Choose", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusUnauthorized) })
	mux.HandleFunc("/", func(http.ResponseWriter, *http.Request) {})
	h := obs.Middleware(slog.New(slog.NewJSONHandler(&logs, nil)), mux)

	rpc := httptest.NewRequest("POST", "/cestlavie.v1.LifeService/Choose?secret=q", strings.NewReader(`{"token":"body-secret"}`))
	rpc.Header.Set("Cookie", "session=cookie-secret")
	h.ServeHTTP(httptest.NewRecorder(), rpc)
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/s/share-token-123", nil))
	obs.SoulsCreated.Inc()

	rec := httptest.NewRecorder()
	obs.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/metrics", nil))
	out := rec.Body.String()
	for _, want := range []string{
		`cestlavie_http_requests_total{route="/cestlavie.v1.LifeService/Choose",code="401"} 1`,
		`cestlavie_http_requests_total{route="static",code="200"} 1`,
		`cestlavie_http_request_duration_seconds_count{route="static"} 1`,
		`cestlavie_souls_created_total 1`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("metrics lack %q:\n%s", want, out)
		}
	}
	for _, leak := range []string{"secret", "share-token", "session"} {
		if strings.Contains(logs.String(), leak) {
			t.Errorf("log leaks %q: %s", leak, logs.String())
		}
	}
	if !strings.Contains(logs.String(), `"route":"/cestlavie.v1.LifeService/Choose"`) || !strings.Contains(logs.String(), `"status":401`) {
		t.Errorf("log line incomplete: %s", logs.String())
	}
}
