package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"cestlavie/server/internal/rpc"
)

func TestOAuthProviders(t *testing.T) {
	for _, config := range []struct {
		name        string
		credentials map[string]rpc.OAuthCredentials
		want        []string
	}{
		{name: "missing"},
		{name: "only Discord complete", credentials: map[string]rpc.OAuthCredentials{
			"google":  {ClientID: "google-id"},
			"discord": {ClientID: "discord-id", ClientSecret: "discord-secret"},
		}, want: []string{"discord"}},
	} {
		t.Run(config.name, func(t *testing.T) {
			accounts, err := rpc.NewAccounts(nil, "https://game.example", config.credentials)
			if err != nil {
				t.Fatal(err)
			}
			mux := http.NewServeMux()
			accounts.Register(mux)
			res := httptest.NewRecorder()
			mux.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/auth/session", nil))
			var session struct{ Providers []string }
			if err := json.Unmarshal(res.Body.Bytes(), &session); err != nil {
				t.Fatal(err)
			}
			want := config.want
			if hasFakeOAuth {
				want = append(want, "fake")
			}
			if !slices.Equal(session.Providers, want) {
				t.Fatalf("providers = %v, want %v", session.Providers, want)
			}
			res = httptest.NewRecorder()
			mux.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/auth/fake/authorize", nil))
			if (res.Code == http.StatusOK) != hasFakeOAuth {
				t.Fatalf("fake consent page returned %d", res.Code)
			}
		})
	}
}
