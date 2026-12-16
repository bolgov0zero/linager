package server

import (
	"testing"

	"github.com/bolgov0zero/linager/internal/assist"
)

// What a connection takes of the settings of the person depends on what its viewer can do.
func TestAssistLiveSettings(t *testing.T) {
	set := assist.Settings{Colors: assist.Colors24, FPS: 15, Mbit: 4, Codec: assist.CodecVP9}
	for _, tc := range []struct {
		name string
		l    assistLive
		want assist.Settings
	}{
		{"an earlier application", assistLive{}, assist.Settings{Colors: assist.Colors24, FPS: 15, Mbit: 4, Codec: assist.CodecTiles}},
		{"a viewer of VP9", assistLive{vp9: true, ack: true}, assist.Settings{Colors: assist.Colors24, FPS: 15, Mbit: 4, Codec: assist.CodecVP9, Ack: true}},
		{"a watcher without VP9", assistLive{watch: true, ack: true}, assist.Settings{Colors: assist.Colors24, FPS: 15, Mbit: 4, Codec: assist.CodecTiles, Ack: true, ShowCursor: true, Effects: assist.EffectsOn}},
	} {
		if got := tc.l.settings(set); got != tc.want {
			t.Errorf("%s: %+v, want %+v", tc.name, got, tc.want)
		}
	}
}
