package agent

import "github.com/bolgov0zero/linager/internal/assist"

// assistMessenger is a host that can show a message of the operator to the person at the computer (Windows: a small window in the corner
// of the screen). answer is called when the person presses a button; a new message takes the place of the old one.
type assistMessenger interface {
	ShowMessage(m assist.Message, answer func(string))
}
