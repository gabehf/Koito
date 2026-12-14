package catalog_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/gabehf/koito/internal/catalog"
	"github.com/gabehf/koito/internal/db"
	"github.com/gabehf/koito/internal/models"
	"github.com/stretchr/testify/require"
)

type recordingListenStore struct {
	db.ListenStore
	listens []db.SaveListenOpts
	err     error
}

func (s *recordingListenStore) SaveListen(_ context.Context, opts db.SaveListenOpts) error {
	s.listens = append(s.listens, opts)
	return s.err
}

func TestSaveAssociatedListenPerRequest(t *testing.T) {
	store := &recordingListenStore{}
	association := &catalog.ListenAssociation{
		Track: &models.Track{ID: 42, Title: "Track"},
		Album: &models.Album{Title: "Album"},
	}
	now := time.Now()
	for _, opts := range []catalog.SubmitListenOpts{
		{UserID: 1, Client: "one", Time: now},
		{UserID: 2, Client: "two", Time: now.Add(time.Second)},
	} {
		require.NoError(t, catalog.SaveAssociatedListen(context.Background(), store, opts, association))
	}
	require.Equal(t, []db.SaveListenOpts{
		{TrackID: 42, UserID: 1, Client: "one", Time: now.Truncate(time.Second)},
		{TrackID: 42, UserID: 2, Client: "two", Time: now.Add(time.Second).Truncate(time.Second)},
	}, store.listens)

	store.err = errors.New("save failed")
	require.ErrorIs(t, catalog.SaveAssociatedListen(context.Background(), store, catalog.SubmitListenOpts{}, association), store.err)
	require.NoError(t, catalog.SaveAssociatedListen(context.Background(), store, catalog.SubmitListenOpts{SkipSaveListen: true}, association))
	require.Len(t, store.listens, 3)
}
