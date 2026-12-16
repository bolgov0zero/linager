package agent

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/bolgov0zero/linager/internal/assist"
	"github.com/bolgov0zero/linager/internal/vp9"
)

// With confirmations on, the helper numbers its pictures and stops while the viewer does not confirm them.
func TestAssistLoopWaitsForTheViewer(t *testing.T) {
	a, _, _ := startLoop(t)
	readUntil(t, a, assist.TypeHello)
	set := assist.DefaultSettings()
	set.Ack, set.FPS = true, 30
	if err := assist.WriteJSON(a, assist.TypeSettings, set); err != nil {
		t.Fatal(err)
	}
	var mark assist.Mark
	if err := json.Unmarshal(readUntil(t, a, assist.TypeMark).Data, &mark); err != nil || mark.Seq == 0 {
		t.Fatalf("mark: %+v %v", mark, err)
	}
	for start := time.Now(); time.Since(start) < 1500*time.Millisecond; { // nothing is confirmed
		f := readUntil(t, a, assist.TypeStats)
		var st assist.Stats
		if json.Unmarshal(f.Data, &st) != nil || st.Codec != assist.CodecTiles {
			t.Fatalf("stats: %s", f.Data)
		}
	}
	var held assist.Stats
	if err := json.Unmarshal(readUntil(t, a, assist.TypeStats).Data, &held); err != nil || held.FPS != 0 {
		t.Fatalf("no pictures while the viewer is silent: %+v %v", held, err)
	}
	if err := assist.WriteJSON(a, assist.TypeAck, assist.Ack{Seq: 1 << 30, Key: true}); err != nil {
		t.Fatal(err)
	}
	readUntil(t, a, assist.TypeTiles) // confirmed, and a whole picture was asked for
}

// The video stream starts with a key frame and another one comes when the viewer asks for it.
func TestAssistLoopSendsVideo(t *testing.T) {
	if !vp9.Available() {
		t.Skip("built without the tag vp9")
	}
	a, _, _ := startLoop(t)
	var hello assist.Hello
	if err := json.Unmarshal(readUntil(t, a, assist.TypeHello).Data, &hello); err != nil || !hello.VP9 {
		t.Fatalf("hello: %+v %v", hello, err)
	}
	set := assist.DefaultSettings()
	set.Codec, set.Ack = assist.CodecVP9, true
	if err := assist.WriteJSON(a, assist.TypeSettings, set); err != nil {
		t.Fatal(err)
	}
	next := func() (bool, int, int) {
		w, h, key, data, err := assist.UnpackVideo(readUntil(t, a, assist.TypeVideo).Data)
		if err != nil || len(data) == 0 || data[0]>>6 != 2 { // the marker of a VP9 frame
			t.Fatalf("video frame: %v", err)
		}
		var mark assist.Mark
		if err := json.Unmarshal(readUntil(t, a, assist.TypeMark).Data, &mark); err != nil {
			t.Fatal(err)
		}
		if err := assist.WriteJSON(a, assist.TypeAck, assist.Ack{Seq: mark.Seq}); err != nil {
			t.Fatal(err)
		}
		return key, w, h
	}
	if key, w, h := next(); !key || w != 960 || h != 600 {
		t.Fatalf("the first frame: %v %dx%d", key, w, h)
	}
	if key, _, _ := next(); key {
		t.Fatal("the frames that follow lean on it")
	}
	if err := assist.WriteJSON(a, assist.TypeAck, assist.Ack{Key: true}); err != nil {
		t.Fatal(err)
	}
	if err := assist.WriteJSON(a, assist.TypeInput, assist.Input{T: assist.InMove, X: 100, Y: 100}); err != nil {
		t.Fatal(err)
	}
	for i := 0; ; i++ {
		if key, _, _ := next(); key {
			break
		}
		if i > 20 {
			t.Fatal("no key frame after it was asked for")
		}
	}
}

// The effects of the computer are switched off when the settings ask for it and come back when the Assistant ends.
func TestAssistLoopQuietsTheComputer(t *testing.T) {
	a, host, done := startLoop(t)
	var hello assist.Hello
	if err := json.Unmarshal(readUntil(t, a, assist.TypeHello).Data, &hello); err != nil || !hello.Effects {
		t.Fatalf("hello: %+v %v", hello, err)
	}
	quiet := func() bool {
		host.mu.Lock()
		defer host.mu.Unlock()
		return host.quiet
	}
	set := assist.DefaultSettings()
	set.Effects = assist.EffectsOff
	if err := assist.WriteJSON(a, assist.TypeSettings, set); err != nil {
		t.Fatal(err)
	}
	readUntil(t, a, assist.TypeStats)
	waitFor(t, "the effects switched off", quiet)
	if err := assist.WriteJSON(a, assist.TypeEnd, assist.End{Reason: "bye"}); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("loop: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the loop did not stop")
	}
	if quiet() {
		t.Fatal("what was switched off stays off")
	}
}

// The shape of the pointer comes on its own, and the picture follows the size of the window while the mouse stays in screen pixels.
func TestAssistLoopCursorAndView(t *testing.T) {
	a, host, _ := startLoop(t)
	readUntil(t, a, assist.TypeHello)
	move := func(x, y int) assist.Cursor {
		if err := assist.WriteJSON(a, assist.TypeInput, assist.Input{T: assist.InMove, X: x, Y: y}); err != nil {
			t.Fatal(err)
		}
		var shape assist.Cursor
		if err := json.Unmarshal(readUntil(t, a, assist.TypeCursor).Data, &shape); err != nil {
			t.Fatal(err)
		}
		return shape
	}
	var first assist.Cursor
	if err := json.Unmarshal(readUntil(t, a, assist.TypeCursor).Data, &first); err != nil || len(first.PNG) == 0 || first.W != 16 {
		t.Fatalf("the shape comes at once: %+v %v", first.W, err)
	}
	if shape := move(10, 10); !shape.Default {
		t.Fatalf("outside the window the ordinary pointer: %+v", shape.W)
	}
	if shape := move(300, 200); shape.Default || shape.X != 7 {
		t.Fatalf("over the window: %+v", shape.W)
	}
	if err := assist.WriteJSON(a, assist.TypeView, assist.View{W: 480, H: 300}); err != nil {
		t.Fatal(err)
	}
	var hello assist.Hello
	for hello.PictureW == 0 {
		if err := json.Unmarshal(readUntil(t, a, assist.TypeHello).Data, &hello); err != nil {
			t.Fatal(err)
		}
	}
	if hello.Width != 960 || hello.Height != 600 || hello.PictureW != 480 || hello.PictureH != 300 {
		t.Fatalf("hello: %+v", hello)
	}
	tiles, err := assist.UnpackTiles(readUntil(t, a, assist.TypeTiles).Data)
	if err != nil {
		t.Fatal(err)
	}
	for _, tl := range tiles {
		if tl.X+tl.W > 480 || tl.Y+tl.H > 300 {
			t.Fatalf("a tile outside the picture: %+v", tl.X)
		}
	}
	_ = assist.WriteJSON(a, assist.TypeInput, assist.Input{T: assist.InMove, X: 900, Y: 500})
	waitFor(t, "the pointer in screen pixels", func() bool { x, y, _, _ := host.state(); return x == 900 && y == 500 })
}
