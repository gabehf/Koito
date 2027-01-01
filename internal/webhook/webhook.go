// Package webhook sends Kebab events to a configured HTTP endpoint.
package webhook

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/gabehf/koito/internal/cfg"
	"github.com/gabehf/koito/internal/logger"
)

const (
	EventNowPlaying = "now_playing"
	EventListen     = "listen"
)

// Track is the canonical metadata included in every webhook event.
type Track struct {
	ID            int32    `json:"id,omitempty"`
	Title         string   `json:"title"`
	Artist        string   `json:"artist,omitempty"`
	Artists       []string `json:"artists,omitempty"`
	Release       string   `json:"release,omitempty"`
	Duration      int32    `json:"duration,omitempty"`
	RecordingMbid string   `json:"recording_mbid,omitempty"`
	ReleaseMbid   string   `json:"release_mbid,omitempty"`
	ArtistMbids   []string `json:"artist_mbids,omitempty"`
}

// Event is the JSON body POSTed to KEBAB_WEBHOOK_URL.
type Event struct {
	Event            string `json:"event"`
	Timestamp        string `json:"timestamp"`
	UserID           int32  `json:"user_id,omitempty"`
	User             string `json:"user,omitempty"`
	ListenType       string `json:"listen_type,omitempty"`
	ListenedAt       *int64 `json:"listened_at,omitempty"`
	StartedAt        *int64 `json:"started_at,omitempty"`
	StartedPlayingAt string `json:"startedPlayingAt,omitempty"`
	Client           string `json:"client,omitempty"`
	Track            Track  `json:"track"`
}

// Publish sends the event asynchronously. Errors are logged and never block
// or fail the listen submission that triggered them.
func Publish(event Event) {
	url := cfg.WebhookUrl()
	if url == "" {
		return
	}
	if event.Timestamp == "" {
		event.Timestamp = time.Now().UTC().Format(time.RFC3339)
	}

	go func() {
		l := logger.Get()
		body, err := json.Marshal(event)
		if err != nil {
			l.Error().Err(err).Msg("Webhook: Failed to marshal event")
			return
		}

		req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
		if err != nil {
			l.Error().Err(err).Msg("Webhook: Failed to build request")
			return
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", cfg.UserAgent())
		req.Header.Set("X-Kebab-Event", event.Event)
		if secret := cfg.WebhookSecret(); secret != "" {
			mac := hmac.New(sha256.New, []byte(secret))
			mac.Write(body)
			req.Header.Set("X-Kebab-Signature", "sha256="+hex.EncodeToString(mac.Sum(nil)))
		}

		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			l.Warn().Err(err).Str("event", event.Event).Msg("Webhook: Request failed")
			return
		}
		defer resp.Body.Close()
		_, _ = io.Copy(io.Discard, resp.Body)
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			l.Warn().Int("status", resp.StatusCode).Str("event", event.Event).Msg("Webhook: Non-2XX response")
			return
		}
		l.Debug().Int("status", resp.StatusCode).Str("event", event.Event).Msg("Webhook: Delivered")
	}()
}
