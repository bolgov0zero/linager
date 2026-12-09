//go:build !windows

package agent

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Logic of the macOS agent that does not call macOS: the texts of ps, launchctl, softwareupdate and log, and the files
// of launchd. It is compiled and tested on every unix platform.

// The launchd jobs of the agent: the service and the one-shot job that puts the old binary back after a failed update.
const (
	macServiceLabel  = "app.linager.agent"
	macRollbackLabel = "app.linager.agent.rollback"
	macRestartLabel  = "app.linager.agent.restart"
)

// ---- launchd ----

type launchdJob struct {
	Label string
	Args  []string
	// KeepAlive starts the job again after it failed; a clean exit (status 0) is not restarted.
	KeepAlive bool
	// Log receives the standard output and the standard error of the job.
	Log string
}

var xmlEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&apos;")

// plist is the property list of the job.
func (j launchdJob) plist() string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">` + "\n")
	b.WriteString("<plist version=\"1.0\">\n<dict>\n")
	str := func(k, v string) {
		fmt.Fprintf(&b, "\t<key>%s</key>\n\t<string>%s</string>\n", k, xmlEscaper.Replace(v))
	}
	str("Label", j.Label)
	b.WriteString("\t<key>ProgramArguments</key>\n\t<array>\n")
	for _, a := range j.Args {
		fmt.Fprintf(&b, "\t\t<string>%s</string>\n", xmlEscaper.Replace(a))
	}
	b.WriteString("\t</array>\n\t<key>RunAtLoad</key>\n\t<true/>\n")
	if j.KeepAlive {
		b.WriteString("\t<key>KeepAlive</key>\n\t<dict>\n\t\t<key>SuccessfulExit</key>\n\t\t<false/>\n\t</dict>\n")
		b.WriteString("\t<key>ThrottleInterval</key>\n\t<integer>10</integer>\n")
	}
	// a service that answers people: the system must not slow it down as a background job
	str("ProcessType", "Interactive")
	if j.Log != "" {
		str("StandardOutPath", j.Log)
		str("StandardErrorPath", j.Log)
	}
	b.WriteString("</dict>\n</plist>\n")
	return b.String()
}

// restartScript loads the job of the agent again. It is not `launchctl kickstart -k`: after the program of the job was replaced
// launchd may keep a record of the old one and then refuse to start the new one for good ("Unable to get updated LWCR", status 78),
// and only loading the job again makes a new record. It runs as a job of its own, so that ending the agent does not end it.
func restartScript(plist, ownPlist string) string {
	return "sleep 1; launchctl bootout system/" + macServiceLabel + "; sleep 1; launchctl bootstrap system '" + plist + "'; rm -f '" + ownPlist +
		"'; launchctl bootout system/" + macRestartLabel
}

// launchdState reads the state of `launchctl print system/<label>`: "running", "waiting" and so on.
func launchdState(out string) (state string, pid int) {
	for _, line := range strings.Split(out, "\n") {
		// only the keys of the job itself (one tab deep), not those of its sections
		if !strings.HasPrefix(line, "\t") || strings.HasPrefix(line, "\t\t") {
			continue
		}
		k, v, ok := strings.Cut(strings.TrimSpace(line), " = ")
		if !ok {
			continue
		}
		switch k {
		case "state":
			state = v
		case "pid":
			pid, _ = strconv.Atoi(v)
		}
	}
	return state, pid
}

// ---- services ----

// macLabelRe is the label of a launchd job.
var macLabelRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9:_.@-]{0,199}$`)

type launchEntry struct {
	pid    int
	status int // the status of the last exit; a negative number is the signal that ended the job
}

// parseLaunchctlList reads `launchctl list`: "PID<tab>Status<tab>Label".
func parseLaunchctlList(out string) map[string]launchEntry {
	m := map[string]launchEntry{}
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) != 3 || !macLabelRe.MatchString(f[2]) {
			continue
		}
		// jobs that the system makes for each application and for its own bookkeeping are not services
		if strings.HasPrefix(f[2], "application.") || strings.Contains(f[2], ".0x") || strings.HasPrefix(f[2], "0x") {
			continue
		}
		status, err := strconv.Atoi(f[1])
		if err != nil {
			continue // the header
		}
		e := launchEntry{status: status}
		e.pid, _ = strconv.Atoi(f[0]) // "-": not running
		m[f[2]] = e
	}
	return m
}

// parseLaunchctlDisabled reads `launchctl print-disabled system`: `"label" => disabled` (older systems: `=> true`).
func parseLaunchctlDisabled(out string) map[string]bool {
	m := map[string]bool{}
	for _, line := range strings.Split(out, "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(line), "=>")
		if !ok {
			continue
		}
		label := strings.Trim(strings.TrimSpace(k), `"`)
		switch strings.TrimSpace(v) {
		case "disabled", "true":
			m[label] = true
		case "enabled", "false":
			m[label] = false
		}
	}
	return m
}

