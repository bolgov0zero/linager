package agent

import "github.com/bolgov0zero/linager/internal/assist"

// assistMessenger is a host that can show a message of the operator to the person at the computer (Windows: a small window in the corner
// of the screen). answer is called when the person presses a button; a new message takes the place of the old one.
type assistMessenger interface {
	ShowMessage(m assist.Message, answer func(string))
}

// assistPointer is a host that knows the shape of its pointer.
type assistPointer interface {
	// Cursor is the shape now and a mark of it; changed is false while the mark is the given one.
	Cursor(last uint64) (shape assist.Cursor, mark uint64, changed bool)
}

// assistQuieter is a host that can switch the wallpaper and the visual effects of the computer off and on again.
type assistQuieter interface {
	SetEffects(off bool)
}
