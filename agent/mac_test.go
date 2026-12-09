//go:build !windows

package agent

import (
	"strings"
	"testing"
)

func TestLaunchdPlist(t *testing.T) {
	p := launchdJob{Label: macServiceLabel, KeepAlive: true, Log: "/Library/Logs/Linager/agent.log",
		Args: []string{"/usr/local/bin/linager", "agent", "run", "--data-dir", "/Library/Application Support/Linager/a<b&c"}}.plist()
	for _, want := range []string{"<string>app.linager.agent</string>", "<key>SuccessfulExit</key>", "a&lt;b&amp;c",
		"<key>StandardErrorPath</key>", "<key>RunAtLoad</key>"} {
		if !strings.Contains(p, want) {
			t.Fatalf("no %q in\n%s", want, p)
		}
	}
	if one := (launchdJob{Label: macRollbackLabel, Args: []string{"x"}}).plist(); strings.Contains(one, "KeepAlive") {
		t.Fatalf("the rollback job runs once:\n%s", one)
	}
}

func TestLaunchdState(t *testing.T) {
	out := "system/app.linager.agent = {\n\tactive count = 1\n\tstate = running\n\n\tpid = 512\n\tendpoints = {\n\t\tstate = idle\n\t\tpid = 9\n\t}\n}\n"
	if s, pid := launchdState(out); s != "running" || pid != 512 {
		t.Fatalf("%q %d", s, pid)
	}
}

func TestMacUnits(t *testing.T) {
	list := parseLaunchctlList("PID\tStatus\tLabel\n101\t0\tcom.apple.logd\n-\t0\tcom.apple.idle\n-\t1\tcom.example.broken\n" +
		"-\t-9\tcom.apple.killed\n55\t0\tapplication.com.apple.Safari.1.2\n-\t0\t0x7f.anonymous\n")
	disabled := parseLaunchctlDisabled("\tdisabled services = {\n\t\t\"com.example.off\" => disabled\n\t\t\"com.apple.logd\" => enabled\n\t}\n")
	own := map[string]string{"com.example.broken": "/Library/LaunchDaemons/b.plist", "com.example.off": "/Library/LaunchDaemons/o.plist"}
	got := map[string]Unit{}
	for _, u := range macUnits(list, disabled, own) {
		got[u.Name] = u
	}
	if len(got) != 5 {
		t.Fatalf("the jobs of applications and anonymous ones are not services: %v", got)
	}
	check := func(name, active, sub, enabled string) {
		t.Helper()
		if u := got[name]; u.Active != active || u.Sub != sub || u.Enabled != enabled {
			t.Errorf("%s: %+v", name, u)
		}
	}
	check("com.apple.logd", "active", "running", "enabled")
	check("com.apple.idle", "inactive", "waiting", "enabled")
	check("com.apple.killed", "inactive", "waiting", "enabled") // a job of the system never counts as failed
	check("com.example.broken", "failed", "exit 1", "enabled")
	check("com.example.off", "inactive", "not loaded", "disabled")
}

func TestMacDangerousService(t *testing.T) {
	for _, c := range []struct {
		label, action string
		want          bool
	}{
		{"app.linager.agent", "stop", true}, {"com.openssh.sshd", "disable", true}, {"com.apple.logd", "restart", true},
		{"com.apple.logd", "start", false}, {"com.example.web", "stop", false},
	} {
		if got := IsDangerousMacService(c.label, c.action); got != c.want {
			t.Errorf("%s %s = %v", c.label, c.action, got)
		}
	}
}

func TestParsePS(t *testing.T) {
	out := "    1     0   0.4  21456 Ss   /sbin/launchd\n  812   501  12,5 1048576 R+   /Applications/Some App.app/Contents/MacOS/Some App --flag\nbroken line\n"
	got := parsePS(out, 2<<30, func(u uint32) string { return map[uint32]string{0: "root", 501: "ann"}[u] })
	if len(got) != 2 {
		t.Fatalf("%+v", got)
	}
	if p := got[1]; p.PID != 812 || p.User != "ann" || p.CPU != 12.5 || p.RSS != 1<<30 || p.MemPct != 50 || p.State != "R" ||
		p.Cmd != "/Applications/Some App.app/Contents/MacOS/Some App --flag" {
		t.Fatalf("%+v", p)
	}
	if rss, since := parsePSStart("  5120 Tue Dec  8 10:11:12 2026\n"); rss != 5120*1024 || since != 1796724672 {
		t.Fatalf("%d %d", rss, since)
	}
}

func TestParseSoftwareUpdate(t *testing.T) {
	out := "Software Update Tool\n\nFinding available software\nSoftware Update found the following new or updated software:\n" +
		"* Label: macOS Tahoe 26.2-25C56\n\tTitle: macOS Tahoe 26.2, Version: 26.2, Size: 2048KiB, Recommended: YES, Action: restart, \n" +
		"* Label: Command Line Tools for Xcode-26.2\n\tTitle: Command Line Tools for Xcode, Version: 26.2, Size: 512KiB, Recommended: YES, \n"
	got := parseSoftwareUpdate(out)
	if len(got) != 2 || got[0] != (MacUpdate{Label: "macOS Tahoe 26.2-25C56", Title: "macOS Tahoe 26.2", Version: "26.2", Size: 2048 * 1024, Recommended: true, Restart: true}) || got[1].Restart {
		t.Fatalf("%+v", got)
	}
	if none := parseSoftwareUpdate("Software Update Tool\n\nFinding available software\nNo new software available.\n"); none == nil || len(none) != 0 {
		t.Fatalf("an empty list, not null: %#v", none)
	}
}

