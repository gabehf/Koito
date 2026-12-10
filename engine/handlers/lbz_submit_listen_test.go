package handlers

import "testing"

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
