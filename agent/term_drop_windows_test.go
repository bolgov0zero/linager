//go:build windows

package agent

import (
	"encoding/base64"
	"strings"
	"testing"
	"unicode/utf16"
)

func TestPsEncodedRoundTrip(t *testing.T) {
	script := psPromptScript(`C:\Windows\Temp\o'brien\linager-term-abcdefgh12345678.cwd`)
	raw, err := base64.StdEncoding.DecodeString(psEncoded(script))
	if err != nil || len(raw)%2 != 0 {
		t.Fatalf("%v", err)
	}
	u := make([]uint16, len(raw)/2)
	for i := range u {
		u[i] = uint16(raw[2*i]) | uint16(raw[2*i+1])<<8
	}
	if got := string(utf16.Decode(u)); got != script {
		t.Errorf("the script changed on the way")
	}
	if !strings.Contains(script, `o''brien`) {
		t.Error("a quote in the path is not doubled")
	}
}

func TestTermCwdFile(t *testing.T) {
	if termCwdFile("short") != "" || termCwdFile("") != "" {
		t.Error("a bad mark gets a file")
	}
	if f := termCwdFile("abcdefgh12345678"); !strings.HasSuffix(f, "linager-term-abcdefgh12345678.cwd") {
		t.Errorf("%q", f)
	}
}

func TestShellCommandTracked(t *testing.T) {
	if shellCommandTracked("") != shellCommand() {
		t.Error("with no file the shell is the plain one")
	}
}
