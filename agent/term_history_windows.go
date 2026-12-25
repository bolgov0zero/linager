//go:build windows

package agent

import "os"

// termHistoryFile: the panel shows no history of a Windows computer. The agent does not read the file PowerShell keeps: an agent
// that reads it looks to an antivirus like a program that collects passwords (Defender has blocked this agent before).
func termHistoryFile(string) (account, path, kind string, err error) {
	return os.Getenv("USERNAME"), "", "", nil
}

// openHistory is never reached: there is no history file here.
func openHistory(string) (*os.File, error) { return nil, os.ErrNotExist }
