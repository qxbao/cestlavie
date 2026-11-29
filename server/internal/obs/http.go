package obs

import (
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(b)
}

// Flush keeps streaming responses working through the wrapper.
func (w *statusWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Unwrap lets http.ResponseController reach the real writer.
func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// Middleware logs one structured line per request and feeds the request metrics. It records only the method, the
// route (an RPC procedure or a fixed bucket), the status and the duration: never the query string, headers,
// cookies, tokens, bodies or the raw path of a page (a shared-Life link carries a token).
func Middleware(log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w}
		next.ServeHTTP(sw, r)
		if sw.status == 0 {
			sw.status = http.StatusOK
		}
		route, dur := routeOf(r.URL.Path), time.Since(start)
		Requests.Inc(route, strconv.Itoa(sw.status))
		Latency.Observe(route, dur.Seconds())
		if route == "/healthz" && sw.status < 400 {
			return // an uptime check every minute would drown the log
		}
		log.Info("request", "method", r.Method, "route", route, "status", sw.status, "duration_ms", dur.Milliseconds())
	})
}
