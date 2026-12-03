//go:build windows

// Command linager-quicksupport is the program a person starts to be helped once: the Windows agent without an install. It is
// built without a console window, and the server writes the connection of an issued file after its end. The same file is the
// window, the temporary service and the helper of the Assistant.
package main

import (
	"context"
	"flag"
	"os"

	"github.com/bolgov0zero/linager/agent"
	"github.com/bolgov0zero/linager/internal/version"
)

func main() {
	args := os.Args[1:]
	switch {
	case len(args) >= 2 && args[0] == "agent" && args[1] == "assistant-helper": // as the agent calls its helper
		fs := flag.NewFlagSet("assistant-helper", flag.ContinueOnError)
		addr := fs.String("addr", "", "")
		session := fs.Int("session", 0, "")
		if fs.Parse(args[2:]) != nil {
			os.Exit(2)
		}
		code, _ := agent.RunAssistHelper(context.Background(), *addr, *session)
		os.Exit(code)
	case len(args) == 2 && args[0] == "service":
		if agent.RunQSService(version.Version, args[1]) != nil {
			os.Exit(1)
		}
	default:
		if agent.RunQSProgram(version.Version, args) != nil {
			os.Exit(1)
		}
	}
}
