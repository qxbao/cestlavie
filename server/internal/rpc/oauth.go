package rpc

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
)

type OAuthCredentials struct {
	ClientID, ClientSecret string
}

// oauthIdentity is who the provider says signed in: a stable subject, and the email shown in the account menu
// (empty when the provider gave none).
type oauthIdentity struct {
	subject, email string
}

type oauthProvider struct {
	authorize func(origin, id, state, verifier string) string
	identity  func(ctx context.Context, client *http.Client, origin, id, code, verifier string) (oauthIdentity, error)
}

type remoteOAuth struct {
	consent, token, userInfo, scope string
	pkce                            bool
}

func configuredProviders(credentials map[string]OAuthCredentials) map[string]oauthProvider {
	endpoints := map[string]remoteOAuth{
		"google": {"https://accounts.google.com/o/oauth2/v2/auth", "https://oauth2.googleapis.com/token",
			"https://openidconnect.googleapis.com/v1/userinfo", "openid email", true},
		"discord": {"https://discord.com/oauth2/authorize", "https://discord.com/api/oauth2/token",
			"https://discord.com/api/users/@me", "identify email", false},
	}
	providers := make(map[string]oauthProvider, len(endpoints))
	for id, endpoints := range endpoints {
		creds := credentials[id]
		if creds.ClientID != "" && creds.ClientSecret != "" {
			providers[id] = endpoints.provider(creds)
		}
	}
	return providers
}

func (p remoteOAuth) provider(creds OAuthCredentials) oauthProvider {
	return oauthProvider{
		authorize: func(origin, id, state, verifier string) string {
			query := url.Values{
				"client_id": {creds.ClientID}, "response_type": {"code"}, "scope": {p.scope},
				"redirect_uri": {origin + "/auth/" + id + "/callback"}, "state": {state},
			}
			if p.pkce {
				digest := sha256.Sum256([]byte(verifier))
				query.Set("code_challenge", base64.RawURLEncoding.EncodeToString(digest[:]))
				query.Set("code_challenge_method", "S256")
			}
			return p.consent + "?" + query.Encode()
		},
		identity: func(ctx context.Context, client *http.Client, origin, id, code, verifier string) (oauthIdentity, error) {
			form := url.Values{
				"client_id": {creds.ClientID}, "client_secret": {creds.ClientSecret},
				"grant_type": {"authorization_code"}, "code": {code},
				"redirect_uri": {origin + "/auth/" + id + "/callback"},
			}
			if p.pkce {
				form.Set("code_verifier", verifier)
			}
			req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.token, strings.NewReader(form.Encode()))
			if err != nil {
				return oauthIdentity{}, err
			}
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			var token struct {
				AccessToken string `json:"access_token"`
			}
			if err := fetchOAuthJSON(client, req, &token); err != nil {
				return oauthIdentity{}, err
			}
			if token.AccessToken == "" {
				return oauthIdentity{}, errors.New("OAuth provider returned no access token")
			}
			req, err = http.NewRequestWithContext(ctx, http.MethodGet, p.userInfo, nil)
			if err != nil {
				return oauthIdentity{}, err
			}
			req.Header.Set("Authorization", "Bearer "+token.AccessToken)
			var user struct {
				Sub   string `json:"sub"`
				ID    string `json:"id"`
				Email string `json:"email"`
			}
			if err := fetchOAuthJSON(client, req, &user); err != nil {
				return oauthIdentity{}, err
			}
			subject := user.Sub
			if id == "discord" {
				subject = user.ID
			}
			if subject == "" {
				return oauthIdentity{}, errors.New("OAuth provider returned no subject")
			}
			return oauthIdentity{subject: subject, email: user.Email}, nil
		},
	}
}

func fetchOAuthJSON(client *http.Client, req *http.Request, out any) error {
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return errors.New("OAuth provider rejected the request")
	}
	return json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(out)
}
