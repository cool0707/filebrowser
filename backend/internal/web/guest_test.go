package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gtsteffaniak/filebrowser/backend/internal/database/users"
	"github.com/gtsteffaniak/filebrowser/backend/internal/state"
	"github.com/gtsteffaniak/filebrowser/backend/pkg/settings"
)

func setupGuestMode(t *testing.T) {
	t.Helper()
	setupTestEnv(t)
	origAuth := settings.Config.Auth
	origBase := settings.Config.Http.BaseURL
	settings.Config.Auth.Key = "guest-test-signing-key"
	settings.Config.Auth.TokenExpirationHours = 2
	settings.Config.Auth.Methods.GuestAuth = settings.GuestAuthConfig{Enabled: true}
	settings.Config.Http.BaseURL = "/"
	guestToken = ""
	t.Cleanup(func() {
		settings.Config.Auth = origAuth
		settings.Config.Http.BaseURL = origBase
		guestToken = ""
	})
}

func guestRequest(t *testing.T, handler http.HandlerFunc, method, target, body, token string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if token != "" {
		req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	}
	handler(rec, req)
	return rec
}

func guestLogin(t *testing.T) string {
	t.Helper()
	rec := guestRequest(t, wrapHandler(guestLoginHandler), http.MethodPost, "/auth/guest", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("guest login: status %d body %s", rec.Code, rec.Body.String())
	}
	return rec.Body.String()
}

func TestGuestLoginDisabled(t *testing.T) {
	setupGuestMode(t)
	token := guestLogin(t)
	settings.Config.Auth.Methods.GuestAuth.Enabled = false
	if rec := guestRequest(t, wrapHandler(guestLoginHandler), http.MethodPost, "/auth/guest", "", ""); rec.Code != http.StatusForbidden {
		t.Errorf("login: got %d, want 403", rec.Code)
	}
	if rec := cookieRequest(t, withUser(mockHandler), token); rec.Code != http.StatusUnauthorized {
		t.Errorf("session from before: got %d, want 401", rec.Code)
	}
}

func TestGuestUserIsReadOnly(t *testing.T) {
	setupGuestMode(t)
	defaults := state.EffectiveUserDefaults()
	defaults.Account.Permissions.Admin = true
	defaults.Account.Permissions.Api = true
	defaults.Account.Permissions.Share = true
	state.SetEffectiveUserDefaultsForTest(t, defaults)
	guestLogin(t)
	guest, err := state.GetUserByUsername("guest")
	if err != nil {
		t.Fatal(err)
	}
	if !guest.IsGuest() {
		t.Errorf("login method: got %q", guest.LoginMethod)
	}
	if p := guest.Permissions; p.Admin || p.Api || p.Share || p.Realtime {
		t.Errorf("guest got account permissions from the defaults: %+v", p)
	}
	for _, scope := range guest.BackendScopes {
		if p := scope.Permissions; p.Modify || p.Create || p.Delete {
			t.Errorf("guest can write to %s: %+v", scope.Path, p)
		}
	}
}

func TestGuestDoesNotTakeOverAccount(t *testing.T) {
	setupGuestMode(t)
	account := &users.User{FrontendUser: users.FrontendUser{Username: "guest", LoginMethod: users.LoginMethodPassword}}
	if err := state.CreateUser(account, "password"); err != nil {
		t.Fatal(err)
	}
	if rec := guestRequest(t, wrapHandler(guestLoginHandler), http.MethodPost, "/auth/guest", "", ""); rec.Code != http.StatusInternalServerError {
		t.Errorf("got %d, want 500", rec.Code)
	}
	settings.Config.Auth.Methods.GuestAuth.Username = "visitor"
	guestLogin(t)
}

