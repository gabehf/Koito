// Package live pushes real-time playback events to connected WebSocket clients.
package live

import (
	"encoding/json"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gabehf/koito/internal/memkv"
	"github.com/gabehf/koito/internal/models"
	"github.com/gorilla/websocket"
)

const (
	HeartbeatIntervalMs  = 30000
	nowPlayingDefaultTTL = 10 * time.Minute
)

type message struct {
	Op int    `json:"op"`
	T  string `json:"t,omitempty"`
	D  any    `json:"d,omitempty"`
}

type client struct {
	conn *websocket.Conn
	send chan []byte
}

type hub struct {
	mu      sync.Mutex
	clients map[*client]struct{}
	timers  map[int32]*time.Timer
}

var global = &hub{
	clients: make(map[*client]struct{}),
	timers:  make(map[int32]*time.Timer),
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

func encodeMessage(op int, event string, data any) []byte {
	b, _ := json.Marshal(message{Op: op, T: event, D: data})
	return b
}

func (h *hub) broadcast(event string, data any) {
	msg := encodeMessage(0, event, data)
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients {
		select {
		case c.send <- msg:
		default:
		}
	}
}

func (h *hub) add(c *client) {
	h.mu.Lock()
	h.clients[c] = struct{}{}
	h.mu.Unlock()
}

func (h *hub) remove(c *client) {
	h.mu.Lock()
	delete(h.clients, c)
	h.mu.Unlock()
	close(c.send)
}

func (c *client) writePump() {
	for msg := range c.send {
		_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
		if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
			_ = c.conn.Close()
			return
		}
	}
}

// Handler upgrades connections and emulates a small Lanyard-style protocol:
// server sends op 1 hello, op 0 INIT_STATE / PRESENCE_UPDATE; client op 3 heartbeats are ignored.
func Handler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		c := &client{conn: conn, send: make(chan []byte, 32)}
		global.add(c)
		go c.writePump()

		hello := encodeMessage(1, "", map[string]any{"heartbeat_interval": HeartbeatIntervalMs})
		initState := encodeMessage(0, "INIT_STATE", map[string]any{"type": "init"})
		c.send <- hello
		c.send <- initState

		go func() {
			defer func() {
				global.remove(c)
				_ = conn.Close()
			}()
			conn.SetReadLimit(512)
			for {
				if _, _, err := conn.ReadMessage(); err != nil {
					return
				}
			}
		}()
	}
}

func PublishNowPlaying(userID, trackID int32, started time.Time) {
	global.broadcast("PRESENCE_UPDATE", map[string]any{
		"type":             "now_playing",
		"user_id":          userID,
		"track_id":         trackID,
		"started_at":       started.Unix(),
		"startedPlayingAt": started.UTC().Format(time.RFC3339),
	})
}

func PublishListen(userID, trackID int32, listened time.Time) {
	global.broadcast("PRESENCE_UPDATE", map[string]any{
		"type":        "listen",
		"user_id":     userID,
		"track_id":    trackID,
		"listened_at": listened.Unix(),
	})
}

// ScheduleNowPlayingStop emits now_playing_stopped when the track's duration
// expires unless a newer playing_now replaced it first.
func ScheduleNowPlayingStop(userID, trackID int32, started time.Time, durationSeconds int32) {
	ttl := nowPlayingDefaultTTL
	if durationSeconds > 0 {
		ttl = time.Duration(durationSeconds) * time.Second
	}
	delay := ttl + 50*time.Millisecond

	global.mu.Lock()
	if timer, ok := global.timers[userID]; ok {
		timer.Stop()
	}
	global.timers[userID] = time.AfterFunc(delay, func() {
		key := strconv.Itoa(int(userID))
		if v, ok := memkv.Store.Get(key); ok {
			current, ok := v.(models.NowPlayingData)
			if !ok || current.TrackID != trackID || !current.StartTime.Equal(started) {
				return
			}
			memkv.Store.Delete(key)
		}
		global.broadcast("PRESENCE_UPDATE", map[string]any{
			"type":     "now_playing_stopped",
			"user_id":  userID,
			"track_id": trackID,
		})
	})
	global.mu.Unlock()
}
