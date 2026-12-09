package server

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"

	"github.com/bolgov0zero/linager/server/store"
)

// The warnings: which problems of a device put it among the "Problem" ones. It is one setting of the server, so every client (the
// application, the tray, the iPhone and the Android application) lists the same devices. The server decides: every card of the
// dashboard carries `problems`, the kinds of trouble the device has among those that count.

const warnSettingKey = "warnings.kinds"

// warnKinds are all the kinds of trouble, in the order they are listed. The limits are those of the colours on the dashboard.
var warnKinds = []string{"cpu", "mem", "disk", "svc", "reboot", "upd", "img", "agent", "off"}

// warnDefault is what counts when nothing is stored: what the dashboard has always counted.
var warnDefault = []string{"cpu", "mem", "disk", "svc", "reboot", "upd"}

const (
	warnCPU     = 75.0 // percent of the processor
	warnMem     = 85.0 // percent of the memory
	warnDisk    = 80.0 // percent of the disk
	warnUpdates = 10   // updates waiting
	warnImages  = 5    // Docker images with a newer version
)

func warnSet(list []string) map[string]bool {
	on := map[string]bool{}
	for _, k := range list {
		if slices.Contains(warnKinds, k) {
			on[k] = true
		}
	}
	return on
}

// warnOn is the set of the kinds that count now.
func (a *Admin) warnOn(ctx context.Context) map[string]bool {
	raw := a.DB.Setting(ctx, warnSettingKey)
	if raw == "" {
		return warnSet(warnDefault)
	}
	var list []string
	if err := json.Unmarshal([]byte(raw), &list); err != nil {
		return warnSet(warnDefault)
	}
	return warnSet(list)
}

// warnList is the kinds of an `on` set in the order of warnKinds.
func warnList(on map[string]bool) []string {
	out := []string{}
	for _, k := range warnKinds {
		if on[k] {
			out = append(out, k)
		}
	}
	return out
}

// problemsOf lists the kinds of trouble a device has among those that count. agent is the state of its agent ("available" or
// "unsupported" when a newer one is out). A device that is not connected has no trouble but that: nothing else about it is known.
func problemsOf(c serverCard, on map[string]bool, agent string) []string {
	out := []string{}
	if !c.Online {
		if on["off"] {
			out = append(out, "off")
		}
		return out
	}
	if s := c.Sample; s != nil {
		for _, p := range []struct {
			kind string
			bad  bool
		}{
			{"cpu", s.CPU > warnCPU}, {"mem", s.MemPct > warnMem}, {"disk", s.DiskPct > warnDisk}, {"svc", s.FailedServices > 0},
			{"reboot", s.RebootRequired}, {"upd", s.Updates >= warnUpdates}, {"img", s.ImageUpdates >= warnImages},
		} {
			if p.bad && on[p.kind] {
				out = append(out, p.kind)
			}
		}
	}
	if on["agent"] && (agent == "available" || agent == "unsupported") {
		out = append(out, "agent")
	}
	// keep the order of warnKinds whatever the order above
	slices.SortFunc(out, func(x, y string) int { return slices.Index(warnKinds, x) - slices.Index(warnKinds, y) })
	return out
}

type warningsBody struct {
	Kinds   []string `json:"kinds"`   // what counts
	All     []string `json:"all"`     // every kind there is
	Default []string `json:"default"` // what counts on a new installation
}

func (a *Admin) warningsGet(w http.ResponseWriter, r *http.Request, _ *store.User) {
	writeJSON(w, http.StatusOK, warningsBody{Kinds: warnList(a.warnOn(r.Context())), All: warnKinds, Default: warnDefault})
}

func (a *Admin) warningsPut(w http.ResponseWriter, r *http.Request, u *store.User) {
	var req struct {
		Kinds []string `json:"kinds"`
	}
	if !decode(w, r, &req) {
		return
	}
	for _, k := range req.Kinds {
		if !slices.Contains(warnKinds, k) {
			jsonErr(w, http.StatusUnprocessableEntity, "unknown kind of trouble: "+k)
			return
		}
	}
	was := warnList(a.warnOn(r.Context()))
	to := warnList(warnSet(req.Kinds))
	b, _ := json.Marshal(to)
	if err := a.DB.SetSetting(r.Context(), warnSettingKey, string(b)); err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	a.audit(r, u, "warnings.settings", "system", "", "", "ok", map[string]any{"from": was, "to": to})
	// every open window asks for the dashboard again: the lists change at once
	a.Live.Publish("dashboard", map[string]any{})
	a.warningsGet(w, r, u)
}
