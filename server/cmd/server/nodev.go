//go:build !dev

package main

import "net/http"

// registerDev is a no-op in production builds: the dev review API is not even compiled in.
func registerDev(*http.ServeMux, string) {}
