package web

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gtsteffaniak/filebrowser/backend/internal/adapters/fs/files"
	"github.com/gtsteffaniak/filebrowser/backend/internal/auth"
	"github.com/gtsteffaniak/filebrowser/backend/internal/database/users"
	"github.com/gtsteffaniak/filebrowser/backend/internal/errors"
	"github.com/gtsteffaniak/filebrowser/backend/internal/state"
	"github.com/gtsteffaniak/filebrowser/backend/pkg/settings"
	"github.com/gtsteffaniak/go-logger/logger"

	jwt "github.com/golang-jwt/jwt/v4"
)

// Guest mode opens the app without a login. Visitors get a normal session of one shared user,
// so scopes, permissions and access rules work as for every other user. The account itself
// cannot be changed from a guest session: visitors keep their preferences in the browser.

var (
	guestMu sync.Mutex
	// All visitors use the same token, so visits do not fill the session storage.
	guestToken string
)

// guestSessionUser returns the shared guest user and creates it on first use.
func guestSessionUser() (*users.User, error) {
	username := settings.GuestUsername()
	existing, err := state.GetUserByUsername(username)
	if err == nil {
		if !existing.IsGuest() {
			return nil, guestNameTakenError(&existing)
		}
		return &existing, nil
	}
	if err != errors.ErrNotExist {
		return nil, err
	}

	guest := users.User{
		FrontendUser: users.FrontendUser{
			Username:    username,
			LoginMethod: users.LoginMethodGuest,
			// No account permissions, whatever the defaults for new users are
			Permissions: users.MarkPermissionsConfigured(users.Permissions{}),
		},
	}
	state.ApplyUserDefaults(&guest)
	guest.Permissions = users.MarkPermissionsConfigured(users.Permissions{})
	for i := range guest.BackendScopes {
		perms := guest.BackendScopes[i].Permissions
		guest.BackendScopes[i].Permissions = users.MarkSourceFilePermissionsConfigured(users.SourceFilePermissions{
			View:     perms.View,
			Download: perms.Download,
		})
	}
	if err = state.CreateUser(&guest, ""); err != nil {
		return nil, err
	}
	if dirErr := files.MakeUserDirs(&guest, true); dirErr != nil {
		logger.Error(dirErr.Error())
	}
	logger.Infof("guest mode: created user %q with read-only access", username)
	created, err := state.GetUserByUsername(username)
	if err != nil {
		return nil, err
	}
	return &created, nil
}

func guestNameTakenError(account *users.User) error {
	return fmt.Errorf("guest mode: user %q already exists with the login method %q, set another auth.methods.guest.username", account.Username, account.LoginMethod)
}

// checkGuestPatch refuses to turn guest mode on while another account has the name of the guest.
func checkGuestPatch(patch map[string]any) error {
	auth, _ := patch["auth"].(map[string]any)
	methods, _ := auth["methods"].(map[string]any)
	guest, _ := methods["guest"].(map[string]any)
	if _, renamed := guest["username"]; renamed || guest["enabled"] != true {
		return nil
	}
	if existing, err := state.GetUserByUsername(settings.GuestUsername()); err == nil && !existing.IsGuest() {
		return guestNameTakenError(&existing)
	}
	return nil
}

// initGuestUser creates the guest when guest mode starts, so admins can set it up before the first visit.
func initGuestUser() {
	if !settings.Config.Auth.Methods.GuestAuth.Enabled {
		return
	}
	guestMu.Lock()
	defer guestMu.Unlock()
	if _, err := guestSessionUser(); err != nil {
		logger.Errorf("guest mode is not available: %v", err)
	}
}

// guestSession returns the token all guests share and its expiry.
func guestSession() (*users.User, string, time.Time, error) {
	guestMu.Lock()
	defer guestMu.Unlock()
	user, err := guestSessionUser()
	if err != nil {
		return nil, "", time.Time{}, err
	}
	if expires, ok := guestTokenExpiry(guestToken, user); ok {
		return user, guestToken, expires, nil
	}
	token, err := mintAndRegisterSessionToken(user)
	if err != nil {
		return nil, "", time.Time{}, err
	}
	guestToken = token
	return user, token, time.Now().Add(time.Hour * time.Duration(settings.Config.Auth.TokenExpirationHours)), nil
}

// guestTokenExpiry reports whether the shared token can still be handed out. In the second
// half of its lifetime it is replaced, but it stays valid for the visitors who have it.
func guestTokenExpiry(token string, user *users.User) (time.Time, bool) {
	if token == "" || state.IsTokenRevoked(token) {
		return time.Time{}, false
	}
	if owner, isSession, ok := state.HashedTokenOwner(token); !ok || !isSession || owner != user.ID {
		return time.Time{}, false
	}
	var claims users.AuthToken
	if _, err := jwt.ParseWithClaims(token, &claims, auth.JWTSigningKeyFunc()); err != nil || claims.RegisteredClaims.ExpiresAt == nil {
		return time.Time{}, false
	}
	expires := claims.RegisteredClaims.ExpiresAt.Time
	lifetime := time.Hour * time.Duration(settings.Config.Auth.TokenExpirationHours)
	return expires, time.Until(expires) > lifetime/2
}

// guestLoginHandler starts a guest session.
// @Summary Guest login
// @Description Starts a session as the shared guest user. Only available when auth.methods.guest is enabled.
// @Tags Auth
// @Produce plain
// @Success 200 {string} string "JWT token for authentication"
// @Failure 403 {object} map[string]string "Forbidden - guest mode is disabled"
// @Failure 429 {object} map[string]string "Too many requests"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/auth/guest [post]
func guestLoginHandler(w http.ResponseWriter, r *http.Request, d *Context) (int, error) {
	if !settings.Config.Auth.Methods.GuestAuth.Enabled {
		return http.StatusForbidden, fmt.Errorf("guest mode is disabled")
	}
	user, token, expires, err := guestSession()
	if err != nil {
		logger.Errorf("guest login failed: %v", err)
		return http.StatusInternalServerError, fmt.Errorf("guest mode is not available")
	}
	SetUserInResponseWriter(w, user)
	SetSessionCookie(w, r, token, expires.Add(sessionCookieBuffer))
	w.Header().Set("Content-Type", "text/plain")
	if _, err := w.Write([]byte(token)); err != nil {
		return http.StatusInternalServerError, err
	}
	return 0, nil
}

// capGuestPermissions keeps a guest from ever acting as admin or creating API keys, even when
// the account was given these permissions.
func capGuestPermissions(u *users.User) {
	if u.IsGuest() {
		u.Permissions.Admin = false
		u.Permissions.Api = false
	}
}

// withAccount is withUser for what belongs to the account itself, which guests cannot change.
func withAccount(fn handleFunc) http.HandlerFunc {
	return withUser(func(w http.ResponseWriter, r *http.Request, d *requestContext) (int, error) {
		if d.User.IsGuest() {
			return http.StatusForbidden, fmt.Errorf("not available to guests")
		}
		return fn(w, r, d)
	})
}

// anonymousUser is who visits a share without being logged in.
func anonymousUser() *users.User {
	u := &users.User{FrontendUser: users.FrontendUser{Username: users.AnonymousUserName}}
	state.ApplyUserDefaults(u)
	return u
}
