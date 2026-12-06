package auth

import (
	"context"
	"net/http"
	"time"

	"github.com/alexedwards/scs/v2"
	"github.com/alexedwards/scs/v2/memstore"

	"petalstudio/internal/config"
)

// Session keys stored in the server-side session.
const (
	KeyUserID     = "user_id"
	KeyCartKey    = "cart_key"
	KeyCSRF       = "csrf_token"
	KeyOAuthState = "oauth_state"
	KeyFlash      = "flash"
)

// NewSessionManager builds an scs session manager backed by an in-memory store.
// For a multi-instance deployment swap memstore for a shared store.
func NewSessionManager(cfg config.Config) *scs.SessionManager {
	sm := scs.New()
	sm.Store = memstore.New()
	sm.Lifetime = 14 * 24 * time.Hour
	sm.IdleTimeout = 24 * time.Hour
	sm.Cookie.Name = "petalstudio_session"
	sm.Cookie.HttpOnly = true
	sm.Cookie.Secure = cfg.CookieSecure
	sm.Cookie.SameSite = http.SameSiteLaxMode
	sm.Cookie.Path = "/"
	sm.Cookie.Persist = true
	return sm
}

// UserID returns the authenticated user's id from the session.
func UserID(ctx context.Context, sm *scs.SessionManager) (uint, bool) {
	v := sm.Get(ctx, KeyUserID)
	switch n := v.(type) {
	case uint:
		return n, n != 0
	case int64:
		return uint(n), n != 0
	case int:
		return uint(n), n != 0
	}
	return 0, false
}

// Login stores the user's id in the session, renewing the token to prevent
// session fixation.
func Login(ctx context.Context, sm *scs.SessionManager, userID uint) error {
	if err := sm.RenewToken(ctx); err != nil {
		return err
	}
	sm.Put(ctx, KeyUserID, userID)
	return nil
}

// Logout clears the session.
func Logout(ctx context.Context, sm *scs.SessionManager) {
	sm.Destroy(ctx)
}

// Flash stores a one-time message for the next request.
func Flash(ctx context.Context, sm *scs.SessionManager, msg string) {
	sm.Put(ctx, KeyFlash, msg)
}

// PopFlash removes and returns the pending flash message, if any.
func PopFlash(ctx context.Context, sm *scs.SessionManager) string {
	return sm.PopString(ctx, KeyFlash)
}
