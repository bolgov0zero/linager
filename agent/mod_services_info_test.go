//go:build !windows

package agent

import "testing"

func TestParseUnitShow(t *testing.T) {
	got := parseUnitShow("MainPID=981\nMemoryCurrent=59768832\nActiveState=active\nActiveEnterTimestamp=Sun 2026-11-29 08:42:38 UTC\n")
	if want := (UnitInfo{PID: 981, Since: 1795941758, Memory: 59768832}); got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	for name, out := range map[string]string{
		"stopped":     "ActiveState=inactive\nMainPID=0\nMemoryCurrent=[not set]\nActiveEnterTimestamp=Sun 2026-11-29 08:42:38 UTC\n",
		"empty":       "",
		"not counted": "ActiveState=active\nMainPID=0\nMemoryCurrent=18446744073709551615\nActiveEnterTimestamp=\n",
	} {
		if got := parseUnitShow(out); got != (UnitInfo{}) {
			t.Errorf("%s: got %+v, want nothing", name, got)
		}
	}
}
