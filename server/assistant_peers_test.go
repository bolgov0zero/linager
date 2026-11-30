package server

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/bolgov0zero/linager/internal/assist"
)

func TestAssistantPlacesInASession(t *testing.T) {
	a := &Admin{}
	one := a.assistJoin("srv", "console", "anna", 2)
	two := a.assistJoin("srv", "console", "boris", 2)
	if one == nil || two == nil {
		t.Fatal("two places were asked for two")
	}
	if a.assistJoin("srv", "console", "clara", 2) != nil {
		t.Fatal("the third one must be refused")
	}
	// the other session of the same computer and the same session of another computer have places of their own
	if a.assistJoin("srv", "2", "clara", 1) == nil || a.assistJoin("other", "console", "clara", 1) == nil {
		t.Fatal("places are per computer and session")
	}
	if got := a.assistOthers("srv", "console", one); !slices.Equal(got, []string{"boris"}) {
		t.Fatalf("others of anna: %v", got)
	}
	// both were told about the arrival of the second one
	select {
	case <-one.nudge:
	default:
		t.Fatal("the first one must be nudged")
	}
	<-two.nudge // its own arrival
	a.assistLeave("srv", "console", two)
	select {
	case <-one.nudge:
	default:
		t.Fatal("the first one must be nudged when the second leaves")
	}
	if got := a.assistOthers("srv", "console", one); len(got) != 0 {
		t.Fatalf("alone again: %v", got)
	}
	if a.assistJoin("srv", "console", "clara", 2) == nil {
		t.Fatal("the place is free again")
	}
	a.assistLeave("srv", "console", one)
	a.assistLeave("srv", "console", one) // twice does no harm
}

func TestAssistantOperatorsRange(t *testing.T) {
	if err := assist.DefaultSettings().Validate(); err != nil {
		t.Fatalf("the default settings: %v", err)
	}
	for n, ok := range map[int]bool{-1: false, 0: false, 1: true, 4: true, 5: false} {
		if assist.ValidOperators(n) != ok {
			t.Errorf("operators %d: want %v", n, ok)
		}
	}
}

func TestWatchRefusesWhatActsOnTheComputer(t *testing.T) {
	for _, typ := range []byte{assist.TypeInput, assist.TypeClipSet, assist.TypeClipGet, assist.TypeType} {
		if !watchRefuses(typ) {
			t.Errorf("a watcher may not send frame type %d", typ)
		}
	}
	for _, typ := range []byte{assist.TypeMonitor, assist.TypePause} {
		if watchRefuses(typ) {
			t.Errorf("a watcher may choose the display and pause the picture (type %d)", typ)
		}
	}
	if !watchSettings(assist.DefaultSettings()).ShowCursor {
		t.Error("a watcher always sees the pointer of the computer")
	}
}

// The notice on the computer names the people in the session whose account asks for one, in the order they came; a person who only
// watches is marked, and an empty list takes the notice away.
func TestAssistNoticeNamesTheNotifiedOnly(t *testing.T) {
	a := &Admin{}
	if got := a.assistNotice("srv", "console"); got.Operators == nil || len(got.Operators) != 0 {
		t.Fatalf("nobody: %+v", got)
	}
	quiet := a.assistJoin("srv", "console", "quiet", 4, withNotice("Quiet Person", false, false))
	if got := a.assistNotice("srv", "console"); len(got.Operators) != 0 {
		t.Fatalf("an account without the option is not named: %+v", got)
	}
	anna := a.assistJoin("srv", "console", "anna", 4, withNotice("Anna Petrova", true, false))
	boris := a.assistJoin("srv", "console", "boris", 4, withNotice("", true, true))
	got := a.assistNotice("srv", "console")
	if len(got.Operators) != 2 || got.Operators[0] != (assist.NoticeOp{Name: "Anna Petrova"}) || got.Operators[1] != (assist.NoticeOp{Name: "boris", Watch: true}) {
		t.Fatalf("named: %+v", got)
	}
	if other := a.assistNotice("srv", "2"); len(other.Operators) != 0 {
		t.Fatalf("another session: %+v", other)
	}
	a.assistLeave("srv", "console", anna)
	a.assistLeave("srv", "console", boris)
	if got := a.assistNotice("srv", "console"); len(got.Operators) != 0 {
		t.Fatalf("the notified left: %+v", got)
	}
	a.assistLeave("srv", "console", quiet)
}

