package server

import (
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/bolgov0zero/linager/internal/protocol"
	"github.com/bolgov0zero/linager/server/store"
)

// The virtual machines of a hypervisor host (the agent module "virt": Proxmox VE or Hyper-V). The agent checks the
// values themselves; here are the rights, the confirmations and the audit log.

func (a *Admin) virtList(w http.ResponseWriter, r *http.Request, _ *store.User) {
	s := a.serverOr404(w, r)
	if s == nil {
		return
	}
	data, err := a.Hub.Call(r.Context(), s.ID, "virt", "list", nil, false, 60*time.Second)
	var ae *AgentError
	if errors.As(err, &ae) && ae.Msg == protocol.ErrModuleDisabled { // not a hypervisor
		writeJSON(w, http.StatusOK, map[string]any{"available": false, "nodes": []any{}, "machines": []any{}})
		return
	}
	if err != nil {
		callErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(data)
}

func (a *Admin) virtInfo(w http.ResponseWriter, r *http.Request, _ *store.User) {
	q := r.URL.Query()
	a.proxyCall(w, r, "virt", "info", map[string]string{"id": r.PathValue("vid"), "kind": q.Get("kind"), "node": q.Get("node")}, 60*time.Second)
}

// virtBody is what the application sends with an action; Name is the name of the machine, for the audit log only.
type virtBody struct {
	Kind        string `json:"kind"`
	Node        string `json:"node"`
	Machine     string `json:"machine"`
	Confirm     bool   `json:"confirm"`
	Force       bool   `json:"force"`
	Name        string `json:"name"` // the name of a new snapshot
	Description string `json:"description"`
	Memory      bool   `json:"memory"`
	First       bool   `json:"first"`
	Start       bool   `json:"start"`
}

// virtRun reads the request, asks for the confirmation where it is needed, calls the agent and writes the audit log.
func (a *Admin) virtRun(w http.ResponseWriter, r *http.Request, u *store.User, command, audit string, confirm bool, params map[string]any, details map[string]any) {
	s := a.serverOr404(w, r)
	if s == nil {
		return
	}
	var req virtBody
	if !decode(w, r, &req) {
		return
	}
	if confirm && !req.Confirm {
		needConfirm(w)
		return
	}
	id := r.PathValue("vid")
	call := map[string]any{"id": id, "kind": req.Kind, "node": req.Node}
	for k, v := range params {
		call[k] = v
	}
	switch command {
	case "action":
		call["force"] = req.Force
	case "snapshot":
		call["name"], call["description"], call["memory"] = req.Name, req.Description, req.Memory
		details["snapshot"] = req.Name
	case "rollback":
		call["first"], call["start"] = req.First, req.Start
	}
	data, err := a.Hub.Call(r.Context(), s.ID, "virt", command, call, confirm, 60*time.Second)
	result := "ok"
	if err != nil {
		result = "failed"
		details["error"] = err.Error()
	}
	details["machine"], details["node"], details["kind"] = id, req.Node, req.Kind
	if name := []rune(req.Machine); len(name) > 0 {
		details["name"] = string(name[:min(len(name), 100)])
	}
	a.audit(r, u, audit, "server", s.ID, s.Name, result, details)
	if err != nil {
		callErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(data) //nolint:gosec // the JSON of the agent, with its content type
}

func (a *Admin) virtAction(w http.ResponseWriter, r *http.Request, u *store.User) {
	action := r.PathValue("action")
	if !slices.Contains([]string{"start", "shutdown", "reboot", "stop", "reset", "resume", "pause", "save"}, action) {
		jsonErr(w, http.StatusNotFound, "not found")
		return
	}
	confirm := slices.Contains([]string{"shutdown", "reboot", "stop", "reset"}, action)
	a.virtRun(w, r, u, "action", "virt.machine."+action, confirm, map[string]any{"action": action}, map[string]any{})
}

func (a *Admin) virtSnapshotCreate(w http.ResponseWriter, r *http.Request, u *store.User) {
	a.virtRun(w, r, u, "snapshot", "virt.snapshot.create", false, nil, map[string]any{})
}

func (a *Admin) virtSnapshotRollback(w http.ResponseWriter, r *http.Request, u *store.User) {
	sid := r.PathValue("sid")
	a.virtRun(w, r, u, "rollback", "virt.snapshot.rollback", true, map[string]any{"snapshot": sid}, map[string]any{"snapshot": sid})
}

func (a *Admin) virtSnapshotDelete(w http.ResponseWriter, r *http.Request, u *store.User) {
	sid := r.PathValue("sid")
	a.virtRun(w, r, u, "deleteSnapshot", "virt.snapshot.delete", true, map[string]any{"snapshot": sid}, map[string]any{"snapshot": sid})
}
