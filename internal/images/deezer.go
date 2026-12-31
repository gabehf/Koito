package images

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"unicode"

	"github.com/gabehf/koito/internal/cfg"
	"github.com/gabehf/koito/internal/logger"
	"github.com/gabehf/koito/internal/utils"
	"github.com/gabehf/koito/queue"
	"golang.org/x/text/unicode/norm"
)

type DeezerClient struct {
	url          string
	userAgent    string
	requestQueue *queue.RequestQueue
}

type DeezerAlbumResponse struct {
	Data []DeezerAlbum `json:"data"`
}
type DeezerAlbum struct {
	Title    string `json:"title"`
	CoverXL  string `json:"cover_xl"`
	CoverSm  string `json:"cover_small"`
	CoverMd  string `json:"cover_medium"`
	CoverBig string `json:"cover_big"`
}
type DeezerArtistResponse struct {
	Data []DeezerArtist `json:"data"`
}
type DeezerArtist struct {
	Name       string `json:"name"`
	NbFan      int    `json:"nb_fan"`
	PictureXL  string `json:"picture_xl"`
	PictureSm  string `json:"picture_small"`
	PictureMd  string `json:"picture_medium"`
	PictureBig string `json:"picture_big"`
}

const (
	deezerBaseUrl       = "https://api.deezer.com"
	albumImageEndpoint  = "/search/album?q=%s"
	artistImageEndpoint = "/search/artist?q=%s"
)

func NewDeezerClient() *DeezerClient {
	ret := new(DeezerClient)
	ret.url = deezerBaseUrl
	ret.userAgent = cfg.UserAgent()
	ret.requestQueue = queue.NewRequestQueue(5, 5)
	return ret
}

func (c *DeezerClient) Shutdown() {
	c.requestQueue.Shutdown()
}

func (c *DeezerClient) queue(ctx context.Context, req *http.Request) ([]byte, error) {
	l := logger.FromContext(ctx)
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")

	resultChan := c.requestQueue.Enqueue(func(client *http.Client, done chan<- queue.RequestResult) {
		resp, err := client.Do(req)
		if err != nil {
			l.Debug().Err(err).Str("url", req.RequestURI).Msg("Failed to contact ImageSrc")
			done <- queue.RequestResult{Err: err}
			return
		} else if resp.StatusCode >= 300 || resp.StatusCode < 200 {
			err = fmt.Errorf("received non-ok status from Deezer: %s", resp.Status)
			done <- queue.RequestResult{Body: nil, Err: err}
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		done <- queue.RequestResult{Body: body, Err: err}
	})

	result := <-resultChan
	return result.Body, result.Err
}

func (c *DeezerClient) getEntity(ctx context.Context, endpoint string, result any) error {
	l := logger.FromContext(ctx)
	baseURL := c.url
	if baseURL == "" {
		baseURL = deezerBaseUrl
	}
	url := baseURL + endpoint
	l.Debug().Msgf("Sending request to ImageSrc: GET %s", url)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return fmt.Errorf("getEntity: %w", err)
	}
	l.Debug().Msg("Adding ImageSrc request to queue")
	body, err := c.queue(ctx, req)
	if err != nil {
		l.Err(err).Msg("Deezer request failed")
		return fmt.Errorf("getEntity: %w", err)
	}

	err = json.Unmarshal(body, result)
	if err != nil {
		l.Err(err).Msg("Failed to unmarshal Deezer response")
		return fmt.Errorf("getEntity: %w", err)
	}

	return nil
}

// isDeezerPlaceholderImage reports whether u is empty or points to one of
// Deezer's known default placeholder images for missing artist photos.
func isDeezerPlaceholderImage(u string) bool {
	trimmed := strings.TrimSpace(u)
	if trimmed == "" {
		return true
	}
	if strings.Contains(trimmed, "/artist//") || strings.Contains(trimmed, "/cover//") {
		return true
	}
	// MD5 of empty string used by Deezer when an artist has no uploaded photo
	return strings.Contains(trimmed, "/d41d8cd98f00b204e9800998ecf8427e/")
}

func normalizeArtistName(s string) string {
	s = norm.NFD.String(strings.ToLower(strings.TrimSpace(s)))
	return strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return r
	}, s)
}

func splitLeadArtist(s string) string {
	lower := strings.ToLower(s)
	bestIdx := -1
	for _, sep := range []string{" & ", " feat. ", " ft. ", ", "} {
		if idx := strings.Index(lower, sep); idx > 0 && (bestIdx == -1 || idx < bestIdx) {
			bestIdx = idx
		}
	}
	if bestIdx > 0 {
		return strings.TrimSpace(s[:bestIdx])
	}
	return ""
}

