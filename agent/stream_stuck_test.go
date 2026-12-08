package agent

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/bolgov0zero/linager/internal/protocol"
)

// A stream that carries a TCP connection is closed when its input is not taken: going on with a piece missing would corrupt it.
func TestStuckTCPStreamIsClosed(t *testing.T) {
	old := inputWait
	inputWait = 20 * time.Millisecond
	defer func() { inputWait = old }()
	for module, closed := range map[string]bool{"proxy": true, "terminal": false} {
		r := &Registry{live: map[string]*liveStream{}, nStream: map[string]int{}, streams: map[string]StreamFunc{
			module: func(ctx context.Context, _ json.RawMessage, _ *StreamIO) error { <-ctx.Done(); return nil }, // never reads
		}}
		reason := make(chan string, 1)
		ctx, cancel := context.WithCancel(context.Background())
		r.OpenStream(ctx, protocol.StreamOpen{SID: "s", Module: module}, func(typ string, p any) error {
			if typ == protocol.TypeStreamClose {
				reason <- p.(protocol.StreamClose).Reason
			}
			return nil
		})
		for range 70 { // more than the buffer of the input holds
			r.StreamInput("s", []byte("x"))
			if closed && len(reason) > 0 {
				break
			}
		}
		select {
		case got := <-reason:
			if !closed || got == "" {
				t.Fatalf("%s: closed with %q", module, got)
			}
		case <-time.After(200 * time.Millisecond):
			if closed {
				t.Fatalf("%s: the stream stayed open", module)
			}
		}
		cancel()
	}
}
