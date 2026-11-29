package rpc

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"cestlavie/server/internal/store"
	"cestlavie/server/internal/store/sqlcgen"
)

const (
	sessionCookie = "__Host-cestlavie-session"
	browserCookie = "__Host-cestlavie-oauth"
	csrfHeader    = "X-CSRF-Token"
	sessionAge    = 30 * 24 * time.Hour
)

// Accounts serves the OAuth browser flow and authenticates cookie sessions on gameplay RPCs.
type Accounts struct {
	pool      *pgxpool.Pool
	q         *store.Queries
	origin    string
	providers map[string]oauthProvider
	client    *http.Client
}

// NewAccounts prepares the providers that have credentials for this deployment.
func NewAccounts(pool *pgxpool.Pool, origin string, credentials map[string]OAuthCredentials) (*Accounts, error) {
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" ||
		(u.Path != "" && u.Path != "/") || (u.Scheme != "https" && !(u.Scheme == "http" && u.Hostname() == "localhost")) {
		return nil, errors.New("PUBLIC_ORIGIN must be an HTTPS origin or http://localhost")
	}
	a := &Accounts{
		pool: pool, q: store.New(pool), origin: u.Scheme + "://" + u.Host,
		providers: configuredProviders(credentials), client: &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}},
	}
	addFakeProvider(a.providers)
	return a, nil
}

func (a *Accounts) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /auth/session", a.session)
	mux.HandleFunc("POST /auth/sign-out", a.signOut)
	mux.HandleFunc("POST /auth/{provider}/start", a.start)
	mux.HandleFunc("GET /auth/{provider}/callback", a.callback)
	registerFakePage(mux)
}

func (a *Accounts) sameOrigin(header http.Header) bool {
	origin := header.Get("Origin")
	return origin == "" || origin == a.origin
}

func (a *Accounts) validCSRF(header http.Header, proof string) bool {
	return a.sameOrigin(header) && subtle.ConstantTimeCompare([]byte(header.Get(csrfHeader)), []byte(proof)) == 1
}

func authCookie(name, value string, age time.Duration) *http.Cookie {
	return &http.Cookie{Name: name, Value: value, Path: "/", MaxAge: int(age.Seconds()),
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode}
}

func (a *Accounts) readSession(ctx context.Context, cookie *http.Cookie) (sqlcgen.GetAccountSessionRow, error) {
	if cookie == nil || cookie.Value == "" {
		return sqlcgen.GetAccountSessionRow{}, pgx.ErrNoRows
	}
	return a.q.GetAccountSession(ctx, hashToken(cookie.Value))
}

func authJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}

func (a *Accounts) session(w http.ResponseWriter, r *http.Request) {
	cookie, _ := r.Cookie(sessionCookie)
	session, err := a.readSession(r.Context(), cookie)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "session unavailable", http.StatusInternalServerError)
		return
	}
	providers := make([]string, 0, len(a.providers))
	for id := range a.providers {
		providers = append(providers, id)
	}
	slices.Sort(providers)
	authJSON(w, struct {
		Providers []string `json:"providers"`
		SignedIn  bool     `json:"signedIn"`
		CSRF      string   `json:"csrf,omitempty"`
		Email     string   `json:"email,omitempty"`
	}{providers, err == nil, session.Csrf, session.Email})
}

func (a *Accounts) signOut(w http.ResponseWriter, r *http.Request) {
	cookie, _ := r.Cookie(sessionCookie)
	session, err := a.readSession(r.Context(), cookie)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "session required", http.StatusUnauthorized)
		return
	}
	if err != nil {
		http.Error(w, "session unavailable", http.StatusInternalServerError)
		return
	}
	if !a.validCSRF(r.Header, session.Csrf) {
		http.Error(w, "invalid CSRF proof", http.StatusForbidden)
		return
	}
	if err := a.q.DeleteAccountSession(r.Context(), hashToken(cookie.Value)); err != nil {
		http.Error(w, "sign-out failed", http.StatusInternalServerError)
		return
	}
	http.SetCookie(w, authCookie(sessionCookie, "", -time.Second))
	w.WriteHeader(http.StatusNoContent)
}

