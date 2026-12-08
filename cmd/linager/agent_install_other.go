//go:build !darwin

package main

import "github.com/spf13/cobra"

// platformAgentCmds are the agent commands of one system only: `agent install` exists on macOS (Linux installs with
// `linager install agent`, Windows with the MSI package).
func platformAgentCmds(*string) []*cobra.Command { return nil }
