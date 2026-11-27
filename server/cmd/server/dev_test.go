//go:build dev

package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

const hasFakeOAuth = true

// The dev build mounts the review API (the production counterpart is nodev_test.go).
func TestDevAPIPresentInDevBuild(t *testing.T) {
	mux := http.NewServeMux()
	registerDev(mux, "../../../content")
	req := httptest.NewRequest("GET", "/dev/review/cards", nil)
	req.RemoteAddr = "127.0.0.1:5000"
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("dev build does not serve the dev API: %d", rec.Code)
	}
}
