//go:build dev && slow

package rpc_test

import (
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"cestlavie/server/content"
	pb "cestlavie/server/gen/cestlavie/v1"
	"cestlavie/server/gen/cestlavie/v1/cestlaviev1connect"
	"cestlavie/server/internal/rpc"
	"cestlavie/server/internal/store"
)

func TestOAuthUpgradeAndSync(t *testing.T) {
	srv := accountServer(t)
	first := newAccountDevice(t, srv)
	years := []int32{1900, 1910}
	want := []string{first.startLife(t, years[0]), first.startLife(t, years[1])}
	subject := uuid.NewString()
	first.signIn(t, subject)
	second := newAccountDevice(t, srv)
	second.signIn(t, subject)
	for _, device := range []accountDevice{first, second} {
		got, err := device.client.ListSouls(t.Context(), connect.NewRequest(&pb.ListSoulsRequest{}))
		if err != nil || len(got.Msg.Souls) != len(want) {
			t.Fatalf("account did not retain its Souls: %v, %v", got, err)
		}
		for i, id := range want {
			if got.Msg.Souls[i].LifeId != id {
				t.Fatalf("Soul %q is missing from the account: %v", id, got)
			}
			life, err := device.client.GetLife(t.Context(), connect.NewRequest(&pb.GetLifeRequest{LifeId: id}))
			if err != nil || life.Msg.Life.BirthYear != years[i] {
				t.Fatalf("account did not retain its Life: %v, %v", life, err)
			}
		}
	}
}

func TestOAuthMerge(t *testing.T) {
	srv := accountServer(t)
	first, second := newAccountDevice(t, srv), newAccountDevice(t, srv)
	a, b := first.startLife(t, 1900), second.startLife(t, 1950)
	subject := uuid.NewString()
	first.signIn(t, subject)
	second.signIn(t, subject)
	for _, device := range []accountDevice{first, second} {
		list, err := device.client.ListSouls(t.Context(), connect.NewRequest(&pb.ListSoulsRequest{}))
		if err != nil || len(list.Msg.Souls) != 2 || list.Msg.Souls[0].LifeId != a || list.Msg.Souls[1].LifeId != b {
			t.Fatalf("merge did not preserve the two Souls: %v, %v", list, err)
		}
		for _, id := range []string{a, b} {
			if _, err := device.client.GetLife(t.Context(), connect.NewRequest(&pb.GetLifeRequest{LifeId: id})); err != nil {
				t.Fatal(err)
			}
		}
	}
	bearerOnly := cestlaviev1connect.NewLifeServiceClient(srv.Client(), srv.URL)
	req := connect.NewRequest(&pb.ListSoulsRequest{})
	req.Header().Set("Authorization", "Bearer "+second.token)
	if _, err := bearerOnly.ListSouls(t.Context(), req); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("retired bearer token was accepted: %v", err)
	}
	if _, err := bearerOnly.CreateGuestSoul(t.Context(), connect.NewRequest(&pb.CreateGuestSoulRequest{DeviceToken: second.token})); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("retired token recreated a guest: %v", err)
	}
}

