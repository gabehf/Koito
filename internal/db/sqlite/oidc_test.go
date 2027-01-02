package sqlite_test

import (
	"context"
	"testing"

	"github.com/gabehf/koito/internal/db"
	"github.com/gabehf/koito/internal/db/sqlite"
	"github.com/gabehf/koito/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOidcLinks_CRUDAndIssuerScoping(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	store, err := sqlite.NewInMemory()
	require.NoError(t, err)
	defer store.Close(ctx)

	alice, err := store.SaveUser(ctx, db.SaveUserOpts{
		Username: "alice",
		Password: "password123",
		Role:     models.UserRoleAdmin,
	})
	require.NoError(t, err)

	bob, err := store.SaveUser(ctx, db.SaveUserOpts{
		Username: "bob",
		Password: "password123",
		Role:     models.UserRoleUser,
	})
	require.NoError(t, err)

	issuerA := "https://id.example.com"
	issuerB := "https://other-idp.example.com"

	// Save a link for Alice on issuerA.
	link, err := store.SaveOidcLink(ctx, alice.ID, issuerA, "sub-001")
	require.NoError(t, err)
	require.NotNil(t, link)
	assert.Equal(t, alice.ID, link.UserID)
	assert.Equal(t, issuerA, link.Issuer)
	assert.Equal(t, "sub-001", link.Subject)
	assert.NotZero(t, link.ID)

	// Lookup succeeds for exact (issuer, subject).
	found, err := store.GetUserByOidcSubject(ctx, issuerA, "sub-001")
	require.NoError(t, err)
	require.NotNil(t, found)
	assert.Equal(t, alice.ID, found.ID)
	assert.Equal(t, "alice", found.Username)

	// Same subject on a different issuer MUST NOT match.
	wrongIssuer, err := store.GetUserByOidcSubject(ctx, issuerB, "sub-001")
	require.NoError(t, err)
	assert.Nil(t, wrongIssuer)

	// Unknown subject returns nil, nil.
	missing, err := store.GetUserByOidcSubject(ctx, issuerA, "sub-unknown")
	require.NoError(t, err)
	assert.Nil(t, missing)

	// Duplicate (issuer, subject) for another user must fail.
	_, err = store.SaveOidcLink(ctx, bob.ID, issuerA, "sub-001")
	require.Error(t, err)

	// Username rename keeps the OIDC link intact because it references user_id.
	err = store.UpdateUser(ctx, db.UpdateUserOpts{ID: alice.ID, Username: "alice-renamed"})
	require.NoError(t, err)

	afterRename, err := store.GetUserByOidcSubject(ctx, issuerA, "sub-001")
	require.NoError(t, err)
	require.NotNil(t, afterRename)
	assert.Equal(t, alice.ID, afterRename.ID)
	assert.Equal(t, "alice-renamed", afterRename.Username)

	// List links by user ID.
	aliceLinks, err := store.GetOidcLinksByUserID(ctx, alice.ID)
	require.NoError(t, err)
	require.Len(t, aliceLinks, 1)
	assert.Equal(t, link.ID, aliceLinks[0].ID)

	bobLinks, err := store.GetOidcLinksByUserID(ctx, bob.ID)
	require.NoError(t, err)
	assert.Empty(t, bobLinks)

	// Bob cannot delete Alice's link.
	err = store.DeleteOidcLink(ctx, bob.ID, link.ID)
	require.NoError(t, err)
	stillThere, err := store.GetUserByOidcSubject(ctx, issuerA, "sub-001")
	require.NoError(t, err)
	require.NotNil(t, stillThere)

	// Alice can delete her own link.
	err = store.DeleteOidcLink(ctx, alice.ID, link.ID)
	require.NoError(t, err)
	afterDelete, err := store.GetUserByOidcSubject(ctx, issuerA, "sub-001")
	require.NoError(t, err)
	assert.Nil(t, afterDelete)
}
