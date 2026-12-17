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

	// SessionRefreshInterval is the longest a persistent session may go
	// without being extended while it is being used. Extending it on every
	// request would write to the database and re-send the cookie constantly,
	// so a session is extended at most once a day.
	SessionRefreshInterval = 24 * time.Hour
)

// SetSessionCookie writes the session cookie. The cookie expiry mirrors the
// server-side session expiry so the browser does not drop a session that the
// server still considers valid.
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
//
// A persistent session expires PersistentSessionLifetime after its last
// extension, so the time since that extension is measured by how far its
// expiry is from now. Sessions whose expiry is still more than
// PersistentSessionLifetime-SessionRefreshInterval away were extended within
// the last SessionRefreshInterval and are left alone.
func RefreshSessionIfDue(
	ctx context.Context,
	store db.UserStore,
	w http.ResponseWriter,
	r *http.Request,
	sess *models.Session,
) bool {
	if sess == nil || !sess.Persistent {
		return false
	}

	now := time.Now()
	if !sess.ExpiresAt.After(now) {
		return false
	}
	if sess.ExpiresAt.After(now.Add(models.PersistentSessionLifetime - SessionRefreshInterval)) {
		return false
	}

	expiresAt := now.Add(models.PersistentSessionLifetime)
	if err := store.RefreshSession(ctx, sess.ID, expiresAt); err != nil {
		logger.FromContext(ctx).Err(err).Msg("RefreshSessionIfDue: failed to extend session")
		return false
	}

	SetSessionCookie(w, r, sess.ID.String(), expiresAt)
	return true
}
