//go:build dev

package rpc

import (
	"context"
	"errors"
	"html/template"
	"net/http"
	"net/url"
	"strings"
)

func addFakeProvider(providers map[string]oauthProvider) {
	providers["fake"] = oauthProvider{
		authorize: func(origin, _, state, _ string) string {
			return origin + "/auth/fake/authorize?state=" + url.QueryEscape(state)
		},
		identity: func(_ context.Context, _ *http.Client, _, _, code, _ string) (oauthIdentity, error) {
			name := strings.TrimSpace(code)
			if name == "" || len(name) > 100 {
				return oauthIdentity{}, errors.New("invalid test identity")
			}
			return oauthIdentity{subject: name, email: name + "@test.local"}, nil
		},
	}
}

var fakeSignIn = template.Must(template.New("fake").Parse(`<!doctype html>
<html lang="vi">
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Đăng nhập thử</title>
<h1>Đăng nhập thử</h1>
<form action="/auth/fake/callback" method="get">
  <input type="hidden" name="state" value="{{.}}">
  <label>Tên tài khoản thử <input name="code" value="nguoi-choi" required maxlength="100"></label>
  <button>Đăng nhập</button>
</form>`))

func registerFakePage(mux *http.ServeMux) {
	mux.HandleFunc("GET /auth/fake/authorize", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		_ = fakeSignIn.Execute(w, r.URL.Query().Get("state"))
	})
}