func TestGuestSessionIsSharedAndSurvivesLogout(t *testing.T) {
	setupGuestMode(t)
	token := guestLogin(t)
	if again := guestLogin(t); again != token {
		t.Error("a second visitor got another token")
	}
	if rec := guestRequest(t, withUser(renewHandler), http.MethodPost, "/auth/renew", "", token); rec.Code != http.StatusOK || rec.Body.String() != token {
		t.Errorf("renew: status %d", rec.Code)
	}
	rec := guestRequest(t, withOrWithoutUser(logoutHandler), http.MethodPost, "/auth/logout", "", token)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"logoutUrl":"/"`) {
		t.Errorf("logout: status %d body %s", rec.Code, rec.Body.String())
	}
	if rec := cookieRequest(t, withUser(mockHandler), token); rec.Code != http.StatusOK {
		t.Errorf("logout of one guest ended the session of the others: %d", rec.Code)
	}
}

func TestGuestCannotChangeAccount(t *testing.T) {
	setupGuestMode(t)
	token := guestLogin(t)
	router, api, publicRoutes, publicAPI := http.NewServeMux(), http.NewServeMux(), http.NewServeMux(), http.NewServeMux()
	configureHTTPRouter(router, api, publicRoutes, publicAPI)
	for _, route := range []struct{ method, path, body string }{
		{http.MethodPatch, "/api/users?username=guest", `{"which":["locale"],"data":{"locale":"ja"}}`},
		{http.MethodPatch, "/api/users/pinned-items", `{"source":"srv","path":"/","name":"a"}`},
		{http.MethodPost, "/api/auth/token?name=x", ""},
		{http.MethodPost, "/api/auth/webauthn/begin-register", ""},
		{http.MethodGet, "/api/tools/activity", ""},
	} {
		if rec := guestRequest(t, router.ServeHTTP, route.method, route.path, route.body, token); rec.Code != http.StatusForbidden {
			t.Errorf("%s %s: got %d, want 403", route.method, route.path, rec.Code)
		}
	}
	if rec := guestRequest(t, router.ServeHTTP, http.MethodGet, "/api/users?username=self", "", token); rec.Code != http.StatusOK {
		t.Errorf("self: got %d, want 200", rec.Code)
	}
	if rec := guestRequest(t, router.ServeHTTP, http.MethodGet, "/public/api/users?username=self", "", token); rec.Code != http.StatusUnauthorized {
		t.Errorf("self on a share: got %d, want 401", rec.Code)
	}
}

func TestGuestNeverActsAsAdmin(t *testing.T) {
	setupGuestMode(t)
	token := guestLogin(t)
	guest, err := state.GetUserByUsername("guest")
	if err != nil {
		t.Fatal(err)
	}
	guest.Permissions.Admin = true
	if err := state.UpdateUser(&guest, "", "permissions"); err != nil {
		t.Fatal(err)
	}
	if rec := cookieRequest(t, withAdmin(mockHandler), token); rec.Code != http.StatusForbidden {
		t.Errorf("got %d, want 403", rec.Code)
	}
}

func TestGuestIsAnonymousOnShares(t *testing.T) {
	setupGuestMode(t)
	token := guestLogin(t)
	var got string
	handler := withOrWithoutUser(func(_ http.ResponseWriter, _ *http.Request, d *requestContext) (int, error) {
		got = d.User.Username
		return http.StatusOK, nil
	})
	guestRequest(t, handler, http.MethodGet, "/share/info?hash=abc", "", token)
	if got != users.AnonymousUserName {
		t.Errorf("on a share: got user %q", got)
	}
	guestRequest(t, handler, http.MethodPost, "/resources/view-token", "", token)
	if got != "guest" {
		t.Errorf("outside of shares: got user %q", got)
	}
}

func TestCheckGuestPatch(t *testing.T) {
	setupGuestMode(t)
	patch := func(guest map[string]any) map[string]any {
		return map[string]any{"auth": map[string]any{"methods": map[string]any{"guest": guest}}}
	}
	enable := patch(map[string]any{"enabled": true})
	if err := checkGuestPatch(enable); err != nil {
		t.Errorf("free name: %v", err)
	}
	account := &users.User{FrontendUser: users.FrontendUser{Username: "guest", LoginMethod: users.LoginMethodPassword}}
	if err := state.CreateUser(account, "password"); err != nil {
		t.Fatal(err)
	}
	if err := checkGuestPatch(enable); err == nil {
		t.Error("the name of another account was accepted")
	}
	for _, other := range []map[string]any{
		{},
		{"auth": nil},
		patch(map[string]any{"enabled": false}),
		patch(map[string]any{"enabled": true, "username": "visitor"}),
	} {
		if err := checkGuestPatch(other); err != nil {
			t.Errorf("%v: %v", other, err)
		}
	}
}