func (c *DeezerClient) findBestArtistImage(ctx context.Context, query string) (string, error) {
	l := logger.FromContext(ctx)
	resp := new(DeezerArtistResponse)
	err := c.getEntity(ctx, fmt.Sprintf(artistImageEndpoint, url.QueryEscape(query)), resp)
	if err != nil {
		return "", err
	}
	if len(resp.Data) == 0 {
		return "", nil
	}

	qTrim := strings.TrimSpace(query)
	qNorm := normalizeArtistName(qTrim)
	bestImg := ""
	bestFans := -1
	for _, v := range resp.Data {
		if isDeezerPlaceholderImage(v.PictureXL) {
			continue
		}
		vTrim := strings.TrimSpace(v.Name)
		if strings.EqualFold(vTrim, qTrim) || (qNorm != "" && normalizeArtistName(vTrim) == qNorm) {
			if v.NbFan > bestFans {
				bestFans = v.NbFan
				bestImg = v.PictureXL
			}
		}
	}
	if bestImg != "" {
		l.Debug().Msgf("Found artist image for %s (fans=%d): %v", query, bestFans, bestImg)
	}
	return bestImg, nil
}

// GetArtistImages returns the best matching non-placeholder artist photo URL from Deezer.
// It trims artist names (some Deezer entries contain trailing spaces), filters out Deezer's
// blank placeholder URLs, prefers the matching artist with the highest fan count, and falls
// back to diacritic-folded names and lead artists on collaboration strings.
func (c *DeezerClient) GetArtistImages(ctx context.Context, aliases []string) (string, error) {
	aliasesUniq := utils.UniqueIgnoringCase(aliases)
	aliasesAscii := utils.RemoveNonAscii(aliasesUniq)
	rest := utils.RemoveInBoth(aliasesUniq, aliasesAscii)

	seen := make(map[string]struct{})
	var queries []string
	addQuery := func(q string) {
		q = strings.TrimSpace(q)
		if q == "" {
			return
		}
		key := strings.ToLower(q)
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		queries = append(queries, q)
	}

	// Deezer very often uses romanized names for foreign artists, so check those first
	for _, a := range aliasesAscii {
		addQuery(a)
	}
	for _, a := range rest {
		addQuery(a)
	}
	for _, a := range aliasesUniq {
		if folded := normalizeArtistName(a); folded != "" && !strings.EqualFold(folded, strings.TrimSpace(a)) {
			addQuery(folded)
		}
		if lead := splitLeadArtist(a); lead != "" {
			addQuery(lead)
		}
	}

	for _, q := range queries {
		img, err := c.findBestArtistImage(ctx, q)
		if err != nil {
			return "", fmt.Errorf("GetArtistImages: %w", err)
		}
		if img != "" {
			return img, nil
		}
	}
	return "", errors.New("GetArtistImages: artist image not found")
}

func (c *DeezerClient) GetAlbumImages(ctx context.Context, artists []string, album string) (string, error) {
	l := logger.FromContext(ctx)
	resp := new(DeezerAlbumResponse)
	l.Debug().Msgf("Finding album image for %s from artist(s) %v", album, artists)
	// try to find artist + album match for all artists
	for _, alias := range artists {
		err := c.getEntity(ctx, fmt.Sprintf(albumImageEndpoint, url.QueryEscape(fmt.Sprintf("artist:\"%s\"album:\"%s\"", alias, album))), resp)
		if err != nil {
			return "", fmt.Errorf("GetAlbumImages: %w", err)
		}
		if len(resp.Data) > 0 {
			for _, v := range resp.Data {
				if strings.EqualFold(v.Title, album) {
					img := v.CoverXL
					l.Debug().Msgf("Found album images for %s: %v", album, img)
					return img, nil
				}
			}
		}
	}

	// if none are found, try to find an album just by album title
	err := c.getEntity(ctx, fmt.Sprintf(albumImageEndpoint, url.QueryEscape(fmt.Sprintf("%s", album))), resp)
	if err != nil {
		return "", fmt.Errorf("GetAlbumImages: %w", err)
	}
	for _, v := range resp.Data {
		if strings.EqualFold(v.Title, album) {
			img := v.CoverXL
			l.Debug().Msgf("Found album images for %s: %v", album, img)
			return img, nil
		}
	}

	return "", errors.New("GetAlbumImages: album image not found")
}
