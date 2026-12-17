//go:build !windows

package agent

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadUserDirs(t *testing.T) {
	home := t.TempDir()
	file := filepath.Join(home, "user-dirs.dirs")
	text := "# comment\nXDG_DESKTOP_DIR=\"$HOME/Рабочий стол\"\nXDG_DOCUMENTS_DIR=\"$HOME/Документы\"\nXDG_DOWNLOAD_DIR=\"$HOME\"\nXDG_MUSIC_DIR=\"$HOME/Музыка\"\n"
	if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	got := readUserDirs(file, home)
	if got["desk"] != filepath.Join(home, "Рабочий стол") || got["docs"] != filepath.Join(home, "Документы") {
		t.Errorf("%v", got)
	}
	if _, ok := got["down"]; ok {
		t.Error("a folder that is the home itself is not a downloads folder")
	}
}
