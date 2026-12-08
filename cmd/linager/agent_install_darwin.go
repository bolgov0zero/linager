package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/bolgov0zero/linager/agent"
	"github.com/bolgov0zero/linager/internal/version"
)

// platformAgentCmds is `linager agent install` of a Mac: the binary, the pairing and the launchd service.
func platformAgentCmds(dataDir *string) []*cobra.Command {
	var o agent.MacInstall
	install := &cobra.Command{
		Use:   "install",
		Short: "Install the agent on this Mac and pair it with a Linager server (run with sudo)",
		RunE: func(c *cobra.Command, _ []string) error {
			ctx, stop := signal.NotifyContext(c.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			o.DataDir, o.AgentVersion = *dataDir, version.Version
			out := c.OutOrStdout()
			o.Say = func(s string) { _, _ = fmt.Fprintln(out, s) }
			o.Confirm = func(f string) bool {
				_, _ = fmt.Fprintf(out, "Server fingerprint: %s\nTrust this server? [yes/no]: ", f)
				ans, _ := bufio.NewReader(os.Stdin).ReadString('\n')
				return strings.EqualFold(strings.TrimSpace(ans), "yes")
			}
			return agent.InstallMac(ctx, o)
		},
	}
	install.Flags().StringVar(&o.Server, "server", "", "server agent port as host:port")
	install.Flags().StringVar(&o.Fingerprint, "fingerprint", "", "server certificate fingerprint (SHA256:...); without it you are asked to confirm")
	install.Flags().StringVar(&o.JoinToken, "join-token", "", "secret of an install link made in the application")
	install.Flags().BoolVar(&o.Force, "force", false, "replace the pairing this Mac already has")
	_ = install.MarkFlagRequired("server")

	var check, ifNeeded, quiet bool
	permissions := &cobra.Command{
		Use:   "permissions",
		Short: "Show the window of the permissions of macOS to the person at this Mac and print their state",
		RunE: func(c *cobra.Command, _ []string) error {
			if !check {
				if err := agent.OpenPermissionsWindow(c.Context(), ifNeeded); err != nil {
					return err
				}
			}
			if quiet {
				return nil
			}
			state, err := agent.CheckPermissions(c.Context())
			if err != nil {
				return err
			}
			_, _ = fmt.Fprint(c.OutOrStdout(), state.Text())
			if check && !state.Ready() {
				return errors.New("the screen of this Mac cannot be shown and controlled yet")
			}
			return nil
		},
	}
	permissions.Flags().BoolVar(&check, "check", false, "only print the state, do not open the window (fails when something needed is missing)")
	permissions.Flags().BoolVar(&ifNeeded, "if-needed", false, "open the window only when something needed is missing")
	permissions.Flags().BoolVar(&quiet, "quiet", false, "do not print the state")

	var windowIfNeeded, dark bool
	var snapshot, state string
	window := &cobra.Command{
		Use:    "permissions-window",
		Short:  "The window of the permissions itself (started by launchd in the session of a person)",
		Hidden: true,
		RunE: func(*cobra.Command, []string) error {
			return agent.RunPermissionsWindow(windowIfNeeded, snapshot, state, dark)
		},
	}
	window.Flags().BoolVar(&windowIfNeeded, "if-needed", false, "close at once when nothing needed is missing")
	window.Flags().StringVar(&snapshot, "snapshot", "", "draw the window into this PNG file instead of showing it")
	window.Flags().StringVar(&state, "state", "", "state of the snapshot: none, waiting or done")
	window.Flags().BoolVar(&dark, "dark", false, "snapshot in the dark theme")

	var request string
	probe := &cobra.Command{
		Use:    "permissions-probe",
		Short:  "Print what macOS allows this program (started by launchd or by the window)",
		Hidden: true,
		RunE:   func(*cobra.Command, []string) error { return agent.RunPermissionsProbe(request) },
	}
	probe.Flags().StringVar(&request, "request", "", "ask the system for screen or input first")
	return []*cobra.Command{install, permissions, window, probe}
}
