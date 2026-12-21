package server

import (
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

// The lock of the keyboard and the mouse belongs to the session: it is told to everybody in it, it stays while somebody is there and
// goes with the last one.
func TestAssistLockBelongsToTheSession(t *testing.T) {
	a := &Admin{}
	one := a.assistJoin("srv", "console", "anna", 3)
	two := a.assistJoin("srv", "console", "boris", 3)
	<-one.nudge
	<-two.nudge
	if _, on := a.assistBlocked("srv", "console"); on {
		t.Fatal("off until somebody asks")
	}
	if changed, _ := a.assistSetBlock("srv", "console", "Anna", true); !changed {
		t.Fatal("switched on")
	}
	if changed, _ := a.assistSetBlock("srv", "console", "Boris", true); changed {
		t.Fatal("the same state again changes nothing")
	}
	for name, p := range map[string]*assistPeer{"anna": one, "boris": two} {
		select {
		case <-p.nudge:
		default:
			t.Errorf("%s must be told about the lock", name)
		}
	}
	if b, on := a.assistBlocked("srv", "console"); !on || b.by != "Anna" {
		t.Fatalf("who locked it: %+v %v", b, on)
	}
	if !a.assistNotice("srv", "console").Locked {
		t.Fatal("the notice on the computer says it is locked")
	}
	if _, on := a.assistBlocked("srv", "2"); on {
		t.Fatal("another session of the computer is not locked")
	}
	// the one who locked it goes: the lock stays for the one who is left
	if a.assistLeave("srv", "console", one) {
		t.Fatal("a person is still in the session")
	}
	if _, on := a.assistBlocked("srv", "console"); !on {
		t.Fatal("the lock stays with the session")
	}
	if !a.assistLeave("srv", "console", two) {
		t.Fatal("the last one leaves: the lock goes and the caller is told")
	}
	if _, on := a.assistBlocked("srv", "console"); on {
		t.Fatal("nobody is left: no lock")
	}
	// taking it off is a change that reports how long it was on
	_, _ = a.assistSetBlock("srv", "x", "A", true)
	if changed, held := a.assistSetBlock("srv", "x", "A", false); !changed || held < 0 {
		t.Fatalf("switched off: %v %v", changed, held)
	}
}

func TestWatcherMaySendTheSoundButNotTheLock(t *testing.T) {
	if watchRefuses(assist.TypeAudioCtl) {
		t.Error("listening changes nothing on the computer")
	}
	if !watchRefuses(assist.TypeLock) {
		t.Error("a watcher may not block the keyboard of the computer")
	}
}
