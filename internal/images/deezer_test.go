package images

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gabehf/koito/queue"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestDeezerClient(t *testing.T, handler http.HandlerFunc) *DeezerClient {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	c := &DeezerClient{
		url:          srv.URL,
		userAgent:    "Koito-test",
		requestQueue: queue.NewRequestQueue(100, 100),
	}
	t.Cleanup(c.Shutdown)
	return c
}

func TestGetArtistImages_TrimsNameSkipsPlaceholdersAndPrefersHighestFans(t *testing.T) {
	realURL := "https://cdn-images.dzcdn.net/images/artist/354c66e1d78bd01eb9d236ce94913715/1000x1000-000000-80-0-0.jpg"
	c := newTestDeezerClient(t, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/search/artist", r.URL.Path)
		require.Equal(t, "ILLIT", r.URL.Query().Get("q"))
		_ = json.NewEncoder(w).Encode(DeezerArtistResponse{
			Data: []DeezerArtist{
				{
					Name:      "Illit",
					NbFan:     0,
					PictureXL: "https://cdn-images.dzcdn.net/images/artist//1000x1000-000000-80-0-0.jpg",
				},
				{
					Name:      "ILLit",
					NbFan:     550,
					PictureXL: "https://cdn-images.dzcdn.net/images/artist/d41d8cd98f00b204e9800998ecf8427e/1000x1000-000000-80-0-0.jpg",
				},
				{
					Name:      "Illit",
					NbFan:     22,
					PictureXL: "https://cdn-images.dzcdn.net/images/artist/f2711e3db4f27c83bec8d16bad0996e6/1000x1000-000000-80-0-0.jpg",
				},
				{
					Name:      "ILLIT ",
					NbFan:     198509,
					PictureXL: realURL,
				},
			},
		})
	})

	img, err := c.GetArtistImages(context.Background(), []string{"ILLIT"})
	require.NoError(t, err)
	assert.Equal(t, realURL, img)
}

func TestGetArtistImages_RejectsOnlyPlaceholders(t *testing.T) {
	c := newTestDeezerClient(t, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(DeezerArtistResponse{
			Data: []DeezerArtist{
				{
					Name:      "Ghost",
					NbFan:     10,
					PictureXL: "https://cdn-images.dzcdn.net/images/artist//1000x1000-000000-80-0-0.jpg",
				},
				{
					Name:      "Ghost",
					NbFan:     20,
					PictureXL: "https://cdn-images.dzcdn.net/images/artist/d41d8cd98f00b204e9800998ecf8427e/1000x1000-000000-80-0-0.jpg",
				},
			},
		})
	})

	img, err := c.GetArtistImages(context.Background(), []string{"Ghost"})
	assert.Error(t, err)
	assert.Empty(t, img)
}

func TestGetArtistImages_DiacriticFolding(t *testing.T) {
	expected := "https://cdn-images.dzcdn.net/images/artist/66a5d1480a1bccb85bb9f6488cc760c1/1000x1000-000000-80-0-0.jpg"
	c := newTestDeezerClient(t, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(DeezerArtistResponse{
			Data: []DeezerArtist{
				{
					Name:      "Ula",
					NbFan:     350,
					PictureXL: expected,
				},
			},
		})
	})

	img, err := c.GetArtistImages(context.Background(), []string{"Ūla"})
	require.NoError(t, err)
	assert.Equal(t, expected, img)
}

func TestGetArtistImages_CollabLeadArtistFallback(t *testing.T) {
	expected := "https://cdn-images.dzcdn.net/images/artist/f2eb18cecccc09cc7c462b30fbff767a/1000x1000-000000-80-0-0.jpg"
	c := newTestDeezerClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("q") {
		case "VANISHING GIRL":
			_ = json.NewEncoder(w).Encode(DeezerArtistResponse{
				Data: []DeezerArtist{
					{Name: "VANISHING GIRL", NbFan: 121, PictureXL: expected},
				},
			})
		default:
			_ = json.NewEncoder(w).Encode(DeezerArtistResponse{Data: []DeezerArtist{}})
		}
	})

	img, err := c.GetArtistImages(context.Background(), []string{"VANISHING GIRL & Rosemary Fairweather"})
	require.NoError(t, err)
	assert.Equal(t, expected, img)
}

func TestGetArtistImages_ContinuesToNextAliasWhenFirstEmpty(t *testing.T) {
	expected := "https://cdn-images.dzcdn.net/images/artist/real/1000x1000-000000-80-0-0.jpg"
	c := newTestDeezerClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("q") {
		case "Missing Alias":
			_ = json.NewEncoder(w).Encode(DeezerArtistResponse{Data: []DeezerArtist{}})
		case "Real Artist":
			_ = json.NewEncoder(w).Encode(DeezerArtistResponse{
				Data: []DeezerArtist{
					{Name: "Real Artist", NbFan: 500, PictureXL: expected},
				},
			})
		default:
			_ = json.NewEncoder(w).Encode(DeezerArtistResponse{Data: []DeezerArtist{}})
		}
	})

	img, err := c.GetArtistImages(context.Background(), []string{"Missing Alias", "Real Artist"})
	require.NoError(t, err)
	assert.Equal(t, expected, img)
}
