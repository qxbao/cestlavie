// Package obs is the server's monitoring: structured request logs and a small Prometheus-text metrics set.
// It keeps no player data: only procedure names, status codes, durations and counts.
package obs

import (
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"sync"
)

// Counter is a monotonically increasing count per label values.
type Counter struct {
	name, help string
	names      []string
	mu         sync.Mutex
	vals       map[string]uint64 // label values joined by \x00
}

// NewCounter makes a counter with the given label names (none for a plain counter).
func NewCounter(name, help string, labelNames ...string) *Counter {
	return &Counter{name: name, help: help, names: labelNames, vals: map[string]uint64{}}
}

// Inc adds one for the label values (in the order of the label names).
func (c *Counter) Inc(values ...string) {
	c.mu.Lock()
	c.vals[strings.Join(values, "\x00")]++
	c.mu.Unlock()
}

func (c *Counter) write(w io.Writer) {
	fmt.Fprintf(w, "# HELP %s %s\n# TYPE %s counter\n", c.name, c.help, c.name)
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.vals) == 0 && len(c.names) == 0 {
		fmt.Fprintf(w, "%s 0\n", c.name)
	}
	keys := make([]string, 0, len(c.vals))
	for k := range c.vals {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(w, "%s%s %d\n", c.name, labelSet(c.names, strings.Split(k, "\x00"), ""), c.vals[k])
	}
}

var latencyBuckets = []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10} // seconds

type histSeries struct {
	counts []uint64
	sum    float64
	count  uint64
}

// Histogram is a latency histogram per value of one label.
type Histogram struct {
	name, help, label string
	mu                sync.Mutex
	series            map[string]*histSeries
}

// NewHistogram makes a latency histogram (seconds) with one label.
func NewHistogram(name, help, label string) *Histogram {
	return &Histogram{name: name, help: help, label: label, series: map[string]*histSeries{}}
}

// Observe records one duration in seconds.
func (h *Histogram) Observe(value string, seconds float64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	s := h.series[value]
	if s == nil {
		s = &histSeries{counts: make([]uint64, len(latencyBuckets))}
		h.series[value] = s
	}
	for i, b := range latencyBuckets {
		if seconds <= b {
			s.counts[i]++
		}
	}
	s.sum += seconds
	s.count++
}

func (h *Histogram) write(w io.Writer) {
	fmt.Fprintf(w, "# HELP %s %s\n# TYPE %s histogram\n", h.name, h.help, h.name)
	h.mu.Lock()
	defer h.mu.Unlock()
	keys := make([]string, 0, len(h.series))
	for k := range h.series {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	names, one := []string{h.label}, func(k string) []string { return []string{k} }
	for _, k := range keys {
		s := h.series[k]
		for i, b := range latencyBuckets {
			fmt.Fprintf(w, "%s_bucket%s %d\n", h.name, labelSet(names, one(k), fmt.Sprintf("%g", b)), s.counts[i])
		}
		fmt.Fprintf(w, "%s_bucket%s %d\n", h.name, labelSet(names, one(k), "+Inf"), s.count)
		fmt.Fprintf(w, "%s_sum%s %g\n", h.name, labelSet(names, one(k), ""), s.sum)
		fmt.Fprintf(w, "%s_count%s %d\n", h.name, labelSet(names, one(k), ""), s.count)
	}
}

type gaugeFunc struct {
	name, help string
	fn         func() float64
}

var (
	// Requests counts HTTP requests by route (an RPC procedure, or a fixed bucket for everything else) and status.
	Requests = NewCounter("cestlavie_http_requests_total", "HTTP requests by route and status code.", "route", "code")
	// Latency is the request duration by route.
	Latency = NewHistogram("cestlavie_http_request_duration_seconds", "HTTP request duration by route.", "route")
	// SoulsCreated counts Souls started (a Soul is one row: its Lives and Afterlives chain on it).
	SoulsCreated = NewCounter("cestlavie_souls_created_total", "Souls started.")
	// LivesFinished counts Souls closed into the Chronicle, by final status (dissolved, abided).
	LivesFinished = NewCounter("cestlavie_lives_finished_total", "Souls closed into the Chronicle, by final status.", "status")
	// SoulCache counts the requests that took their Soul from the cache (hit) or replayed it (miss), ADR 0025.
	SoulCache = NewCounter("cestlavie_soul_cache_total", "Requests whose Soul came from the cache or a replay.", "result")

	gmu    sync.Mutex
	gauges []gaugeFunc
)

// RegisterGauge adds a gauge read at scrape time.
func RegisterGauge(name, help string, fn func() float64) {
	gmu.Lock()
	gauges = append(gauges, gaugeFunc{name, help, fn})
	gmu.Unlock()
}

// Handler serves every metric in the Prometheus text format.
func Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		Requests.write(w)
		Latency.write(w)
		SoulsCreated.write(w)
		LivesFinished.write(w)
		gmu.Lock()
		defer gmu.Unlock()
		for _, g := range gauges {
			fmt.Fprintf(w, "# HELP %s %s\n# TYPE %s gauge\n%s %g\n", g.name, g.help, g.name, g.name, g.fn())
		}
	})
}

// labelSet formats {a="x",b="y"}; le, when set, is appended as the histogram bucket bound.
func labelSet(names, values []string, le string) string {
	var parts []string
	for i, n := range names {
		if i < len(values) {
			parts = append(parts, fmt.Sprintf("%s=%q", n, values[i]))
		}
	}
	if le != "" {
		parts = append(parts, fmt.Sprintf("le=%q", le))
	}
	if len(parts) == 0 {
		return ""
	}
	return "{" + strings.Join(parts, ",") + "}"
}

// routeOf buckets a request path so the label set stays small and never holds ids or tokens.
func routeOf(path string) string {
	switch {
	case strings.HasPrefix(path, "/cestlavie."): // ConnectRPC: /<package>.<Service>/<Method>
		return path
	case strings.HasPrefix(path, "/auth/"):
		return "/auth"
	case strings.HasPrefix(path, "/dev/"):
		return "/dev"
	case path == "/healthz":
		return path
	default:
		return "static"
	}
}
