package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/gabehf/koito/internal/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetUserBySession(t *testing.T) {
	ctx := context.Background()
	s, err := NewInMemory()
	require.NoError(t, err)
	require.NoError(t, s.Exec(`INSERT INTO users (id, username, role, password) VALUES (1, 'alice', 'user', X'00')`))

	expiresAt := time.Now().Add(models.PersistentSessionLifetime).UTC().Truncate(time.Second)

	t.Run("returns the user and session details", func(t *testing.T) {
		saved, err := s.SaveSession(ctx, 1, expiresAt, true)
		require.NoError(t, err)

		user, session, err := s.GetUserBySession(ctx, saved.ID)
		require.NoError(t, err)
		require.NotNil(t, user)
		require.NotNil(t, session)
		assert.Equal(t, int32(1), user.ID)
		assert.Equal(t, "alice", user.Username)
		assert.Equal(t, models.UserRoleUser, user.Role)
		assert.Equal(t, saved.ID, session.ID)
		assert.Equal(t, int32(1), session.UserID)
		assert.True(t, session.Persistent)
		assert.True(t, expiresAt.Equal(session.ExpiresAt), "expiry %s, want %s", session.ExpiresAt, expiresAt)
		assert.False(t, session.CreatedAt.IsZero())
	})

	t.Run("reports non-persistent sessions as persistent=false", func(t *testing.T) {
		saved, err := s.SaveSession(ctx, 1, time.Now().Add(time.Hour), false)
		require.NoError(t, err)

		user, session, err := s.GetUserBySession(ctx, saved.ID)
		require.NoError(t, err)
		require.NotNil(t, user)
		require.NotNil(t, session)
		assert.False(t, session.Persistent)
	})

	t.Run("returns the updated expiry after a refresh", func(t *testing.T) {
		saved, err := s.SaveSession(ctx, 1, time.Now().Add(time.Hour), true)
		require.NoError(t, err)
		newExpiry := time.Now().Add(models.PersistentSessionLifetime).UTC().Truncate(time.Second)
		require.NoError(t, s.RefreshSession(ctx, saved.ID, newExpiry))

		_, session, err := s.GetUserBySession(ctx, saved.ID)
		require.NoError(t, err)
		require.NotNil(t, session)
		assert.True(t, newExpiry.Equal(session.ExpiresAt), "expiry %s, want %s", session.ExpiresAt, newExpiry)
	})

	t.Run("ignores expired sessions", func(t *testing.T) {
		saved, err := s.SaveSession(ctx, 1, time.Now().Add(-time.Minute), true)
		require.NoError(t, err)

		user, session, err := s.GetUserBySession(ctx, saved.ID)
		require.NoError(t, err)
		assert.Nil(t, user)
		assert.Nil(t, session)
	})

	t.Run("unknown session id returns nothing", func(t *testing.T) {
		user, session, err := s.GetUserBySession(ctx, uuid.New())
		require.NoError(t, err)
		assert.Nil(t, user)
		assert.Nil(t, session)
	})
}
