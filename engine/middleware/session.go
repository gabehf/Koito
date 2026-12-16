package middleware

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gabehf/koito/internal/db"
	"github.com/gabehf/koito/internal/logger"
	"github.com/gabehf/koito/internal/models"
)

const (
	// SessionCookieName is the cookie that carries the session ID.
	SessionCookieName = "koito_session"

	// SessionCookieRefreshInterval is how stale a persistent session may get
	// before its database row and cookie are extended again. Extending on
	// every request would write to the database constantly and re-send the
	// cookie with every response, so a session is extended at most once a day.
	SessionCookieRefreshInterval = 24 * time.Hour
)

// SetSessionCookie writes the session cookie. The cookie expiry always mirrors
// the server-side session expiry so that the browser does not drop a session
// that the server still considers valid.
func SetSessionCookie(w http.ResponseWriter, r *http.Request, sessionID string, expiresAt time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    sessionID,
		Path:     "/",
		Expires:  expiresAt,
		HttpOnly: true,
		Secure:   IsSecureRequest(r),
		SameSite: http.SameSiteLaxMode,
	})
}

// ClearSessionCookie expires the session cookie.
func ClearSessionCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   IsSecureRequest(r),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

// IsSecureRequest reports whether the request was served over HTTPS, either
// directly or through a reverse proxy that sets X-Forwarded-Proto.
func IsSecureRequest(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	proto, _, _ := strings.Cut(r.Header.Get("X-Forwarded-Proto"), ",")
	return strings.EqualFold(strings.TrimSpace(proto), "https")
}

// RefreshSessionIfDue extends a persistent session and re-sends the cookie so
// the browser expiry follows the server-side session. Non-persistent sessions
// keep the absolute expiry they were created with. It reports whether the
// session was extended.
func RefreshSessionIfDue(ctx context.Context, store db.UserStore, w http.ResponseWriter, r *http.Request, sess *models.Session) bool {
	if sess == nil || !sess.Persistent {
		return false
	}

	now := time.Now()
	// The session is only due for an extension once the last one is older than
	// SessionCookieRefreshInterval, which shows up as an expiry that is no
	// longer close to a full lifetime away.
	if sess.ExpiresAt.After(now.Add(models.PersistentSessionLifetime - SessionCookieRefreshInterval)) {
		return false
	}

	expiresAt := now.Add(models.PersistentSessionLifetime)
	if err := store.RefreshSession(ctx, sess.ID, expiresAt); err != nil {
		logger.FromContext(ctx).Err(err).Msg("RefreshSessionIfDue: Failed to extend session")
		return false
	}

	SetSessionCookie(w, r, sess.ID.String(), expiresAt)
	return true
}
