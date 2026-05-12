package auth

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type contextKey string

const currentUserKey contextKey = "currentUser"

func CurrentUserFromContext(ctx context.Context) (*CurrentUser, bool) {
	user, ok := ctx.Value(currentUserKey).(*CurrentUser)
	return user, ok
}

func SetTokenCookies(w http.ResponseWriter, tokens *TokenPair) {
	secure := cookieSecure()
	maxAge := tokens.ExpiresIn
	if maxAge <= 0 {
		maxAge = 15 * 60
	}
	http.SetCookie(w, &http.Cookie{
		Name:     AccessCookieName,
		Value:    tokens.AccessToken,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
	http.SetCookie(w, &http.Cookie{
		Name:     RefreshCookieName,
		Value:    tokens.RefreshToken,
		Path:     "/",
		MaxAge:   int((30 * 24 * time.Hour).Seconds()),
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}

func ClearTokenCookies(w http.ResponseWriter) {
	clearCookie(w, AccessCookieName)
	clearCookie(w, RefreshCookieName)
}

func AccessToken(r *http.Request) string {
	cookie, err := r.Cookie(AccessCookieName)
	if err != nil {
		return ""
	}
	return cookie.Value
}

func RequireSession(client *Client) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := AccessToken(r)
			if token == "" {
				redirectToLogin(w, r)
				return
			}

			user, err := client.CurrentUser(r.Context(), token)
			if err != nil {
				ClearTokenCookies(w)
				redirectToLogin(w, r)
				return
			}

			ctx := context.WithValue(r.Context(), currentUserKey, user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequirePermission(permission string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, _ := CurrentUserFromContext(r.Context())
			if !HasPermission(user, permission) {
				if r.Header.Get("HX-Request") == "true" {
					w.WriteHeader(http.StatusForbidden)
					fmt.Fprint(w, `<div class="alert alert-error shadow-sm"><span>You do not have permission to open this page.</span></div>`)
					return
				}
				http.Error(w, "You do not have permission to open this page.", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func HasPermission(user *CurrentUser, permission string) bool {
	if permission == "" {
		return true
	}
	if user == nil {
		return false
	}
	if user.IsSuperAdmin {
		return true
	}
	for _, granted := range user.Permissions {
		granted = strings.TrimSpace(granted)
		if granted == "*" || granted == permission {
			return true
		}
	}
	return false
}

func redirectToLogin(w http.ResponseWriter, r *http.Request) {
	target := "/login"
	if r.URL.Path != "/" {
		target += "?return_to=" + url.QueryEscape(r.URL.RequestURI())
	}
	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Redirect", target)
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	http.Redirect(w, r, target, http.StatusFound)
}

func clearCookie(w http.ResponseWriter, name string) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   cookieSecure(),
		SameSite: http.SameSiteLaxMode,
	})
}

func cookieSecure() bool {
	value := strings.ToLower(strings.TrimSpace(os.Getenv("SPUR_COOKIE_SECURE")))
	return value == "true" || value == "1" || value == "yes"
}
