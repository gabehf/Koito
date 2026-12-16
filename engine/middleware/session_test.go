package middleware

import (
	"context"
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gabehf/koito/internal/db"
	"github.com/gabehf/koito/internal/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeUserStore records session refreshes so the refresh policy can be tested
// without a database. Every other UserStore method is unused.
type fakeUserStore struct {
	db.UserStore
	refreshCalls int
	refreshedID  uuid.UUID
	refreshedTo  time.Time
	refreshErr   error
}

func (f *fakeUserStore) RefreshSession(_ context.Context, sessionID uuid.UUID, expiresAt time.Time) error {
	f.refreshCalls++
	f.refreshedID = sessionID
	f.refreshedTo = expiresAt
	return f.refreshErr
}

func TestIsSecureRequest(t *testing.T) {
	tests := []struct {
		name    string
		tls     bool
		forward string
		want    bool
	}{
		{name: "plain http", want: false},
		{name: "direct tls", tls: true, want: true},
		{name: "proxy sets https", forward: "https", want: true},
		{name: "proxy sets https with upper case", forward: "HTTPS", want: true},
		{name: "proxy appends http after https", forward: "https, http", want: true},
		{name: "proxy sets http", forward: "http", want: false},
		{name: "tls wins over a spoofed http header", tls: true, forward: "http", want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/apis/web/v1/user", nil)
			if tt.tls {
				r.TLS = &tls.ConnectionState{}
			}
			if tt.forward != "" {
				r.Header.Set("X-Forwarded-Proto", tt.forward)
			}
			assert.Equal(t, tt.want, IsSecureRequest(r))
		})
	}
}

func TestSetSessionCookie(t *testing.T) {
	expiresAt := time.Now().Add(models.PersistentSessionLifetime).UTC().Truncate(time.Second)

	t.Run("plain http deployment", func(t *testing.T) {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodPost, "/apis/web/v1/login", nil)

		SetSessionCookie(w, r, "session-id", expiresAt)

		cookies := w.Result().Cookies()
		require.Len(t, cookies, 1)
		cookie := cookies[0]
		assert.Equal(t, SessionCookieName, cookie.Name)
		assert.Equal(t, "session-id", cookie.Value)
		assert.Equal(t, "/", cookie.Path)
		assert.True(t, cookie.HttpOnly)
		assert.False(t, cookie.Secure)
		assert.Equal(t, http.SameSiteLaxMode, cookie.SameSite)
		assert.True(t, expiresAt.Equal(cookie.Expires), "cookie expires at %s, want %s", cookie.Expires, expiresAt)
	})

	t.Run("reverse proxy terminating tls", func(t *testing.T) {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodPost, "/apis/web/v1/login", nil)
		r.Header.Set("X-Forwarded-Proto", "https")

		SetSessionCookie(w, r, "session-id", expiresAt)

		cookies := w.Result().Cookies()
		require.Len(t, cookies, 1)
		assert.True(t, cookies[0].Secure)
	})
}

func TestClearSessionCookie(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/apis/web/v1/logout", nil)

	ClearSessionCookie(w, r)

	cookies := w.Result().Cookies()
	require.Len(t, cookies, 1)
	cookie := cookies[0]
	assert.Equal(t, SessionCookieName, cookie.Name)
	assert.Empty(t, cookie.Value)
	assert.Equal(t, -1, cookie.MaxAge)
	assert.True(t, cookie.HttpOnly)
	assert.Equal(t, http.SameSiteLaxMode, cookie.SameSite)
}

func TestRefreshSessionIfDue(t *testing.T) {
	sessionID := uuid.New()

	t.Run("non-persistent session keeps its absolute expiry", func(t *testing.T) {
		store := &fakeUserStore{}
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodGet, "/apis/web/v1/user", nil)
		sess := &models.Session{
			ID:         sessionID,
			ExpiresAt:  time.Now().Add(time.Hour),
			Persistent: false,
		}

		assert.False(t, RefreshSessionIfDue(context.Background(), store, w, r, sess))
		assert.Zero(t, store.refreshCalls)
		assert.Empty(t, w.Result().Cookies())
	})

	t.Run("recently extended session is left alone", func(t *testing.T) {
		store := &fakeUserStore{}
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodGet, "/apis/web/v1/user", nil)
		sess := &models.Session{
			ID:         sessionID,
			ExpiresAt:  time.Now().Add(models.PersistentSessionLifetime),
			Persistent: true,
		}

		assert.False(t, RefreshSessionIfDue(context.Background(), store, w, r, sess))
		assert.Zero(t, store.refreshCalls)
		assert.Empty(t, w.Result().Cookies())
	})

	t.Run("stale persistent session is extended and the cookie is re-sent", func(t *testing.T) {
		store := &fakeUserStore{}
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodGet, "/apis/web/v1/user", nil)
		sess := &models.Session{
			ID:         sessionID,
			ExpiresAt:  time.Now().Add(models.PersistentSessionLifetime - SessionCookieRefreshInterval),
			Persistent: true,
		}

		require.True(t, RefreshSessionIfDue(context.Background(), store, w, r, sess))

		require.Equal(t, 1, store.refreshCalls)
		assert.Equal(t, sessionID, store.refreshedID)
		assert.WithinDuration(t, time.Now().Add(models.PersistentSessionLifetime), store.refreshedTo, time.Minute)

		cookies := w.Result().Cookies()
		require.Len(t, cookies, 1)
		assert.Equal(t, sessionID.String(), cookies[0].Value)
		assert.WithinDuration(t, store.refreshedTo, cookies[0].Expires, time.Second)
	})

	t.Run("database failure leaves the cookie untouched", func(t *testing.T) {
		store := &fakeUserStore{refreshErr: assert.AnError}
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodGet, "/apis/web/v1/user", nil)
		sess := &models.Session{
			ID:         sessionID,
			ExpiresAt:  time.Now().Add(time.Hour),
			Persistent: true,
		}

		assert.False(t, RefreshSessionIfDue(context.Background(), store, w, r, sess))
		assert.Equal(t, 1, store.refreshCalls)
		assert.Empty(t, w.Result().Cookies())
	})

	t.Run("missing session is ignored", func(t *testing.T) {
		store := &fakeUserStore{}
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodGet, "/apis/web/v1/user", nil)

		assert.False(t, RefreshSessionIfDue(context.Background(), store, w, r, nil))
		assert.Zero(t, store.refreshCalls)
		assert.Empty(t, w.Result().Cookies())
	})
}
