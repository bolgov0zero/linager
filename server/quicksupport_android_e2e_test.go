package server_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/bolgov0zero/linager/agent"
	"github.com/bolgov0zero/linager/internal/assist"
	"github.com/bolgov0zero/linager/internal/qsfile"
	"github.com/bolgov0zero/linager/server"
)

// testAPK is a zip with a signing block shaped like the one of a signed package.
func testAPK(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	if _, err := w.Create("classes.dex"); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	raw := b.Bytes()
	cd := int(binary.LittleEndian.Uint32(raw[len(raw)-6:]))
	pair := binary.LittleEndian.AppendUint64(nil, 4+3)
	pair = binary.LittleEndian.AppendUint32(pair, 0x7109871a) // the v2 signature
	pair = append(pair, "sig"...)
	block := binary.LittleEndian.AppendUint64(nil, uint64(len(pair)+24))
	block = append(block, pair...)
	block = binary.LittleEndian.AppendUint64(block, uint64(len(pair)+24))
	block = append(block, "APK Sig Block 42"...)
	out := append(append(append([]byte{}, raw[:cd]...), block...), raw[cd:]...)
	binary.LittleEndian.PutUint32(out[len(out)-6:], uint32(cd+len(block))) //nolint:gosec // tiny
	return out
}

// The phone: the package of a file carries the connection, the core talks to a stand-in for the application, and the operator
// sees the picture and presses the screen only after the person allowed it.
func TestQuickSupportAndroid(t *testing.T) {
	t.Run("control", func(t *testing.T) { quickSupportAndroid(t, "android", "Linager_QS.apk", false) })
	t.Run("screen only", func(t *testing.T) { quickSupportAndroid(t, "android-view", "Linager_QS_screen.apk", true) })
}

func quickSupportAndroid(t *testing.T, platform, name string, view bool) {
	apk := testAPK(t)
	server.SetQuickSupportAndroid(func() ([]byte, error) { return apk, nil })
	t.Cleanup(func() { server.SetQuickSupportAndroid(nil) })
	base, _ := startAccountsServer(t)
	admin := mustLogin(t, base, "admin", "a-long-test-password")
	var file struct {
		ID int64 `json:"id"`
	}
	if c := admin.do("POST", "/api/quicksupport/files", map[string]any{"label": "Phones", "address": "local"}, &file); c != 200 {
		t.Fatalf("file: %d", c)
	}
	req, _ := http.NewRequest("GET", base+"/api/quicksupport/files/"+strconv.FormatInt(file.ID, 10)+"/download?platform="+platform, nil)
	resp, err := admin.hc.Do(req)
	if err != nil || resp.StatusCode != 200 || !strings.Contains(resp.Header.Get("Content-Disposition"), name) {
		t.Fatalf("download: %v %v", err, resp)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	path := filepath.Join(t.TempDir(), "qs.apk")
	if err := os.WriteFile(path, body, 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := qsfile.ReadAPK(path)
	if err != nil {
		t.Fatalf("the downloaded package: %v", err)
	}
	_, port, _ := net.SplitHostPort(cfg.Server)
	cfg.Server = net.JoinHostPort("127.0.0.1", port)

	// the application: pipes to the core, a screen of 128x64 and a person who allows
	appOut, coreIn := io.Pipe()
	coreOut, appIn := io.Pipe()
	inputs := make(chan assist.Input, 16)
	asked := make(chan string, 4)
	send := func(typ byte, data []byte) { _ = assist.WriteFrame(coreIn, typ, data) }
	picture := binary.BigEndian.AppendUint32(binary.BigEndian.AppendUint32(nil, 128), 64)
	picture = append(picture, bytes.Repeat([]byte{200, 10, 10, 255}, 128*64)...)
	go func() {
		first := true
		for {
			f, err := assist.ReadFrame(coreOut)
			if err != nil {
				return
			}
			switch f.Type {
			case agent.BridgeAsk:
				var q struct{ Name string }
				_ = json.Unmarshal(f.Data, &q)
				asked <- q.Name
				go send(agent.BridgeAnswer, []byte(`{"allow":true}`))
			case agent.BridgeGrab:
				typ, data := agent.BridgeSame, []byte(nil)
				if first {
					typ, data, first = agent.BridgeFrame, picture, false
				}
				go send(typ, data)
			case agent.BridgeInput:
				var in assist.Input
				_ = json.Unmarshal(f.Data, &in)
				inputs <- in
			}
		}
	}()
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	ran := make(chan error, 1)
	go func() {
		ran <- agent.RunQSBridge(ctx, appOut, appIn, agent.BridgeOptions{Config: cfg, Version: "1.2.3", Host: "Pixel 8", OS: "Android 16", ViewOnly: view})
	}()
	waitFor(t, "the phone in the list", func() bool { return len(qsList(admin)) == 1 })
	phone := qsList(admin)[0]
	if phone.Name != "Pixel 8" || phone.FilesTerminal {
		t.Fatalf("the phone: %+v", phone)
	}
	var detail struct {
		Modules []string `json:"modules"`
		OS      string   `json:"os"`
	}
	if c := admin.do("GET", "/api/servers/"+phone.ID, nil, &detail); c != 200 || !slices.Equal(detail.Modules, []string{"assistant"}) || detail.OS != "Android 16" {
		t.Fatalf("detail: %d %+v", c, detail)
	}

	ws, seen := openQS(t, admin, phone.ID)
	defer func() { _ = ws.CloseNow() }()
	if len(asked) != 1 || !slices.Contains(seen, assist.ConsentGranted) {
		t.Fatalf("asked %d times, saw %v", len(asked), seen)
	}
	rctx, done := context.WithTimeout(ctx, 10*time.Second)
	defer done()
	var hello assist.Hello
	tiles := false
	for !tiles || hello.Width == 0 {
		_, b, err := ws.Read(rctx)
		if err != nil {
			t.Fatalf("no picture: %v", err)
		}
		switch b[0] {
		case assist.TypeHello:
			_ = json.Unmarshal(b[1:], &hello)
		case assist.TypeTiles:
			tiles = true
		}
	}
	if hello.Platform != "android" || hello.Pointer != view || hello.Width != 128 || hello.Height != 64 {
		t.Fatalf("hello: %+v", hello)
	}
	if err := ws.Write(rctx, websocket.MessageBinary, append([]byte{assist.TypeInput}, `{"t":"b","b":0,"d":true,"x":5,"y":6}`...)); err != nil {
		t.Fatal(err)
	}
	select {
	case in := <-inputs:
		if in.T != assist.InBtn || !in.Down || in.X != 5 || in.Y != 6 {
			t.Fatalf("input: %+v", in)
		}
	case <-rctx.Done():
		t.Fatal("the press did not reach the phone")
	}
	// a phone has no processes to ask about, even while the Assistant is open
	if c := admin.do("GET", "/api/servers/"+phone.ID+"/processes", nil, nil); c != 404 {
		t.Errorf("processes of a phone: %d", c)
	}
	// the application closes the input: the phone leaves the list
	_ = coreIn.Close()
	select {
	case err := <-ran:
		if err != nil {
			t.Errorf("the core ended with %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the core did not end")
	}
	waitFor(t, "the phone gone", func() bool { return len(qsList(admin)) == 0 })
}