func TestMacLogPredicate(t *testing.T) {
	if got := macLogPredicate("", "", false); got != "" {
		t.Fatal(got)
	}
	want := `processID == 0 AND (process == "sshd" OR subsystem == "sshd") AND (messageType == error OR messageType == fault)`
	if got := macLogPredicate("sshd", "3", true); got != want {
		t.Fatal(got)
	}
	if got := macLogPredicate("com.apple.*", "6", false); got != `(process LIKE "com.apple.*" OR subsystem LIKE "com.apple.*")` {
		t.Fatal(got)
	}
}

func TestMacMountShown(t *testing.T) {
	for _, c := range []struct {
		mount, fs        string
		ro, hidden, want bool
	}{
		{"/", "apfs", true, false, true}, {"/System/Volumes/Data", "apfs", false, true, false}, {"/System/Volumes/VM", "apfs", false, true, false},
		{"/Volumes/Backup", "apfs", false, false, true}, {"/Volumes/Installer", "hfs", true, false, false}, {"/dev", "devfs", false, false, false},
		{"/Volumes/Recovery", "apfs", false, true, false},
	} {
		if got := macMountShown(c.mount, c.fs, c.ro, c.hidden); got != c.want {
			t.Errorf("%s = %v", c.mount, got)
		}
	}
}

func TestMacKeys(t *testing.T) {
	// every key of the keyboard of the application that a Mac has is mapped, and no two scan codes give one key
	seen := map[uint16]bool{}
	for _, m := range []map[int]uint16{macKeys, macExtendedKeys} {
		for sc, k := range m {
			if seen[k] {
				t.Errorf("two scan codes for the key %#x (%#x)", k, sc)
			}
			seen[k] = true
		}
	}
	if k, ok := scanToMac(0x1E, false); !ok || k != 0x00 { // A
		t.Fatal("A", k, ok)
	}
	if k, ok := scanToMac(0x5B, true); !ok || macModifier(k) != macFlagCommand {
		t.Fatal("the Windows key is Command", k, ok)
	}
	if _, ok := scanToMac(0x46, false); ok { // Scroll Lock
		t.Fatal("a Mac has no Scroll Lock")
	}
	held := macHeld{}
	k, _ := scanToMac(0x2A, false)
	c, _ := scanToMac(0x1D, false)
	held.press(k, true)
	held.press(c, true)
	held.press(0x00, true)
	if held.flags() != macFlagShift|macFlagControl {
		t.Fatalf("%#x", held.flags())
	}
	held.press(k, false)
	if held.flags() != macFlagControl {
		t.Fatalf("%#x", held.flags())
	}
}

func TestMacPermissions(t *testing.T) {
	p, err := parsePermissions("noise of the system\n{\"screen\":true,\"input\":false,\"disk\":false}\n")
	if err != nil || !p.Screen || p.Input || p.Ready() {
		t.Fatalf("%+v %v", p, err)
	}
	if !strings.Contains(p.Text(), "Screen & System Audio Recording:  allowed") || !strings.Contains(p.Text(), "Accessibility:                    not allowed") {
		t.Fatal(p.Text())
	}
	if _, err := parsePermissions("nothing here"); err == nil {
		t.Fatal("no state, no answer")
	}
	if !(MacPermissions{Screen: true, Input: true}).Ready() {
		t.Fatal("Full Disk Access is not needed to show the screen")
	}
	// both languages have the same words, and none is empty
	ru, en := permissionTexts["ru"], permissionTexts["en"]
	if len(ru) != len(en) {
		t.Fatal(len(ru), len(en))
	}
	for k, v := range ru {
		if v == "" || en[k] == "" {
			t.Errorf("no text for %q", k)
		}
	}
}

// The restart of the agent on a Mac loads its job again, in a job of its own that removes itself at the end.
func TestRestartScript(t *testing.T) {
	got := restartScript("/Library/LaunchDaemons/app.linager.agent.plist", "/Library/LaunchDaemons/app.linager.agent.restart.plist")
	for _, want := range []string{"launchctl bootout system/app.linager.agent;", "launchctl bootstrap system '/Library/LaunchDaemons/app.linager.agent.plist'", "rm -f '/Library/LaunchDaemons/app.linager.agent.restart.plist'", "launchctl bootout system/app.linager.agent.restart"} {
		if !strings.Contains(got, want) {
			t.Errorf("%q is not in %q", want, got)
		}
	}
	if strings.Contains(got, "kickstart") {
		t.Error("kickstart does not mend a job that launchd refuses")
	}
}
