//go:build !linux && !windows && !darwin

package agent

import "github.com/bolgov0zero/linager/internal/config"

// registerAssistant: the Assistant exists on Windows, Linux and macOS only.
func registerAssistant(*Registry, *config.Agent) {}