func TestOAuthSession(t *testing.T) {
	srv := accountServer(t)
	device := newAccountDevice(t, srv)
	cookie := device.signIn(t, uuid.NewString())
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode {
		t.Fatalf("unexpected OAuth session cookie flags: %+v", cookie)
	}
	res, err := device.http.Get(srv.URL + "/auth/session")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var session struct{ CSRF string }
	if err := json.NewDecoder(res.Body).Decode(&session); err != nil || session.CSRF == "" {
		t.Fatalf("no session proof: %v", err)
	}
	for _, origin := range []string{"https://other.example", srv.URL} {
		mutation := connect.NewRequest(&pb.StartLifeRequest{BirthYear: 1900})
		mutation.Header().Set("Origin", origin)
		if _, err := device.client.StartLife(t.Context(), mutation); connect.CodeOf(err) != connect.CodePermissionDenied {
			t.Fatalf("mutation without a CSRF proof was accepted: %v", err)
		}
	}
	mutation := connect.NewRequest(&pb.StartLifeRequest{BirthYear: 1900})
	mutation.Header().Set("X-CSRF-Token", session.CSRF)
	if _, err := device.client.StartLife(t.Context(), mutation); err != nil {
		t.Fatalf("same-session mutation was denied: %v", err)
	}
	signOut, err := http.NewRequestWithContext(t.Context(), http.MethodPost, srv.URL+"/auth/sign-out", nil)
	if err != nil {
		t.Fatal(err)
	}
	signOut.Header.Set("X-CSRF-Token", session.CSRF)
	result, err := device.http.Do(signOut)
	if err != nil {
		t.Fatal(err)
	}
	defer result.Body.Close()
	if result.StatusCode != http.StatusNoContent {
		t.Fatalf("sign-out failed: %s", result.Status)
	}
	list := connect.NewRequest(&pb.ListSoulsRequest{})
	list.Header().Set("Cookie", cookie.Name+"="+cookie.Value)
	if _, err := cestlaviev1connect.NewLifeServiceClient(srv.Client(), srv.URL).ListSouls(t.Context(), list); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("session still works after sign-out: %v", err)
	}
}

type accountDevice struct {
	http   *http.Client
	client cestlaviev1connect.LifeServiceClient
	base   string
	token  string
}

func accountServer(t *testing.T) *httptest.Server {
	t.Helper()
	bundle, err := content.Load(os.DirFS("../../../content"))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Migrate(t.Context(), dsn); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	mux := http.NewServeMux()
	srv := httptest.NewTLSServer(mux)
	t.Cleanup(srv.Close)
	accounts, err := rpc.NewAccounts(pool, srv.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	accounts.Register(mux)
	mux.Handle(rpc.NewHandler(store.New(pool), bundle, accounts))
	return srv
}

func newAccountDevice(t *testing.T, srv *httptest.Server) accountDevice {
	t.Helper()
	browser := *srv.Client()
	browser.Jar, _ = cookiejar.New(nil)
	client := cestlaviev1connect.NewLifeServiceClient(&browser, srv.URL)
	guest, err := client.CreateGuestSoul(t.Context(), connect.NewRequest(&pb.CreateGuestSoulRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	return accountDevice{http: &browser, client: client, base: srv.URL, token: guest.Msg.Token}
}

func (d accountDevice) startLife(t *testing.T, year int32) string {
	t.Helper()
	req := connect.NewRequest(&pb.StartLifeRequest{BirthYear: year, Territory: "uk"})
	req.Header().Set("Authorization", "Bearer "+d.token)
	life, err := d.client.StartLife(t.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	return life.Msg.Life.LifeId
}

func (d accountDevice) signIn(t *testing.T, subject string) *http.Cookie {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, d.base+"/auth/fake/start", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+d.token)
	res, err := d.http.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var start struct{ URL string }
	if res.StatusCode != http.StatusOK || json.NewDecoder(res.Body).Decode(&start) != nil {
		t.Fatalf("sign-in start failed: %s", res.Status)
	}
	authorize, err := url.Parse(start.URL)
	if err != nil {
		t.Fatal(err)
	}
	callback := d.base + "/auth/fake/callback?" + url.Values{
		"state": {authorize.Query().Get("state")}, "code": {subject},
	}.Encode()
	noRedirect := *d.http
	noRedirect.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	res, err = noRedirect.Get(callback)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusSeeOther || res.Header.Get("Location") != "/" {
		t.Fatalf("sign-in callback failed: %s %s", res.Status, res.Header.Get("Location"))
	}
	for _, cookie := range res.Cookies() {
		if cookie.MaxAge > 0 {
			return cookie
		}
	}
	t.Fatal("callback did not issue a session cookie")
	return nil
}
