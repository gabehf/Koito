package images

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gabehf/koito/queue"
)

func album(title, artist, cover string) DeezerAlbum {
	return DeezerAlbum{Title: title, Artist: DeezerAlbumArtist{Name: artist}, CoverXL: cover}
}

// newTestDeezerClient returns a client for a fake Deezer API that answers album searches from
// results, keyed by the q parameter. Unknown queries get no results.
func newTestDeezerClient(t *testing.T, results map[string][]DeezerAlbum) *DeezerClient {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search/album" {
			http.NotFound(w, r)
			return
		}
		json.NewEncoder(w).Encode(DeezerAlbumResponse{Data: results[r.URL.Query().Get("q")]})
	}))
	t.Cleanup(srv.Close)
	c := &DeezerClient{url: srv.URL, userAgent: "koito-test", requestQueue: queue.NewRequestQueue(100, 100)}
	t.Cleanup(c.Shutdown)
	return c
}

func TestGetAlbumImages(t *testing.T) {
	other := album("Pathways", "The Birthday Massacre", "other.jpg")
	right := album("Pathways", "Meltt", "meltt.jpg")

	tests := []struct {
		name    string
		artists []string
		results map[string][]DeezerAlbum
		want    string
	}{
		{
			name:    "artist and title match",
			artists: []string{"Meltt"},
			results: map[string][]DeezerAlbum{"Meltt Pathways": {right}},
			want:    "meltt.jpg",
		},
		{
			name:    "title-only search skips other artists",
			artists: []string{"Meltt"},
			results: map[string][]DeezerAlbum{"Pathways": {other, album("Pathways", "Arise Roots", "x.jpg"), right}},
			want:    "meltt.jpg",
		},
		{
			name:    "no image rather than another artist's album",
			artists: []string{"Meltt"},
			results: map[string][]DeezerAlbum{"Meltt Pathways": {other}, "Pathways": {other}},
			want:    "",
		},
		{
			name:    "ignores accents Deezer leaves out",
			artists: []string{"Méltt"},
			results: map[string][]DeezerAlbum{"Méltt Pathways": {right}},
			want:    "meltt.jpg",
		},
		{
			name:    "keeps marks that make a different Japanese letter",
			artists: []string{"ハハ"},
			results: map[string][]DeezerAlbum{"ハハ Pathways": {album("Pathways", "パパ", "other.jpg")}},
			want:    "",
		},
		{
			name:    "matches any artist, ignoring case",
			artists: []string{"Someone Else", "meltt"},
			results: map[string][]DeezerAlbum{"meltt Pathways": {album("PATHWAYS", "Meltt", "meltt.jpg")}},
			want:    "meltt.jpg",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestDeezerClient(t, tt.results)
			got, err := c.GetAlbumImages(context.Background(), tt.artists, "Pathways")
			if got != tt.want {
				t.Errorf("GetAlbumImages() = %q, want %q", got, tt.want)
			}
			if (err != nil) != (tt.want == "") {
				t.Errorf("GetAlbumImages() error = %v, want error only when no image", err)
			}
		})
	}
}
