//go:build windows

package console

import tea "github.com/charmbracelet/bubbletea"

// The server entries are not reachable on Windows.
func (m *model) openRestore() tea.Cmd     { return nil }
func (m *model) openFingerprint() tea.Cmd { return nil }