func (a *Accounts) start(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("provider")
	provider, ok := a.providers[id]
	if !ok {
		http.NotFound(w, r)
		return
	}
	if !a.sameOrigin(r.Header) {
		http.Error(w, "invalid origin", http.StatusForbidden)
		return
	}
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	guest, err := a.q.GetSoulByTokenHash(r.Context(), hashToken(token))
	if token == "" || errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "guest required", http.StatusUnauthorized)
		return
	}
	if err != nil {
		http.Error(w, "sign-in unavailable", http.StatusInternalServerError)
		return
	}
	state, browser, verifier := rand.Text(), rand.Text(), rand.Text()+rand.Text()
	ctx := r.Context()
	if err := a.q.DeleteExpiredOAuthAttempts(ctx); err != nil {
		http.Error(w, "sign-in unavailable", http.StatusInternalServerError)
		return
	}
	if err := a.q.CreateOAuthAttempt(ctx, sqlcgen.CreateOAuthAttemptParams{
		StateHash: hashToken(state), BrowserHash: hashToken(browser), Provider: id, GuestID: guest.ID, Verifier: verifier,
	}); err != nil {
		http.Error(w, "sign-in unavailable", http.StatusInternalServerError)
		return
	}
	http.SetCookie(w, authCookie(browserCookie, browser, 10*time.Minute))
	authJSON(w, struct {
		URL string `json:"url"`
	}{provider.authorize(a.origin, id, state, verifier)})
}

func (a *Accounts) callback(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("provider")
	provider, ok := a.providers[id]
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if err := a.completeSignIn(w, r, id, provider); err != nil {
		http.Redirect(w, r, "/#sign-in-failed", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *Accounts) completeSignIn(w http.ResponseWriter, r *http.Request, id string, provider oauthProvider) error {
	browser, err := r.Cookie(browserCookie)
	if err != nil {
		return err
	}
	query := r.URL.Query()
	state, code := query.Get("state"), query.Get("code")
	if state == "" || code == "" {
		return errors.New("missing OAuth state or code")
	}
	ctx := r.Context()
	attempt, err := a.q.ConsumeOAuthAttempt(ctx, sqlcgen.ConsumeOAuthAttemptParams{
		StateHash: hashToken(state), BrowserHash: hashToken(browser.Value), Provider: id,
	})
	if err != nil {
		return err
	}
	http.SetCookie(w, authCookie(browserCookie, "", -time.Second))
	identity, err := provider.identity(ctx, a.client, a.origin, id, code, attempt.Verifier)
	if err != nil {
		return err
	}
	token := rand.Text()
	if err := a.upgrade(ctx, attempt.GuestID, id, identity, token); err != nil {
		return err
	}
	http.SetCookie(w, authCookie(sessionCookie, token, sessionAge))
	return nil
}

func (a *Accounts) upgrade(ctx context.Context, guest uuid.UUID, provider string, identity oauthIdentity, token string) error {
	subject := identity.subject
	return pgx.BeginFunc(ctx, a.pool, func(tx pgx.Tx) error {
		q := a.q.WithTx(tx)
		if err := q.LockOAuthIdentity(ctx, provider+":"+subject); err != nil {
			return err
		}
		if _, err := q.LockGuest(ctx, guest); err != nil {
			return err
		}
		account, err := q.GetOAuthAccount(ctx, sqlcgen.GetOAuthAccountParams{Provider: provider, Subject: subject})
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			account = guest
			if err := q.CreateOAuthIdentity(ctx, sqlcgen.CreateOAuthIdentityParams{Provider: provider, Subject: subject, AccountID: account}); err != nil {
				return err
			}
		case err != nil:
			return err
		default:
			if err := q.TransferSouls(ctx, sqlcgen.TransferSoulsParams{OwnerID: account, GuestID: guest}); err != nil {
				return err
			}
			if err := q.TransferImprints(ctx, sqlcgen.TransferImprintsParams{OwnerID: account, GuestID: guest}); err != nil {
				return err
			}
		}
		if err := q.RetireGuest(ctx, sqlcgen.RetireGuestParams{OwnerID: account, GuestID: guest}); err != nil {
			return err
		}
		if err := q.DeleteExpiredAccountSessions(ctx); err != nil {
			return err
		}
		return q.CreateAccountSession(ctx, sqlcgen.CreateAccountSessionParams{
			TokenHash: hashToken(token), AccountID: account, Csrf: rand.Text(), Email: identity.email,
		})
	})
}