// macUnits joins what launchd has loaded with the property lists of the daemons installed by programs (own maps a
// label to the path of its file in /Library/LaunchDaemons). A program's daemon that is not running and ended with an
// error is a failed service; the system's own daemons start on demand and end in many ways, so they never are.
func macUnits(list map[string]launchEntry, disabled map[string]bool, own map[string]string) []Unit {
	labels := map[string]bool{}
	for l := range list {
		labels[l] = true
	}
	for l := range own {
		labels[l] = true
	}
	out := make([]Unit, 0, len(labels))
	for l := range labels {
		e, loaded := list[l]
		u := Unit{Name: l, Description: own[l], Active: "inactive", Sub: "not loaded", Enabled: "enabled"}
		switch {
		case loaded && e.pid > 0:
			u.Active, u.Sub = "active", "running"
		case loaded && own[l] != "" && e.status > 0:
			u.Active, u.Sub = "failed", "exit "+strconv.Itoa(e.status)
		case loaded:
			u.Sub = "waiting"
		}
		if disabled[l] {
			u.Enabled = "disabled"
		}
		out = append(out, u)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// ---- processes ----

// parsePS reads `ps -axww -o pid=,uid=,pcpu=,rss=,state=,command=`: the memory is in KiB.
func parsePS(out string, memTotal uint64, user func(uint32) string) []ProcInfo {
	var list []ProcInfo
	for _, line := range strings.Split(out, "\n") {
		rest := line
		next := func() string {
			rest = strings.TrimLeft(rest, " ")
			i := strings.IndexByte(rest, ' ')
			if i < 0 {
				v := rest
				rest = ""
				return v
			}
			v := rest[:i]
			rest = rest[i:]
			return v
		}
		pid, err1 := strconv.Atoi(next())
		uid, err2 := strconv.ParseUint(next(), 10, 32)
		cpu, err3 := strconv.ParseFloat(strings.Replace(next(), ",", ".", 1), 64)
		rss, err4 := strconv.ParseUint(next(), 10, 64)
		state := next()
		cmd := strings.TrimSpace(rest)
		if err1 != nil || err2 != nil || err3 != nil || err4 != nil || cmd == "" {
			continue
		}
		p := ProcInfo{PID: pid, User: user(uint32(uid)), CPU: cpu, RSS: rss * 1024, State: state[:min(1, len(state))], Cmd: cmd}
		if memTotal > 0 {
			p.MemPct = float64(p.RSS) / float64(memTotal) * 100
		}
		list = append(list, p)
	}
	return list
}

// parsePSStart reads `ps -o rss=,lstart= -p <pid>` taken with LC_ALL=C and TZ=UTC: "  5120 Tue Dec  8 10:11:12 2026".
func parsePSStart(out string) (rss uint64, since int64) {
	f := strings.Fields(out)
	if len(f) != 6 {
		return 0, 0
	}
	n, _ := strconv.ParseUint(f[0], 10, 64)
	if t, err := time.Parse("Mon Jan 2 15:04:05 2006", strings.Join(f[1:], " ")); err == nil {
		since = t.Unix()
	}
	return n * 1024, since
}

// ---- software updates ----

// MacUpdate is one update that `softwareupdate` offers.
type MacUpdate struct {
	Label       string `json:"label"`
	Title       string `json:"title"`
	Version     string `json:"version"`
	Size        uint64 `json:"size"` // bytes, 0 when not told
	Recommended bool   `json:"recommended"`
	Restart     bool   `json:"restart"`
}

// parseSoftwareUpdate reads `softwareupdate --list`: a line "* Label: ..." and a line of "Key: value," below it.
func parseSoftwareUpdate(out string) []MacUpdate {
	list := []MacUpdate{}
	for _, line := range strings.Split(out, "\n") {
		t := strings.TrimSpace(line)
		if label, ok := strings.CutPrefix(t, "* Label: "); ok {
			list = append(list, MacUpdate{Label: label, Title: label})
			continue
		}
		if len(list) == 0 || !strings.HasPrefix(t, "Title: ") {
			continue
		}
		u := &list[len(list)-1]
		for _, part := range strings.Split(t, ", ") {
			k, v, ok := strings.Cut(strings.TrimSuffix(strings.TrimSpace(part), ","), ": ")
			if !ok {
				continue
			}
			switch k {
			case "Title":
				u.Title = v
			case "Version":
				u.Version = v
			case "Size":
				// "123456KiB" (older systems: "123456K")
				if n, err := strconv.ParseUint(strings.TrimRight(v, "KiB"), 10, 64); err == nil {
					u.Size = n * 1024
				}
			case "Recommended":
				u.Recommended = v == "YES"
			case "Action":
				u.Restart = v == "restart"
			}
		}
	}
	return list
}

// ---- journal ----

// macLogPredicate is the filter of `log show` and `log stream` for what the panel asks: a program or a subsystem, the
// kernel, and the priority of syslog (3 and below: errors only). The unit is checked by logUnitRe before.
func macLogPredicate(unit, priority string, kernel bool) string {
	var parts []string
	if kernel {
		parts = append(parts, "processID == 0")
	}
	if unit != "" {
		op := "=="
		if strings.Contains(unit, "*") {
			op = "LIKE"
		}
		parts = append(parts, fmt.Sprintf(`(process %s "%s" OR subsystem %s "%s")`, op, unit, op, unit))
	}
	if v, err := strconv.Atoi(priority); err == nil && v >= 0 && v <= 3 {
		parts = append(parts, "(messageType == error OR messageType == fault)")
	}
	return strings.Join(parts, " AND ")
}

// ---- disks ----

// macMountShown says whether a mounted volume is shown: the start disk and the volumes of /Volumes that can be
// written and that Finder shows. The other volumes of the start disk (/System/Volumes/..., Recovery) share its space
// and are not listed.
func macMountShown(mount, fstype string, readOnly, hidden bool) bool {
	switch fstype {
	case "devfs", "autofs", "nullfs":
		return false
	}
	if mount == "/" {
		return true
	}
	return strings.HasPrefix(mount, "/Volumes/") && !readOnly && !hidden
}
