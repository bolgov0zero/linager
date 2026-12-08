package assist

import (
	"encoding/json"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

// A message of the operator to the person at the computer, and what became of it.
const (
	MessageInfo = "info" // read it and press "OK"
	MessageAsk  = "ask"  // answer "yes" or "no"

	ReplyShown       = "shown"       // it is on the screen
	ReplyAnswered    = "answered"    // the person pressed a button
	ReplyUnavailable = "unavailable" // nobody can see it: the screen is locked or nobody is signed in

	AnswerOK  = "ok"
	AnswerYes = "yes"
	AnswerNo  = "no"
)

// MaxMessageText is the longest text of a message, in characters.
const MaxMessageText = 300

// Message is the payload of TypeMessage. From is the name of the operator: the panel writes it, never the application.
type Message struct {
	ID   int    `json:"id"`
	Kind string `json:"kind"`
	Text string `json:"text"`
	From string `json:"from,omitempty"`
}

// Reply is the payload of TypeReply.
type Reply struct {
	ID     int    `json:"id"`
	State  string `json:"state"`
	Answer string `json:"answer,omitempty"`
}

// ParseMessage reads and checks a message: plain text with line breaks, no other control characters.
func ParseMessage(b []byte) (Message, error) {
	var m Message
	if len(b) > 8<<10 {
		return m, errors.New("message is too long")
	}
	if err := json.Unmarshal(b, &m); err != nil {
		return m, err
	}
	m.Text = strings.TrimSpace(strings.ReplaceAll(m.Text, "\r\n", "\n"))
	if m.ID < 1 || (m.Kind != MessageInfo && m.Kind != MessageAsk) {
		return m, errors.New("bad message")
	}
	if m.Text == "" || utf8.RuneCountInString(m.Text) > MaxMessageText || strings.Count(m.Text, "\n") > 8 {
		return m, errors.New("bad text")
	}
	if strings.IndexFunc(m.Text, func(r rune) bool { return r != '\n' && (unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r)) }) >= 0 {
		return m, errors.New("bad text")
	}
	if r := []rune(m.From); len(r) > MaxNoticeName {
		m.From = string(r[:MaxNoticeName])
	}
	return m, nil
}

// ParseReply reads and checks a reply of the computer.
func ParseReply(b []byte) (Reply, error) {
	var r Reply
	if len(b) > 256 {
		return r, errors.New("reply is too long")
	}
	if err := json.Unmarshal(b, &r); err != nil {
		return r, err
	}
	ok := r.ID > 0
	switch r.State {
	case ReplyShown, ReplyUnavailable:
		ok = ok && r.Answer == ""
	case ReplyAnswered:
		ok = ok && (r.Answer == AnswerOK || r.Answer == AnswerYes || r.Answer == AnswerNo)
	default:
		ok = false
	}
	if !ok {
		return r, errors.New("bad reply")
	}
	return r, nil
}
