package agent

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestHistoryFilesAreRead(t *testing.T) {
	for _, c := range []struct {
		kind, data string
		want       []string
	}{
		{histBash, "ls\n#1700000000\ndf -h\n", []string{"ls", "df -h", ""}},
		{histZsh, ": 1700000000:0;ls -la\necho a \\\nb\n", []string{"ls -la", "echo a \nb", ""}},
		{histPS, "Get-Service\r\nGet-Process |`\r\n Sort CPU\r\n", []string{"Get-Service", "Get-Process |\n Sort CPU", ""}},
	} {
		if got := parseHistory(c.kind, []byte(c.data)); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %q, want %q", c.kind, got, c.want)
		}
	}
	// zsh writes the bytes of a Cyrillic letter in two
	if got := parseHistory(histZsh, []byte{'e', 'c', 'h', 'o', ' ', 0xd1, 0x83, 0xa8, '\n'})[0]; got != "echo ш" {
		t.Errorf("zsh: %q", got)
	}
}

func TestHistoryIsNewestFirstAndSafeToType(t *testing.T) {
	got := recentCommands([]string{"ls", "df -h", "ls", "", "  ", "echo \x1b[31m", "a\rb", strings.Repeat("x", histMaxLen+1), "two\nlines", "uptime  "})
	want := []string{"uptime", "two\nlines", "ls", "df -h"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%q, want %q", got, want)
	}
	long := make([]string, histMaxCommands+10)
	for i := range long {
		long[i] = strings.Repeat("a", i%1500+1) + string(rune('a'+i%26))
	}
	if n := len(recentCommands(long)); n != histMaxCommands {
		t.Fatalf("%d commands", n)
	}
}

func TestHistoryReadsTheEndOfALongFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "h")
	if err := os.WriteFile(path, []byte("first command\nsecond\nthird\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := openHistory(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	got, err := readTail(f, 16)
	if err != nil || string(got) != "second\nthird\n" {
		t.Fatalf("%q, %v", got, err)
	}
}
