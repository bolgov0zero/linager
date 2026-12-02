//go:build !windows

package agent

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// parseUnitShow reads `systemctl show` of one unit. The times are asked for in UTC (see svcInfo), so that they can be read
// back on every version of systemd.
func parseUnitShow(out string) UnitInfo {
	kv := map[string]string{}
	for _, line := range strings.Split(out, "\n") {
		if k, v, ok := strings.Cut(strings.TrimSpace(line), "="); ok {
			kv[k] = v
		}
	}
	var info UnitInfo
	if kv["ActiveState"] != "active" && kv["ActiveState"] != "reloading" {
		return info
	}
	info.PID, _ = strconv.Atoi(kv["MainPID"])
	if t, err := time.Parse("Mon 2006-01-02 15:04:05 MST", kv["ActiveEnterTimestamp"]); err == nil {
		info.Since = t.Unix()
	}
	// "[not set]" (or the largest number on older versions) means the memory of the unit is not counted
	if n, err := strconv.ParseUint(kv["MemoryCurrent"], 10, 64); err == nil && n != ^uint64(0) {
		info.Memory = n
	}
	return info
}

func svcInfo(ctx context.Context, raw json.RawMessage, _ bool) (any, error) {
	var p struct{ Unit string }
	if err := json.Unmarshal(raw, &p); err != nil || !unitRe.MatchString(p.Unit) {
		return nil, errors.New("invalid unit")
	}
	cmd := exec.CommandContext(ctx, "systemctl", "--no-pager", "show", "-p", "ActiveState", "-p", "MainPID", "-p", "ActiveEnterTimestamp", "-p", "MemoryCurrent", p.Unit) //nolint:gosec // the unit is validated above
	cmd.Env = append(os.Environ(), "TZ=UTC", "LC_ALL=C")
	out, err := cmd.Output()
	if err != nil {
		return nil, errors.New("systemctl show failed")
	}
	return parseUnitShow(string(out)), nil
}
