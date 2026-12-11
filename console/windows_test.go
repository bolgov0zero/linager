package console

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bolgov0zero/linager/internal/uilang"
)

// windowsModel is the menu as Windows shows it, with the actions of the system recorded instead of run.
func windowsModel(t *testing.T, admin bool) (*model, *[]string) {
	t.Helper()
	prevOS, prevWin := goos, win
	t.Cleanup(func() { goos, win = prevOS, prevWin })
	goos = "windows"
	var calls []string
	win = winOps{
		service: func() Service { return Service{State: "active"} },
		restart: func() error { calls = append(calls, "restart"); return nil },
		remove: func(purge bool) error {
			if purge {
				calls = append(calls, "purge")
			} else {
				calls = append(calls, "remove")
			}
			return nil
		},
		logPath: filepath.Join(t.TempDir(), "agent.log"),
	}
	m := newModel(Options{Lang: uilang.RU, Version: "1.0.0"}, NewProbe(layoutIn(t, false, false), "1.0.0"))
	m.root = admin
	return m, &calls
}

func TestWindowsMenu(t *testing.T) {
	m, _ := windowsModel(t, true)
	if m.scr != scrMenu || m.role != RoleAgent {
		t.Fatalf("Windows opens the menu of the agent, got %v %v", m.scr, m.role)
	}
	m.Update(m.collect(true)())
	v := m.View()
	for _, want := range []string{"Linager", "Подключить к серверу", "Обновить агент", "Перезапустить службу", "Логи", "Удалить агент", "> ", "• "} {
		if !strings.Contains(v, want) {
			t.Fatalf("the menu misses %q:\n%s", want, v)
		}
	}
	for _, bad := range []string{"╦", "▸", "●", "╭", "sudo", "Установить"} {
		if strings.Contains(v, bad) {
			t.Fatalf("the menu must not show %q on Windows:\n%s", bad, v)
		}
	}
}

func TestWindowsNeedsAdministrator(t *testing.T) {
	for _, key := range []string{"1", "2", "3", "4", "5"} {
		m, calls := windowsModel(t, false)
		press(m, key)
		if key == "3" { // the restart asks first, then says what is missing
			press(m, "y")
		}
		if key == "4" { // the log is closed by the rights of the folder, not by the menu
			continue
		}
		if m.scr != scrInfo || !strings.Contains(m.View(), "администратора") || len(*calls) != 0 {
			t.Fatalf("entry %s without the rights: scr=%v calls=%v\n%s", key, m.scr, *calls, m.View())
		}
	}
}

func TestWindowsRemoveAsksAndCloses(t *testing.T) {
	m, calls := windowsModel(t, true)
	press(m, "5")
	press(m, "2") // with the keys
	if m.scr != scrConfirm || len(*calls) != 0 {
		t.Fatalf("a removal must be confirmed, got scr=%v calls=%v", m.scr, *calls)
	}
	if cmd := press(m, "y"); !isQuit(cmd) || m.farewell == "" || strings.Join(*calls, ",") != "purge" {
		t.Fatalf("the removal starts and the menu closes: calls=%v farewell=%q", *calls, m.farewell)
	}
}

// Pairing again restarts the service, which still holds the previous pairing; the first pairing does not.
func TestWindowsReenrollRestarts(t *testing.T) {
	for _, enrolled := range []bool{false, true} {
		m, calls := windowsModel(t, true)
		m.agt = &AgentStatus{Enrolled: enrolled}
		m.openEnroll()
		r, err := m.form.done([]string{"panel.example.com:9443", ""})
		if err != nil || strings.Join(r.argv, " ") != "agent enroll --server panel.example.com:9443" {
			t.Fatalf("enroll: %v %v", r.argv, err)
		}
		if (r.after != nil) != enrolled || len(*calls) != 0 {
			t.Fatalf("enrolled=%v: after=%v", enrolled, r.after != nil)
		}
	}
}

func TestWindowsStepWaitsForEnter(t *testing.T) {
	m, calls := windowsModel(t, true)
	p := m.windowsStep(run{fn: win.restart})
	var out bytes.Buffer
	in := strings.NewReader("\r\nrest")
	p.SetStdin(in)
	p.SetStdout(&out)
	if err := p.Run(); err != nil || len(*calls) != 1 || !strings.Contains(out.String(), "Enter") {
		t.Fatalf("restart: %v %v %q", err, *calls, out.String())
	}
	out.Reset()
	p = m.windowsStep(run{fn: func() error { return errors.New("denied") }, after: win.restart})
	p.SetStdin(strings.NewReader("\n"))
	p.SetStdout(&out)
	if err := p.Run(); err == nil || len(*calls) != 1 || !strings.Contains(out.String(), "denied") {
		t.Fatalf("a failure is shown and stops the chain: %v %v %q", err, *calls, out.String())
	}
}

func TestWindowsLog(t *testing.T) {
	m, _ := windowsModel(t, true)
	m.openLog()
	if m.scr != scrInfo || !m.info.bad {
		t.Fatalf("a missing log is reported: %v", m.info)
	}
	if err := os.WriteFile(win.logPath, []byte(strings.Repeat("old line\r\n", 100)+"last "+strings.Repeat("x", 200)+"\r\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	m.h = 24
	m.openLog()
	if n := len(m.info.lines); m.info.bad || n != 10 || !strings.HasPrefix(m.info.lines[n-1], "last x") || len(m.info.lines[n-1]) != m.width()-2 {
		t.Fatalf("log tail: %d %q", len(m.info.lines), m.info.lines)
	}
}
