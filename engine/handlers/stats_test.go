package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gabehf/koito/internal/cfg"
	"github.com/gabehf/koito/internal/db"
	"github.com/gabehf/koito/internal/logger"
	"github.com/gabehf/koito/internal/memkv"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubStatsStore struct {
	db.DB

	listens       int64
	tracks        int64
	albums        int64
	artists       int64
	timeListenedS int64
	activeDays    int
	longestStreak int
}

func (s *stubStatsStore) CountListens(context.Context, db.Timeframe) (int64, error) {
	return s.listens, nil
}
func (s *stubStatsStore) CountTracks(context.Context, db.Timeframe) (int64, error) {
	return s.tracks, nil
}
func (s *stubStatsStore) CountAlbums(context.Context, db.Timeframe) (int64, error) {
	return s.albums, nil
}
func (s *stubStatsStore) CountArtists(context.Context, db.Timeframe) (int64, error) {
	return s.artists, nil
}
func (s *stubStatsStore) CountTimeListened(context.Context, db.Timeframe) (int64, error) {
	return s.timeListenedS, nil
}
func (s *stubStatsStore) GetActiveDays(context.Context, *time.Location) (int, error) {
	return s.activeDays, nil
}
func (s *stubStatsStore) GetLongestListenStreak(context.Context, db.ListenActivityOpts) (int, error) {
	return s.longestStreak, nil
}

func newStatsRequest(t *testing.T, target string) *http.Request {
	t.Helper()
	require.NoError(t, cfg.Load(func(string) string { return "" }, "test"))
	req := httptest.NewRequest(http.MethodGet, target, nil)
	nop := zerolog.Nop()
	return logger.Inject(req, &nop)
}

func TestStatsHandler_EmptyLibrary(t *testing.T) {
	target := "/apis/web/v1/stats?period=all_time&test_case=empty"
	cacheKey := "stats_period=all_time&test_case=empty_UTC"
	memkv.Store.Delete(cacheKey)
	t.Cleanup(func() { memkv.Store.Delete(cacheKey) })

	store := &stubStatsStore{}
	rec := httptest.NewRecorder()
	req := newStatsRequest(t, target)

	StatsHandler(store)(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	require.NotEmpty(t, rec.Body.String())

	var resp StatsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, int64(0), resp.ListenCount)
	assert.Equal(t, int64(0), resp.TrackCount)
	assert.Equal(t, int64(0), resp.AlbumCount)
	assert.Equal(t, int64(0), resp.ArtistCount)
	assert.Equal(t, int64(0), resp.MinutesListened)
	assert.Equal(t, 0, resp.DaysActive)
	assert.Equal(t, 0, resp.LongestStreak)
	assert.Equal(t, float32(0), resp.AvgDailyPlays)
	assert.Equal(t, float32(0), resp.TracksPerArtist)
	assert.Equal(t, float32(0), resp.AlbumsPerArtist)
}

func TestStatsHandler_NonEmptyLibrary(t *testing.T) {
	target := "/apis/web/v1/stats?period=all_time&test_case=nonempty"
	cacheKey := "stats_period=all_time&test_case=nonempty_UTC"
	memkv.Store.Delete(cacheKey)
	t.Cleanup(func() { memkv.Store.Delete(cacheKey) })

	store := &stubStatsStore{
		listens:       10,
		tracks:        6,
		albums:        4,
		artists:       2,
		timeListenedS: 600,
		activeDays:    5,
		longestStreak: 3,
	}
	rec := httptest.NewRecorder()
	req := newStatsRequest(t, target)

	StatsHandler(store)(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)

	var resp StatsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, int64(10), resp.ListenCount)
	assert.Equal(t, int64(6), resp.TrackCount)
	assert.Equal(t, int64(4), resp.AlbumCount)
	assert.Equal(t, int64(2), resp.ArtistCount)
	assert.Equal(t, int64(10), resp.MinutesListened)
	assert.Equal(t, 5, resp.DaysActive)
	assert.Equal(t, 3, resp.LongestStreak)
	assert.Equal(t, float32(2), resp.AvgDailyPlays)
	assert.Equal(t, float32(3), resp.TracksPerArtist)
	assert.Equal(t, float32(2), resp.AlbumsPerArtist)
}
