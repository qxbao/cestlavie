//go:build !dev

package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

const hasFakeOAuth = false

// The dev review API must not exist in a production build.
func TestDevAPIAbsentInProduction(t *testing.T) {
	mux := http.NewServeMux()
	registerDev(mux, "../../../content")
	req := httptest.NewRequest("GET", "/dev/review/cards", nil)
	req.RemoteAddr = "127.0.0.1:5000"
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("production build serves the dev API: %d", rec.Code)
	}
}
