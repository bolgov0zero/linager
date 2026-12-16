package assist

import (
	"encoding/json"
	"errors"
)

// Ack is the answer of the viewer to a Mark: every picture up to Seq has been shown. Key asks for a whole picture (the
// video decoder lost its place).
type Ack struct {
	Seq uint32 `json:"seq"`
	Key bool   `json:"key,omitempty"`
}

// Mark follows the pictures it numbers: the viewer answers with an Ack once it has shown them.
type Mark struct {
	Seq uint32 `json:"seq"`
}

// ParseAck reads and checks the payload of a TypeAck frame.
func ParseAck(b []byte) (Ack, error) {
	var a Ack
	if len(b) > 64 {
		return a, errors.New("assist: ack is too long")
	}
	err := json.Unmarshal(b, &a)
	return a, err
}
