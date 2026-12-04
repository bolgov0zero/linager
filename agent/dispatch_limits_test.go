package agent

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/bolgov0zero/linager/internal/protocol"
)

// The panel lets up to 4 remote desktops and 4 operators per Assistant session through: the agent must take them.
func TestStreamLimits(t *testing.T) {
	for module, want := range map[string]int{"terminal": maxTerminals, "desktop": 4, "assistant": 16, "logs": maxOtherStreams} {
		ctx, cancel := context.WithCancel(context.Background())
		r := &Registry{streams: map[string]StreamFunc{}, live: map[string]*liveStream{}, nStream: map[string]int{}}
		r.streams[module] = func(ctx context.Context, _ json.RawMessage, _ *StreamIO) error { <-ctx.Done(); return nil }
		var busy int
		send := func(typ string, payload any) error {
			if c, ok := payload.(protocol.StreamClose); ok && c.Reason == protocol.ErrBusy {
				busy++
			}
			return nil
		}
		for i := range want + 1 {
			r.OpenStream(ctx, protocol.StreamOpen{SID: module + string(rune('a'+i)), Module: module}, send)
		}
		if busy != 1 {
			t.Errorf("%s: %d refusals after %d streams, want 1", module, busy, want+1)
		}
		cancel()
	}
}
