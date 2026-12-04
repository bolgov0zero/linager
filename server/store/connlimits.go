package store

import (
	"context"
	"encoding/json"
)

// The limits of connections to one computer, all operators together (Settings, Connection). The limit of the Assistant
// (operators in one session) is kept apart, see AssistantOperators.
const (
	ConnectionLimitsSetting = "connection_limits"
	// MaxConnectionLimit is the most an administrator may allow of one kind.
	MaxConnectionLimit   = 4
	DefaultTerminalLimit = 4
	DefaultDesktopLimit  = 1
)

// ConnectionLimits are the open terminals and remote desktops (RDP) one computer takes.
type ConnectionLimits struct {
	Terminal int `json:"terminal"`
	Desktop  int `json:"desktop"`
}

// ValidConnectionLimit says whether n is a limit the system takes.
func ValidConnectionLimit(n int) bool { return n >= 1 && n <= MaxConnectionLimit }

// ConnectionLimits returns the stored limits; what is missing or out of range is the default.
func (s *Store) ConnectionLimits(ctx context.Context) ConnectionLimits {
	var l ConnectionLimits
	_ = json.Unmarshal(s.SettingRaw(ctx, ConnectionLimitsSetting), &l)
	if !ValidConnectionLimit(l.Terminal) {
		l.Terminal = DefaultTerminalLimit
	}
	if !ValidConnectionLimit(l.Desktop) {
		l.Desktop = DefaultDesktopLimit
	}
	return l
}

// SetConnectionLimits stores the limits.
func (s *Store) SetConnectionLimits(ctx context.Context, l ConnectionLimits) error {
	raw, _ := json.Marshal(l)
	return s.SetSettingRaw(ctx, ConnectionLimitsSetting, raw)
}
