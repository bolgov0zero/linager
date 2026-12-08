package main

import (
	"bufio"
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
	return []*cobra.Command{install}
}
