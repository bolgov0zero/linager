package console

import (
	"context"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/term"

	"github.com/bolgov0zero/linager/internal/uilang"
)

// Options configure Run.
type Options struct {
	Lang    uilang.Lang
	Version string
	Layout  Layout // zero value: DefaultLayout
}

// Interactive reports whether both ends are a terminal, so the menu can be drawn and read.
func Interactive() bool {
	return term.IsTerminal(os.Stdin.Fd()) && term.IsTerminal(os.Stdout.Fd())
}

// Run shows the menu until the user leaves it.
func Run(ctx context.Context, o Options) error {
	if o.Layout == (Layout{}) {
		o.Layout = DefaultLayout()
	}
	probe := NewProbe(o.Layout, o.Version)
	defer probe.Close()
	m := newModel(o, probe)
	_, err := tea.NewProgram(m, tea.WithAltScreen(), tea.WithContext(ctx)).Run()
	if err == nil && m.farewell != "" {
		fmt.Println(m.farewell)
	}
	return err
}
