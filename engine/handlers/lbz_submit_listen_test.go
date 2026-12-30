package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/gabehf/koito/engine/middleware"
	"github.com/gabehf/koito/internal/cfg"
	"github.com/gabehf/koito/internal/db"
	"github.com/gabehf/koito/internal/db/sqlite"
	"github.com/gabehf/koito/internal/memkv"
	"github.com/gabehf/koito/internal/models"
	"github.com/stretchr/testify/require"
)

type blockingArtistStore struct {
	*sqlite.Sqlite
	started chan struct{}
	release chan struct{}
	ctx     chan context.Context
	calls   atomic.Int32
}

func (s *blockingArtistStore) GetArtist(ctx context.Context, opts db.GetArtistOpts) (*models.Artist, error) {
	if s.calls.Add(1) == 1 {
		if s.ctx != nil {
			s.ctx <- ctx
		}
		close(s.started)
		<-s.release
	}
	return s.Sqlite.GetArtist(ctx, opts)
}

func TestMain(m *testing.M) {
	if err := cfg.Load(func(key string) string {
		if key == cfg.DISABLE_DEEZER_ENV || key == cfg.DISABLE_COVER_ART_ARCHIVE_ENV {
			return "true"
		}
		return ""
	}, "test"); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

func TestConcurrentPlayingNowAndSingle(t *testing.T) {
	for _, first := range []LbzListenType{ListenTypePlayingNow, ListenTypeSingle} {
		t.Run(string(first), func(t *testing.T) {
			database, err := sqlite.NewInMemory()
			require.NoError(t, err)
			t.Cleanup(func() { database.Close(context.Background()) })
			require.NoError(t, database.Exec(`INSERT INTO users (id, username, password) VALUES (1, 'single', 'test'), (2, 'playing', 'test')`))
			var store *blockingArtistStore

			request := func(listenType LbzListenType) *http.Request {
				payload := LbzSubmitListenPayload{TrackMeta: LbzTrackMeta{
					ArtistName: "artist", TrackName: "track", ReleaseName: "album",
					AdditionalInfo: LbzAdditionalInfo{Duration: 120},
				}}
				userID := int32(2)
				if listenType == ListenTypeSingle {
					userID = 1
					payload.ListenedAt = 1700000000
					payload.TrackMeta.AdditionalInfo.MediaPlayer = "single client"
				}
				body, err := json.Marshal(LbzSubmitListenRequest{ListenType: listenType, Payload: []LbzSubmitListenPayload{payload}})
				require.NoError(t, err)
				r := httptest.NewRequest(http.MethodPost, "/submit-listens", strings.NewReader(string(body)))
				return r.WithContext(context.WithValue(r.Context(), middleware.UserContextKey, &models.User{ID: userID}))
			}
			second := ListenTypeSingle
			if first == ListenTypeSingle {
				second = ListenTypePlayingNow
			}
			firstRequest, secondRequest := request(first), request(second)
			synctest.Test(t, func(t *testing.T) {
				previousStore := memkv.Store
				memkv.Store = memkv.NewStore(0)
				defer func() {
					memkv.Store.Close()
					memkv.Store = previousStore
				}()
				store = &blockingArtistStore{Sqlite: database, started: make(chan struct{}), release: make(chan struct{})}
				handler := LbzSubmitListenHandler(store, nil)
				responses := make(chan *httptest.ResponseRecorder, 2)
				var wg sync.WaitGroup
				var release sync.Once
				defer func() {
					release.Do(func() { close(store.release) })
					wg.Wait()
				}()
				submit := func(r *http.Request) {
					defer wg.Done()
					w := httptest.NewRecorder()
					handler(w, r)
					responses <- w
				}
				wg.Add(1)
				go submit(firstRequest)
				<-store.started
				wg.Add(1)
				go submit(secondRequest)
				synctest.Wait()
				release.Do(func() { close(store.release) })
				wg.Wait()
				for i := 0; i < 2; i++ {
					response := <-responses
					require.Equal(t, http.StatusOK, response.Code, response.Body.String())
				}
				value, ok := memkv.Store.Get("2")
				require.True(t, ok)
				nowPlaying, ok := value.(models.NowPlayingData)
				require.True(t, ok)
				require.EqualValues(t, 1, nowPlaying.TrackID)
				_, ok = memkv.Store.Get("1")
				require.False(t, ok)
			})
			require.EqualValues(t, 1, store.calls.Load(), "catalog associations should be coalesced")
			for _, table := range []string{"artists", "releases", "tracks", "listens"} {
				count, err := database.Count("SELECT COUNT(*) FROM " + table)
				require.NoError(t, err)
				require.Equal(t, 1, count, table)
			}
			var timestamp int64
			var client string
			var userID int32
			require.NoError(t, database.QueryRow("SELECT listened_at, client, user_id FROM listens").Scan(&timestamp, &client, &userID))
			require.EqualValues(t, 1, userID)
			require.EqualValues(t, 1700000000, timestamp)
			require.Equal(t, "single client", client)
		})
	}
}

func TestSharedAssociationSurvivesFirstRequestCancellation(t *testing.T) {
	database, err := sqlite.NewInMemory()
	require.NoError(t, err)
	t.Cleanup(func() { database.Close(context.Background()) })
	require.NoError(t, database.Exec(`INSERT INTO users (id, username, password) VALUES (1, 'first', 'test'), (2, 'second', 'test')`))

	synctest.Test(t, func(t *testing.T) {
		previousStore := memkv.Store
		memkv.Store = memkv.NewStore(0)
		defer func() {
			memkv.Store.Close()
			memkv.Store = previousStore
		}()
		store := &blockingArtistStore{Sqlite: database, started: make(chan struct{}), release: make(chan struct{}), ctx: make(chan context.Context, 1)}
		var release sync.Once
		defer release.Do(func() { close(store.release) })
		handler := LbzSubmitListenHandler(store, nil)
		request := func(userID int32, listenType string) *http.Request {
			body := `{"listen_type":"` + listenType + `","payload":[{"listened_at":1700000000,"track_metadata":{"artist_name":"artist","track_name":"track","release_name":"album","additional_info":{"duration":120}}}]}`
			r := httptest.NewRequest(http.MethodPost, "/submit-listens", strings.NewReader(body))
			return r.WithContext(context.WithValue(r.Context(), middleware.UserContextKey, &models.User{ID: userID}))
		}
		first := request(1, "playing_now")
		ctx, cancel := context.WithCancel(first.Context())
		defer cancel()
		responses := make(chan *httptest.ResponseRecorder, 2)
		submit := func(r *http.Request) {
			w := httptest.NewRecorder()
			handler(w, r)
			responses <- w
		}
		go submit(first.WithContext(ctx))
		<-store.started
		associationCtx := <-store.ctx
		deadline, ok := associationCtx.Deadline()
		require.True(t, ok)
		require.Equal(t, 30*time.Second, time.Until(deadline))
		go submit(request(2, "single"))
		synctest.Wait()
		cancel()
		require.NoError(t, associationCtx.Err())
		release.Do(func() { close(store.release) })
		response1, response2 := <-responses, <-responses
		require.True(t, response1.Code == http.StatusOK || response2.Code == http.StatusOK)
		require.EqualValues(t, 1, store.calls.Load(), "catalog associations should be coalesced")
		_, ok = memkv.Store.Get("1")
		require.False(t, ok, "canceled requests must not update playing-now state")
		var userID int32
		require.NoError(t, database.QueryRow("SELECT user_id FROM listens WHERE user_id = 2").Scan(&userID))
		require.EqualValues(t, 2, userID)
	})
}

func TestBuildCoalescingKey(t *testing.T) {
	first := LbzSubmitListenPayload{TrackMeta: LbzTrackMeta{
		ArtistName: "artist", TrackName: "track", ReleaseName: "release",
	}}
	second := first
	second.TrackMeta.AdditionalInfo.MediaPlayer = "another client"
	if buildCoalescingKey(first) != buildCoalescingKey(second) {
		t.Fatal("client metadata must not change the coalescing key")
	}
	second.TrackMeta.TrackName = "another track"
	if buildCoalescingKey(first) == buildCoalescingKey(second) {
		t.Fatal("different tracks must not share a coalescing key")
	}
}
