// On Android this program is the core of the Quick Support application: the application starts it from its native libraries
// and talks to it over the standard input and output (see agent.RunQSBridge).
package main

import (
	"context"
	"flag"
	"log/slog"
	"os"

	"github.com/bolgov0zero/linager/agent"
	"github.com/bolgov0zero/linager/internal/qsfile"
	"github.com/bolgov0zero/linager/internal/version"
)

func main() {
	apk := flag.String("apk", "", "the package of the application, which carries the connection")
	host := flag.String("name", "Android", "the name of the phone")
	system := flag.String("os", "Android", "the system of the phone")
	view := flag.Bool("view", false, "the application shows the screen and cannot control the phone")
	flag.Parse()
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	slog.SetDefault(log)
	conf, err := qsfile.ReadAPK(*apk)
	if err != nil {
		log.Error("the package carries no connection", "err", err)
		os.Exit(3) // the application says that its file is not whole
	}
	if err := agent.RunQSBridge(context.Background(), os.Stdin, os.Stdout, agent.BridgeOptions{
		Config: conf, Version: version.Version, Host: *host, OS: *system, ViewOnly: *view, Log: log,
	}); err != nil {
		os.Exit(1)
	}
}
