package agent

import (
	"fmt"
	"strings"
	"time"

	"github.com/bolgov0zero/linager/internal/assist"
)

// assistNoticer is a host that can tell the person at the computer who is connected (Windows: a small window in the corner of the
// screen). The panel sends the list whenever it changes; an empty list takes the notice away. A host that cannot ignores it.
type assistNoticer interface {
	ShowNotice(n assist.Notice)
}

// noticeText are the words of the notice, in the language of the person at the computer.
type noticeText struct {
	Title   string // "Somebody is connected to you"
	Via     string // the line under the title
	Control string // the mode of an operator who controls the computer
	Watch   string // the mode of an operator who only watches
	Journal string // the line that says it is recorded
	Fold    string // the tooltip of the button that folds the notice
	Open    string // the tooltip of the square the notice is folded into
	Locked  string // the row that says an operator has switched the keyboard and the mouse of the computer off
}

// noticeStrings gives the words for a language ("ru" or anything else, which is English).
func noticeStrings(lang string) noticeText {
	if lang == "ru" {
		return noticeText{Title: "К вам подключены", Via: "через Linager · Помощник", Control: "Управление", Watch: "Просмотр", Journal: "в журнале", Fold: "Свернуть", Open: "Развернуть: к вам подключены", Locked: "Клавиатура и мышь отключены"}
	}
	return noticeText{Title: "Connected to you", Via: "through Linager · Assistant", Control: "Control", Watch: "Watch", Journal: "logged", Fold: "Fold", Open: "Unfold: connected to you", Locked: "Keyboard and mouse are off"}
}

// noticeSince is the line "since 14:32 · 12 min" under the list.
func noticeSince(lang string, start, now time.Time) string {
	mins := int(now.Sub(start) / time.Minute)
	clock := start.Format("15:04")
	if lang == "ru" {
		if mins < 1 {
			return fmt.Sprintf("с %s · только что", clock)
		}
		return fmt.Sprintf("с %s · %d мин", clock, mins)
	}
	if mins < 1 {
		return fmt.Sprintf("since %s · just now", clock)
	}
	return fmt.Sprintf("since %s · %d min", clock, mins)
}

// noticeNames is the text of the tooltip and of the accessible name: the names of the operators, comma separated.
func noticeNames(ops []assist.NoticeOp) string {
	names := make([]string, 0, len(ops))
	for _, o := range ops {
		names = append(names, o.Name)
	}
	return strings.Join(names, ", ")
}

// noticeLang is "ru" for a Russian interface of the computer (the language id of Windows is the low ten bits: 0x19 is Russian).
func noticeLang(langID uint16) string {
	if langID&0x3ff == 0x19 {
		return "ru"
	}
	return "en"
}
