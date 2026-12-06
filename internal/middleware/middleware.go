package middleware

import (
	"context"
	"net/http"
	"net/url"

	"github.com/alexedwards/scs/v2"
	"gorm.io/gorm"

	"petalstudio/internal/auth"
	"petalstudio/internal/models"
)

type ctxKey string

const (
	userCtxKey ctxKey = "user"
	csrfCtxKey ctxKey = "csrf"
)

// LoadUser resolves the session's user id into a *models.User on the request
// context. Missing or stale sessions are simply left anonymous.
func LoadUser(db *gorm.DB, sm *scs.SessionManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id, ok := auth.UserID(r.Context(), sm)
			if ok {
				var u models.User
				if err := db.WithContext(r.Context()).First(&u, id).Error; err == nil {
					r = r.WithContext(context.WithValue(r.Context(), userCtxKey, &u))
				} else {
					sm.Remove(r.Context(), auth.KeyUserID)
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// User returns the authenticated user, or nil for anonymous requests.
func User(ctx context.Context) *models.User {
	u, _ := ctx.Value(userCtxKey).(*models.User)
	return u
}

// RequireAuth redirects anonymous visitors to the login page.
func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if User(r.Context()) == nil {
			if r.Header.Get("HX-Request") == "true" {
				w.Header().Set("HX-Redirect", "/cont/login?next="+url.QueryEscape(r.URL.RequestURI()))
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next := url.QueryEscape(r.URL.RequestURI())
			http.Redirect(w, r, "/cont/login?next="+next, http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// RequireAdmin allows only administrators through.
func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := User(r.Context())
		if u == nil {
			http.Redirect(w, r, "/cont/login?next="+url.QueryEscape(r.URL.RequestURI()), http.StatusSeeOther)
			return
		}
		if !u.IsAdmin() {
			http.Error(w, "Acces interzis", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Token returns the CSRF token for the current request.
func Token(ctx context.Context) string {
	s, _ := ctx.Value(csrfCtxKey).(string)
	return s
}

func isSafeMethod(m string) bool {
	switch m {
	case http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodTrace:
		return true
	}
	return false
}

// CSRF enforces a double-submit style token stored in the server-side session.
// Unsafe requests must carry the token either in the X-CSRF-Token header (HTMX)
// or in the _csrf form field. The Stripe webhook is exempt because it is
// authenticated by signature verification instead.
func CSRF(sm *scs.SessionManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/webhooks/stripe" {
				next.ServeHTTP(w, r)
				return
			}

			token := sm.GetString(r.Context(), auth.KeyCSRF)
			if token == "" {
				token, _ = auth.RandomToken(32)
				sm.Put(r.Context(), auth.KeyCSRF, token)
			}
			r = r.WithContext(context.WithValue(r.Context(), csrfCtxKey, token))

			if !isSafeMethod(r.Method) {
				given := r.Header.Get("X-CSRF-Token")
				if given == "" {
					given = r.FormValue("_csrf")
				}
				if !auth.ConstantTimeEqual(token, given) {
					http.Error(w, "Token CSRF invalid", http.StatusForbidden)
					return
				}
			}

			next.ServeHTTP(w, r)
		})
	}
}