func TestParseNoticeIsBounded(t *testing.T) {
	n, err := assist.ParseNotice([]byte(`{"operators":[{"name":"a"},{"name":"b","watch":true}]}`))
	if err != nil || len(n.Operators) != 2 || !n.Operators[1].Watch {
		t.Fatalf("%+v %v", n, err)
	}
	many := `{"operators":[` + strings.Repeat(`{"name":"x"},`, 20) + `{"name":"y"}]}`
	if n, err := assist.ParseNotice([]byte(many)); err != nil || len(n.Operators) != assist.MaxNoticeOps {
		t.Fatalf("a long list is cut: %d %v", len(n.Operators), err)
	}
	long, _ := assist.ParseNotice([]byte(`{"operators":[{"name":"` + strings.Repeat("я", 200) + `"}]}`))
	if got := len([]rune(long.Operators[0].Name)); got != assist.MaxNoticeName {
		t.Fatalf("a long name is cut: %d", got)
	}
	if _, err := assist.ParseNotice([]byte(strings.Repeat(" ", 5000))); err == nil {
		t.Fatal("a payload over the limit is refused")
	}
}

// The panel follows the batches of files of a window: it carries only what was announced, drops what nobody asked for, and tells the
// audit log when a batch is whole.
func TestAssistFilesFollowsTheBatches(t *testing.T) {
	f := &assistFiles{}
	begin := func(id string, items ...assist.FileItem) []byte {
		b, _ := json.Marshal(assist.FilesBegin{ID: id, Items: items})
		return b
	}
	ref := func(id string) []byte { b, _ := json.Marshal(assist.FilesRef{ID: id}); return b }
	var reports []string
	report := func(dir string, n int, bytes int64) {
		reports = append(reports, fmt.Sprintf("%s %d %d", dir, n, bytes))
	}
	// a piece before a batch is announced is dropped
	if f.fromBrowser(assist.TypeFileChunk, assist.AppendChunk(nil, 0, []byte("x"))) {
		t.Fatal("no batch yet")
	}
	if f.fromBrowser(assist.TypeFilesBegin, []byte(`{"id":"b","items":[{"path":"../x","size":1}]}`)) {
		t.Fatal("a path out of the batch")
	}
	if !f.fromBrowser(assist.TypeFilesBegin, begin("up1", assist.FileItem{Path: "d", Dir: true}, assist.FileItem{Path: "d/a.txt", Size: 6})) {
		t.Fatal("a good batch")
	}
	if !f.fromBrowser(assist.TypeFileChunk, assist.AppendChunk(nil, 1, []byte("abc"))) || !f.fromBrowser(assist.TypeFileChunk, assist.AppendChunk(nil, 1, []byte("def"))) {
		t.Fatal("the announced bytes are carried")
	}
	if f.fromBrowser(assist.TypeFileChunk, assist.AppendChunk(nil, 1, []byte("g"))) {
		t.Fatal("more than was announced is not carried")
	}
	done, _ := json.Marshal(assist.FilesDone{ID: "up1", Up: true, OK: true})
	if !f.fromHelper(assist.TypeFilesDone, done, true, report) || len(reports) != 1 || reports[0] != "up 1 6" {
		t.Fatalf("the report of an upload: %v", reports)
	}
	if f.fromHelper(assist.TypeFilesDone, done, false, report) {
		t.Fatal("a person without the right gets nothing from the computer")
	}
	// down: an offer, nothing before it is asked for, then the pieces, then the end
	offer, _ := json.Marshal(assist.FilesOffer{ID: "dn1", Total: 5, Items: []assist.FileItem{{Path: "r.txt", Size: 5}}})
	if !f.fromHelper(assist.TypeFilesOffer, offer, true, report) {
		t.Fatal("an offer")
	}
	if f.fromHelper(assist.TypeFileData, assist.AppendChunk(nil, 0, []byte("12345")), true, report) {
		t.Fatal("pieces that were not asked for are dropped")
	}
	if f.fromBrowser(assist.TypeFilesGet, ref("other")) {
		t.Fatal("a request for an offer that was not made")
	}
	if !f.fromBrowser(assist.TypeFilesGet, ref("dn1")) {
		t.Fatal("the request")
	}
	if !f.fromHelper(assist.TypeFileData, assist.AppendChunk(nil, 0, []byte("12345")), true, report) {
		t.Fatal("the pieces")
	}
	if f.fromHelper(assist.TypeFileData, assist.AppendChunk(nil, 0, []byte("6")), true, report) {
		t.Fatal("more than the offer is not carried")
	}
	end, _ := json.Marshal(assist.FilesDone{ID: "dn1", OK: true})
	if !f.fromHelper(assist.TypeFilesDone, end, true, report) || len(reports) != 2 || reports[1] != "down 1 5" {
		t.Fatalf("the report of a download: %v", reports)
	}
	bad, _ := json.Marshal(assist.FilesOffer{ID: "x", Items: []assist.FileItem{{Path: "../x"}}})
	if f.fromHelper(assist.TypeFilesOffer, bad, true, report) {
		t.Fatal("a broken offer is not passed on")
	}
}
