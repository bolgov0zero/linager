package agent

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testTID = "abcdefgh12345678"

func TestRegisterTerm(t *testing.T) {
	dir := t.TempDir()
	where := func() (termPlace, error) { return termPlace{Dir: dir, User: "anna"}, nil }
	forget := registerTerm(testTID, where)
	if p, err := termPlaceOf(testTID); err != nil || p.Dir != dir || p.User != "anna" {
		t.Fatalf("%+v %v", p, err)
	}
	// a second terminal with the same mark does not take the first one's place, and its end does not forget the first
	registerTerm(testTID, func() (termPlace, error) { return termPlace{Dir: "/elsewhere"}, nil })()
	if p, _ := termPlaceOf(testTID); p.Dir != dir {
		t.Errorf("the mark was taken over: %q", p.Dir)
	}
	forget()
	if _, err := termPlaceOf(testTID); err == nil {
		t.Error("a closed terminal is found")
	}
	// a short or odd mark is never registered
	for _, bad := range []string{"", "short", "has space 123456789", strings.Repeat("a", 65)} {
		registerTerm(bad, where)()
		if _, err := termPlaceOf(bad); err == nil {
			t.Errorf("%q is registered", bad)
		}
	}
}

func TestTermPlaceOfFolderGone(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "gone")
	defer registerTerm(testTID, func() (termPlace, error) { return termPlace{Dir: dir}, nil })()
	if _, err := termPlaceOf(testTID); err == nil {
		t.Error("a folder that does not exist is a place")
	}
	got, err := termDropDirCmd(context.Background(), json.RawMessage(`{"tid":"`+testTID+`"}`), false)
	if err != nil || got.(map[string]any)["ok"] != false || got.(map[string]any)["reason"] != "nofolder" {
		t.Errorf("%v %v", got, err)
	}
}

func TestTermDropDirCmd(t *testing.T) {
	got, _ := termDropDirCmd(context.Background(), json.RawMessage(`{"tid":"`+testTID+`"}`), false)
	if m := got.(map[string]any); m["ok"] != false || m["reason"] != "closed" {
		t.Errorf("a closed terminal: %v", m)
	}
	dir := t.TempDir()
	defer registerTerm(testTID, func() (termPlace, error) { return termPlace{Dir: dir, User: "anna"}, nil })()
	got, _ = termDropDirCmd(context.Background(), json.RawMessage(`{"tid":"`+testTID+`"}`), false)
	if m := got.(map[string]any); m["ok"] != true || m["path"] != dir || m["user"] != "anna" {
		t.Errorf("an open terminal: %v", m)
	}
}

func TestTermDropStream(t *testing.T) {
	dir := t.TempDir()
	defer registerTerm(testTID, func() (termPlace, error) { return termPlace{Dir: dir, User: "anna"}, nil })()
	run := func(params map[string]any, chunks ...[]byte) (dropResult, error) {
		params["tid"] = testTID
		raw, _ := json.Marshal(params)
		in := make(chan []byte, len(chunks)+1)
		for _, c := range chunks {
			in <- c
		}
		in <- []byte{}
		var out []byte
		err := termDropStream(context.Background(), raw, &StreamIO{In: in, Out: func(b []byte) error { out = append(out, b...); return nil }})
		var res dropResult
		if err == nil {
			err = json.Unmarshal(out, &res)
		}
		return res, err
	}
	res, err := run(map[string]any{"path": "a.txt"}, []byte("hel"), []byte("lo"))
	if err != nil || res.Name != "a.txt" || res.Bytes != 5 || res.User != "anna" || res.Renamed || res.Path != filepath.Join(dir, "a.txt") {
		t.Fatalf("first: %+v %v", res, err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "a.txt")); string(b) != "hello" { //nolint:gosec // a file of the test
		t.Errorf("content %q", b)
	}
	// the same name again: the first file stays, the second gets a number
	res, err = run(map[string]any{"path": "a.txt"}, []byte("again"))
	if err != nil || res.Name != "a (1).txt" || !res.Renamed {
		t.Fatalf("second: %+v %v", res, err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "a.txt")); string(b) != "hello" { //nolint:gosec // a file of the test
		t.Errorf("the first file was changed: %q", b)
	}
	// a folder goes whole, with its files, into one folder of the batch
	if _, err = run(map[string]any{"path": "pics", "dir": true, "batch": "batch-0001"}); err != nil {
		t.Fatal(err)
	}
	if _, err = run(map[string]any{"path": "pics/sub/b.bin", "batch": "batch-0001"}, []byte("bb")); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "pics", "sub", "b.bin")); err != nil || string(b) != "bb" { //nolint:gosec // a file of the test
		t.Errorf("file of the folder: %q %v", b, err)
	}
	// what leaves the folder, or has no terminal, is refused
	for _, p := range []map[string]any{{"path": "../x"}, {"path": "/etc/x"}, {"path": "a//b"}, {"path": ""}} {
		if _, err := run(p, []byte("x")); err == nil {
			t.Errorf("%v is accepted", p)
		}
	}
	raw, _ := json.Marshal(map[string]any{"tid": "nosuchterminal0001", "path": "x"})
	if err := termDropStream(context.Background(), raw, &StreamIO{In: make(chan []byte), Out: func([]byte) error { return nil }}); err == nil {
		t.Error("a drop on a closed terminal ends well")
	}
	if ents, _ := os.ReadDir(dir); len(ents) != 3 { // a.txt, a (1).txt, pics
		t.Errorf("the folder has %d entries", len(ents))
	}
}
