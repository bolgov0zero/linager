package console

// The Windows side of the menu: the agent only. Windows has no sudo, so an action that needs the rights of an
// administrator says how to get them; the restart and the removal are done by the program itself.

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// winOps are the actions that only Windows has; tests replace them.
type winOps struct {
	service func() Service
	restart func() error
	remove  func(purge bool) error
	logPath string
}

// logTail is how much of the end of the log is read.
const logTail = 64 << 10

func (m *model) windowsEntries(runIt func(run) func() tea.Cmd) []entry {
	t := m.t
	return []entry{
		{label: t("m.a.enroll"), sudo: true, do: func() tea.Cmd {
			if !m.root {
				m.showInfo(m.t("err.root"), true)
				return nil
			}
			if m.agt != nil && m.agt.Enrolled {
				return m.askConfirm(t("c.reenroll"), m.openEnroll)
			}
			return m.openEnroll()
		}},
		{label: t("m.a.update"), sudo: true, do: runIt(run{argv: []string{"agent", "update"}, sudo: true, pause: true})},
		{label: t("m.a.restart"), sudo: true, do: func() tea.Cmd {
			return m.askConfirm(t("c.restart", "LinagerAgent"), runIt(run{fn: win.restart, sudo: true, pause: true}))
		}},
		{label: t("m.a.logs"), sudo: true, do: m.openLog},
		{label: t("m.a.uninstall"), sudo: true, do: func() tea.Cmd {
			if !m.root {
				m.showInfo(m.t("err.root"), true)
				return nil
			}
			item := func(label, question string, purge bool) entry {
				return entry{label: t(label), do: func() tea.Cmd {
					return m.askConfirm(t(question), func() tea.Cmd { return m.remove(purge) })
				}}
			}
			m.ch = &chooseState{title: t("t.uninstall"), items: []entry{
				item("o.keep", "c.remove", false), item("o.purge", "c.purge", true),
			}}
			m.scr, m.cursor = scrChoose, 0
			return nil
		}},
	}
}

// remove starts the removal and closes the menu: the program has to exit to be removed.
func (m *model) remove(purge bool) tea.Cmd {
	if err := win.remove(purge); err != nil {
		m.showInfo(m.t("err.exec", err.Error()), true)
		return nil
	}
	m.farewell = m.t("removing")
	return tea.Quit
}

// openLog shows the last lines of the log of the service, as many as the window holds.
func (m *model) openLog() tea.Cmd {
	lines, err := tailLines(win.logPath, max(5, m.h-14), m.width()-2)
	switch {
	case errors.Is(err, fs.ErrPermission):
		m.showInfo(m.t("err.root"), true)
	case err != nil:
		m.showInfo(m.t("err.log", err.Error()), true)
	default:
		m.info = &infoState{title: win.logPath, lines: lines}
		m.scr = scrInfo
	}
	return nil
}

// tailLines returns the last n lines of a file, each cut to width characters.
func tailLines(path string, n, width int) ([]string, error) {
	f, err := os.Open(path) //nolint:gosec // the log of the agent
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	size, err := f.Seek(0, io.SeekEnd)
	if err != nil {
		return nil, err
	}
	from := max(0, size-logTail)
	if _, err := f.Seek(from, io.SeekStart); err != nil {
		return nil, err
	}
	b, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}
	all := strings.Split(strings.TrimRight(strings.ReplaceAll(string(b), "\r", ""), "\n"), "\n")
	if from > 0 && len(all) > 1 {
		all = all[1:] // the first line is cut in the middle
	}
	all = all[max(0, len(all)-n):]
	for i, s := range all {
		if r := []rune(s); len(r) > width {
			all[i] = string(r[:width])
		}
	}
	return all, nil
}

// paused runs a step of the menu on the plain screen and waits for Enter, so that its output can be read.
type paused struct {
	cmd    *exec.Cmd // nil for a step of the menu itself
	fn     func() error
	after  func() error
	prompt string
	failed string

	in       io.Reader
	out, err io.Writer
}

func (p *paused) SetStdin(r io.Reader)  { p.in = r }
func (p *paused) SetStdout(w io.Writer) { p.out = w }
func (p *paused) SetStderr(w io.Writer) { p.err = w }

// Run implements tea.ExecCommand.
func (p *paused) Run() error {
	var err error
	if p.cmd != nil {
		p.cmd.Stdin, p.cmd.Stdout, p.cmd.Stderr = p.in, p.out, p.err
		err = p.cmd.Run()
	} else if p.fn != nil {
		if err = p.fn(); err != nil {
			_, _ = fmt.Fprintf(p.out, p.failed+"\n", err)
		}
	}
	if err == nil && p.after != nil {
		if err = p.after(); err != nil {
			_, _ = fmt.Fprintf(p.out, p.failed+"\n", err)
		}
	}
	_, _ = fmt.Fprintf(p.out, "\n%s ", p.prompt)
	if p.in != nil {
		_, _ = bufio.NewReader(p.in).ReadString('\n')
	}
	return err
}

// windowsStep prepares what start runs on Windows.
func (m *model) windowsStep(r run) *paused {
	p := &paused{fn: r.fn, after: r.after, prompt: m.t("pause"), failed: strings.ReplaceAll(m.t("err.exec", "\x00"), "\x00", "%v")}
	if r.fn == nil {
		p.cmd = exec.Command(m.self, r.argv...) //nolint:gosec // the arguments are built by the menu
	}
	return p
}

func (m *model) startWindows(r run) tea.Cmd {
	if r.sudo && !m.root {
		m.showInfo(m.t("err.root"), true)
		return nil
	}
	return tea.Exec(m.windowsStep(r), func(err error) tea.Msg { return execDoneMsg{r: r, err: err} })
}
