package assist

import (
	"encoding/json"
	"errors"
)

// Lock is the payload of TypeLock: On blocks the keyboard and the mouse of the computer itself (what the person sitting at it
// presses is dropped; the input of the operators and Ctrl+Alt+Del still work), false gives them back.
type Lock struct {
	On bool `json:"on"`
}

// ParseLock reads and checks a lock payload.
func ParseLock(b []byte) (Lock, error) {
	var l Lock
	if len(b) > 64 {
		return l, errors.New("lock is too long")
	}
	err := json.Unmarshal(b, &l)
	return l, err
}

// AudioCtl is the payload of TypeAudioCtl: On starts the sound of the computer, false stops it. The sound is off until it is asked for.
type AudioCtl struct {
	On bool `json:"on"`
}

// ParseAudioCtl reads and checks a sound payload.
func ParseAudioCtl(b []byte) (AudioCtl, error) {
	var a AudioCtl
	if len(b) > 64 {
		return a, errors.New("audio control is too long")
	}
	err := json.Unmarshal(b, &a)
	return a, err
}
