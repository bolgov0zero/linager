//go:build windows

package main

import (
	"github.com/spf13/cobra"

	"github.com/bolgov0zero/linager/console"
	"github.com/bolgov0zero/linager/internal/uilang"
	"github.com/bolgov0zero/linager/internal/version"
)

const rootShort = "Linager agent for Windows"

// rootRun is `linager` without arguments: in a console the menu of the agent, in a script or a pipe the usual help.
func rootRun(c *cobra.Command, lang string) error {
	if !console.Interactive() {
		return c.Help()
	}
	return console.Run(c.Context(), console.Options{Lang: uilang.Parse(lang), Version: version.Version})
}

// platformCommands: the Windows build is the agent only, the server runs on Linux.
func platformCommands() []*cobra.Command { return nil }
