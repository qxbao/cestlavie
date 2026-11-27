//go:build !dev

package rpc

import "net/http"

func addFakeProvider(map[string]oauthProvider) {}
func registerFakePage(*http.ServeMux)          {}
