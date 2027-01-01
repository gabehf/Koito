package msid

import (
	"fmt"
	"sync"

	"github.com/google/uuid"
)

var (
	mu      sync.RWMutex
	byMsid  = map[uuid.UUID]int32{}
	byTrack = map[int32]uuid.UUID{}
)

// Register associates a client-facing recording MSID with a local track ID.
func Register(recordingID uuid.UUID, trackID int32) {
	if recordingID == uuid.Nil || trackID == 0 {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	byMsid[recordingID] = trackID
	byTrack[trackID] = recordingID
}

// Lookup resolves a recording MSID back to a local track ID.
func Lookup(recordingID uuid.UUID) (int32, bool) {
	if recordingID == uuid.Nil {
		return 0, false
	}
	mu.RLock()
	defer mu.RUnlock()
	trackID, ok := byMsid[recordingID]
	return trackID, ok
}

// ForTrack returns a stable recording MSID for a track and registers it for lookup.
func ForTrack(trackID int32) uuid.UUID {
	if trackID == 0 {
		return uuid.Nil
	}
	mu.Lock()
	defer mu.Unlock()
	if existing, ok := byTrack[trackID]; ok {
		return existing
	}
	id := uuid.NewSHA1(uuid.NameSpaceURL, []byte(fmt.Sprintf("kebab:track:%d", trackID)))
	byTrack[trackID] = id
	byMsid[id] = trackID
	return id
}
