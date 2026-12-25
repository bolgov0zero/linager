//go:build windows

package agent

import (
	"os"
	"path/filepath"
	"strings"
)

// termHistoryFile finds the history of the terminal of Windows: the one PowerShell (PSReadLine) keeps for the account of the
// agent, which a terminal runs as. cmd.exe keeps none. A terminal here is not opened as another account.
func termHistoryFile(string) (account, path, kind string, err error) {
	account = os.Getenv("USERNAME")
	if !strings.Contains(strings.ToLower(shellCommand()), "powershell") {
		return account, "", "", nil
	}
	data := os.Getenv("APPDATA")
	if data == "" {
		data = filepath.Join(os.Getenv("SystemRoot"), "System32", "config", "systemprofile", "AppData", "Roaming")
	}
	return account, filepath.Join(data, "Microsoft", "Windows", "PowerShell", "PSReadLine", "ConsoleHost_history.txt"), histPS, nil
}

// openHistory opens the history file.
func openHistory(path string) (*os.File, error) {
	return os.Open(path) //nolint:gosec // the history file of the account of the agent
}
