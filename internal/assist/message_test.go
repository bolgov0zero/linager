package assist

import (
	"strings"
	"testing"
)

func TestParseMessage(t *testing.T) {
	m, err := ParseMessage([]byte(`{"id":1,"kind":"ask","text":" Can I restart?\r\nSave your work. "}`))
	if err != nil || m.Text != "Can I restart?\nSave your work." {
		t.Fatalf("%q %v", m.Text, err)
	}
	for _, bad := range []string{
		`{"id":0,"kind":"info","text":"x"}`, `{"id":1,"kind":"chat","text":"x"}`, `{"id":1,"kind":"info","text":"  "}`,
		`{"id":1,"kind":"info","text":"a\u0007b"}`, "{\"id\":1,\"kind\":\"info\",\"text\":\"a\\u202eb\"}",
		`{"id":1,"kind":"info","text":"` + strings.Repeat("я", MaxMessageText+1) + `"}`,
	} {
		if _, err := ParseMessage([]byte(bad)); err == nil {
			t.Errorf("accepted: %.60s", bad)
		}
	}
	if _, err := ParseReply([]byte(`{"id":1,"state":"answered","answer":"yes"}`)); err != nil {
		t.Error(err)
	}
	for _, bad := range []string{`{"id":1,"state":"answered"}`, `{"id":1,"state":"shown","answer":"yes"}`, `{"id":0,"state":"shown"}`} {
		if _, err := ParseReply([]byte(bad)); err == nil {
			t.Errorf("accepted: %s", bad)
		}
	}
}
