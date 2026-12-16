package server

// Moving devices to another Linager server (docs/ru/migration.md). The application is the go-between: it takes the
// passports of the devices from the source, hands them to the target, which then expects those agent keys, and tells the
// source to send the agents there. This file is the source and the target as the application sees them; the part the
// agents talk to is migration_agent.go.

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/bolgov0zero/linager/internal/pki"
	"github.com/bolgov0zero/linager/internal/protocol"
	"github.com/bolgov0zero/linager/internal/release"
	"github.com/bolgov0zero/linager/internal/version"
	"github.com/bolgov0zero/linager/server/store"
)

const (
	migrationTTL  = 30 * 24 * time.Hour // how long a device that is not connected is waited for
	maxMigrate    = 500                 // devices of one request
	maxMigrateReq = 8 << 20             // bytes of a request with passports
)

// supportsMigrate reports whether an agent of this version moves to another server (a build without a number is taken
// for a current one, as for the change of the port).
func supportsMigrate(v string) bool {
	p := release.ParseVersion(v)
	if !p.Valid {
		return v != ""
	}
	return release.Compare(p, release.ParseVersion(protocol.MigrateMinAgent)) >= 0
}

// sendMigrate tells a connected agent to move; an agent that is away gets the command when it connects.
func sendMigrate(ctx context.Context, hub *Hub, j *store.MigrationJob) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_ = hub.Send(ctx, j.ServerID, protocol.TypeMigrate, protocol.Migrate{ID: j.Attempt, Address: j.Address, Fingerprint: j.Fingerprint, History: j.History})
}

// removeMigrated takes away a device that now lives on the target. Nothing is told to uninstall: the agent is the same
// one, it only left.
func removeMigrated(ctx context.Context, db *store.Store, hub *Hub, metrics *Metrics, live *Live, j *store.MigrationJob) error {
	// the caller may be the connection of this very agent: the kick below ends its context, the work goes on
	ctx = context.WithoutCancel(ctx)
	if err := db.DeleteServer(ctx, j.ServerID); err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}
	hub.Kick(j.ServerID)
	metrics.Forget(j.ServerID)
	if _, err := db.SetMigrationState(ctx, j.ServerID, j.Attempt, "done", ""); err != nil {
		return err
	}
	if live != nil {
		live.Publish("dashboard", map[string]any{})
	}
	return db.WriteAudit(ctx, store.Audit{Actor: j.CreatedBy, Action: "server.migrate.done", TargetType: "server", TargetID: j.ServerID, TargetName: j.Name,
		Result: "ok", Details: map[string]any{"target": j.Target, "address": j.Address}})
}

func decodeMigration(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxMigrateReq)).Decode(v); err != nil {
		jsonErr(w, http.StatusBadRequest, "bad request")
		return false
	}
	return true
}

// retentionDays is how long each rolled-up tier is kept, in days.
func (a *Admin) retentionDays(ctx context.Context) map[string]int {
	out := map[string]int{}
	m, err := a.DB.MetricsSettings(ctx)
	if err != nil {
		m = store.DefaultMetricsSettings()
	}
	for _, t := range store.Tiers {
		if t.Name != "raw" {
			out[t.Name] = int(m.Keep(t) / (24 * time.Hour))
		}
	}
	return out
}

func (a *Admin) historyBytes(ctx context.Context, serverID string) int64 {
	var total int64
	for _, t := range store.Tiers {
		n, err := a.DB.HistoryCount(ctx, serverID, t)
		if err != nil {
			continue
		}
		row := int64(aggRowBytes)
		if t.Name == "raw" {
			row = rawRowBytes
		}
		total += n * row
	}
	return total
}

/* ---------- the source ---------- */

type migrationDevice struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	OS           string `json:"os"`
	AgentVersion string `json:"agent_version"`
	Online       bool   `json:"online"`
	// Block says why the device cannot move now: "agent_old", "pending_change", "updating", "migrating".
	Block        string          `json:"block"`
	HistoryBytes int64           `json:"history_bytes"`
	Passport     *store.Passport `json:"passport"`
}

func (a *Admin) migrationBlock(ctx context.Context, srv *store.Server) string {
	if !supportsMigrate(srv.AgentVersion) {
		return "agent_old"
	}
	if j, err := a.DB.MigrationJob(ctx, srv.ID); err == nil && j.Active() {
		return "migrating"
	}
	b, err := a.DB.PendingMigrationBlock(ctx, srv.ID)
	if err != nil {
		return ""
	}
	return b
}

// migrationManifest is what the application needs to know about the chosen devices before it moves them.
func (a *Admin) migrationManifest(w http.ResponseWriter, r *http.Request, _ *store.User) {
	var req struct {
		IDs []string `json:"ids"`
	}
	if !decodeMigration(w, r, &req) {
		return
	}
	if len(req.IDs) == 0 || len(req.IDs) > maxMigrate {
		jsonErr(w, http.StatusUnprocessableEntity, "choose from 1 to 500 devices")
		return
	}
	out := []migrationDevice{}
	for _, id := range req.IDs {
		srv, err := a.DB.ServerByID(r.Context(), id)
		if err != nil {
			continue // deleted a moment ago
		}
		p, err := a.DB.PassportOf(r.Context(), srv.ID)
		if err != nil {
			a.Log.Error("passport", "server", srv.Name, "err", err)
			jsonErr(w, http.StatusInternalServerError, "internal error")
			return
		}
		out = append(out, migrationDevice{ID: srv.ID, Name: srv.Name, OS: srv.OS, AgentVersion: srv.AgentVersion, Online: a.Hub.Online(srv.ID),
			Block: a.migrationBlock(r.Context(), srv), HistoryBytes: a.historyBytes(r.Context(), srv.ID), Passport: p})
	}
	writeJSON(w, http.StatusOK, map[string]any{"devices": out, "retention": a.retentionDays(r.Context()), "min_agent": protocol.MigrateMinAgent})
}

type migrationView struct {
	*store.MigrationJob
	Online bool `json:"online"`
}

func (a *Admin) migrationsList(w http.ResponseWriter, r *http.Request, _ *store.User) {
	jobs, err := a.DB.MigrationJobs(r.Context())
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	out := []migrationView{}
	for _, j := range jobs {
		out = append(out, migrationView{j, a.Hub.Online(j.ServerID)})
	}
	writeJSON(w, http.StatusOK, out)
}

func validTarget(address, fingerprint string) bool {
	h, p, err := net.SplitHostPort(address)
	return err == nil && h != "" && p != "" && len(address) <= 260 && len(fingerprint) >= 16 && len(fingerprint) <= 120
}

// migrationsStart records the jobs and tells the agents that are connected to go.
func (a *Admin) migrationsStart(w http.ResponseWriter, r *http.Request, u *store.User) {
	var req struct {
		Target      string   `json:"target"`
		TargetID    string   `json:"target_id"`
		Address     string   `json:"address"`
		Fingerprint string   `json:"fingerprint"`
		History     bool     `json:"history"`
		IDs         []string `json:"ids"`
	}
	if !decodeMigration(w, r, &req) {
		return
	}
	if !validTarget(req.Address, req.Fingerprint) || len(req.IDs) == 0 || len(req.IDs) > maxMigrate || len(req.Target) > 200 || len(req.TargetID) > 100 {
		jsonErr(w, http.StatusUnprocessableEntity, "bad request")
		return
	}
	if req.Fingerprint == pki.Fingerprint(a.Keys.DER()) {
		jsonErr(w, http.StatusUnprocessableEntity, "same_server")
		return
	}
	started, skipped := []string{}, map[string]string{}
	for _, id := range req.IDs {
		srv, err := a.DB.ServerByID(r.Context(), id)
		if err != nil {
			skipped[id] = "gone"
			continue
		}
		if b := a.migrationBlock(r.Context(), srv); b != "" {
			skipped[id] = b
			continue
		}
		j := &store.MigrationJob{ServerID: srv.ID, Attempt: newID(), Name: srv.Name, OS: srv.OS, Target: strings.TrimSpace(req.Target), TargetID: req.TargetID,
			Address: req.Address, Fingerprint: req.Fingerprint, History: req.History, CreatedBy: u.Login, ExpiresAt: time.Now().Add(migrationTTL), Pubkey: srv.AgentPubkey}
		if err := a.DB.SaveMigrationJob(r.Context(), j); err != nil {
			a.Log.Error("migration job", "err", err)
			jsonErr(w, http.StatusInternalServerError, "internal error")
			return
		}
		a.audit(r, u, "server.migrate.start", "server", srv.ID, srv.Name, "ok", map[string]any{"target": j.Target, "address": j.Address, "history": j.History})
		sendMigrate(r.Context(), a.Hub, j)
		started = append(started, srv.ID)
	}
	a.Live.Publish("dashboard", map[string]any{})
	writeJSON(w, http.StatusOK, map[string]any{"started": started, "skipped": skipped})
}

// cancelJob stops a move that has not happened yet; the source has the last word, so it works for an agent that is away.
func (a *Admin) cancelJob(r *http.Request, u *store.User, j *store.MigrationJob) error {
	ok, err := a.DB.SetMigrationState(r.Context(), j.ServerID, j.Attempt, "canceled", "")
	if err != nil || !ok {
		return err
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	_ = a.Hub.Send(ctx, j.ServerID, protocol.TypeMigrateCancel, protocol.MigrateID{ID: j.Attempt})
	a.audit(r, u, "server.migrate.cancel", "server", j.ServerID, j.Name, "ok", map[string]any{"target": j.Target})
	return nil
}

// migrationCancel cancels the move of one device, or forgets a finished one.
func (a *Admin) migrationCancel(w http.ResponseWriter, r *http.Request, u *store.User) {
	j, err := a.DB.MigrationJob(r.Context(), r.PathValue("id"))
	if err != nil {
		jsonErr(w, http.StatusNotFound, "not found")
		return
	}
	if j.State == "switching" { // the agent has been told to go: too late
		jsonErr(w, http.StatusConflict, "too_late")
		return
	}
	if j.Active() {
		err = a.cancelJob(r, u, j)
	} else {
		err = a.DB.DeleteMigrationJob(r.Context(), j.ServerID)
	}
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	a.Live.Publish("dashboard", map[string]any{})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// migrationsCancel cancels every move that is still going; with ?finished=1 it forgets the ones that are over instead.
func (a *Admin) migrationsCancel(w http.ResponseWriter, r *http.Request, u *store.User) {
	jobs, err := a.DB.MigrationJobs(r.Context())
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	finished := r.URL.Query().Get("finished") == "1"
	for _, j := range jobs {
		switch {
		case finished && !j.Active():
			err = a.DB.DeleteMigrationJob(r.Context(), j.ServerID)
		case !finished && j.Active() && j.State != "switching":
			err = a.cancelJob(r, u, j)
		default:
			continue
		}
		if err != nil {
			jsonErr(w, http.StatusInternalServerError, "internal error")
			return
		}
	}
	a.Live.Publish("dashboard", map[string]any{})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// migrationRetry starts a failed or canceled move again, at the same address or another one.
func (a *Admin) migrationRetry(w http.ResponseWriter, r *http.Request, u *store.User) {
	var req struct {
		Address     string `json:"address"`
		Fingerprint string `json:"fingerprint"`
	}
	if !decode(w, r, &req) {
		return
	}
	j, err := a.DB.MigrationJob(r.Context(), r.PathValue("id"))
	if err != nil {
		jsonErr(w, http.StatusNotFound, "not found")
		return
	}
	srv, err := a.DB.ServerByID(r.Context(), j.ServerID)
	if err != nil || j.State == "done" {
		jsonErr(w, http.StatusConflict, "the device is not here any more")
		return
	}
	if req.Address != "" {
		j.Address, j.Fingerprint = req.Address, req.Fingerprint
	}
	if !validTarget(j.Address, j.Fingerprint) {
		jsonErr(w, http.StatusUnprocessableEntity, "bad request")
		return
	}
	if !supportsMigrate(srv.AgentVersion) {
		jsonErr(w, http.StatusConflict, "agent_old")
		return
	}
	j.Attempt, j.CreatedBy, j.ExpiresAt = newID(), u.Login, time.Now().Add(migrationTTL)
	if err := a.DB.SaveMigrationJob(r.Context(), j); err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	a.audit(r, u, "server.migrate.start", "server", srv.ID, srv.Name, "ok", map[string]any{"target": j.Target, "address": j.Address, "history": j.History})
	sendMigrate(r.Context(), a.Hub, j)
	a.Live.Publish("dashboard", map[string]any{})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// migrationFinish ends a move the source did not hear the end of: the application saw the device arrive at the target.
func (a *Admin) migrationFinish(w http.ResponseWriter, r *http.Request, _ *store.User) {
	j, err := a.DB.MigrationJob(r.Context(), r.PathValue("id"))
	if err != nil {
		jsonErr(w, http.StatusNotFound, "not found")
		return
	}
	if j.State != "switching" || a.Hub.Online(j.ServerID) {
		jsonErr(w, http.StatusConflict, "the device has not left yet")
		return
	}
	if err := removeMigrated(r.Context(), a.DB, a.Hub, a.Metrics, a.Live, j); err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

/* ---------- the target ---------- */

// targetIdentity is where the agents reach this server and how they know it.
func (a *Admin) targetIdentity(r *http.Request) map[string]any {
	port := a.agentPort()
	ext, loc := joinHosts(a.Cfg, r.Host)
	join := func(h string) string {
		if h == "" {
			return ""
		}
		return net.JoinHostPort(h, port)
	}
	id, name := a.DB.ServerIdentity(r.Context())
	return map[string]any{"id": id, "name": name, "version": version.Version, "fingerprint": pki.Fingerprint(a.Keys.DER()),
		"addresses": map[string]string{"external": join(ext), "local": join(loc)}}
}

// incomingCheck answers what the window of the move shows about the target.
func (a *Admin) incomingCheck(w http.ResponseWriter, r *http.Request, _ *store.User) {
	var req struct {
		Devices []struct {
			Pubkey []byte   `json:"pubkey"`
			Folder []string `json:"folder"`
			Tags   []string `json:"tags"`
		} `json:"devices"`
	}
	if !decodeMigration(w, r, &req) {
		return
	}
	out := a.targetIdentity(r)
	here := [][]byte{}
	var folders [][]string
	var tags []string
	servers, err := a.DB.Servers(r.Context())
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	known := map[string]bool{}
	for _, s := range servers {
		known[string(s.AgentPubkey)] = true
	}
	for _, d := range req.Devices {
		if known[string(d.Pubkey)] {
			here = append(here, d.Pubkey)
		}
		folders = append(folders, d.Folder)
		tags = append(tags, d.Tags...)
	}
	sharedF, sharedT, err := a.DB.SharedPlaces(r.Context(), folders, tags)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	var free uint64
	if a.Disk != nil {
		if du, ok := a.Disk(); ok {
			free = du.Avail
		}
	}
	out["here"], out["shared_folders"], out["shared_tags"] = here, sharedF, sharedT
	out["disk_free"], out["history_paused"], out["retention"] = free, a.Metrics.Paused(), a.retentionDays(r.Context())
	writeJSON(w, http.StatusOK, out)
}

func validPassport(p *store.Passport) bool {
	short := func(s string, n int) bool { return len(s) <= n }
	if len(p.Pubkey) != 32 || p.Name == "" || !short(p.Name, 300) || !short(p.Hostname, 253) || !short(p.Address, 100) || !short(p.OS, 200) ||
		!short(p.AgentVersion, 50) || !short(p.Note, 100_000) || !short(p.ProxyAllow, 10_000) || !short(p.Autorun, 10_000) ||
		len(p.Folder) > store.MaxGroupDepth || len(p.Tags) > 100 || len(p.Ignored) > 500 || len(p.Resources) > 200 || len(p.Assistant) > 4096 {
		return false
	}
	for _, f := range p.Folder {
		if !short(f, 200) {
			return false
		}
	}
	for _, t := range p.Tags {
		if strings.TrimSpace(t.Name) == "" || !short(t.Name, 200) {
			return false
		}
	}
	for _, r := range p.Resources {
		if r.Name == "" || !short(r.Name, 300) || !short(r.Icon, 100) || r.Address == "" || !short(r.Address, 2000) || len(r.Folder) > store.MaxGroupDepth ||
			(r.Kind != "web" && r.Kind != "tcp") || (r.TLSMode != "off" && r.TLSMode != "pin" && r.TLSMode != "verify") || r.LocalPort < 0 || r.LocalPort > 65535 {
			return false
		}
	}
	return true
}

// incomingExpect remembers the devices that are going to come.
func (a *Admin) incomingExpect(w http.ResponseWriter, r *http.Request, u *store.User) {
	var req struct {
		Devices []*store.Passport `json:"devices"`
		// FolderSet: put them all into FolderID (nil: no folder) instead of the folders of the source.
		FolderSet bool   `json:"folder_set"`
		FolderID  *int64 `json:"folder_id"`
	}
	if !decodeMigration(w, r, &req) {
		return
	}
	if len(req.Devices) == 0 || len(req.Devices) > maxMigrate {
		jsonErr(w, http.StatusUnprocessableEntity, "choose from 1 to 500 devices")
		return
	}
	for _, p := range req.Devices {
		if p == nil || !validPassport(p) {
			jsonErr(w, http.StatusUnprocessableEntity, "bad passport")
			return
		}
	}
	if req.FolderSet && req.FolderID != nil {
		if _, err := a.DB.GroupName(r.Context(), *req.FolderID); err != nil {
			jsonErr(w, http.StatusUnprocessableEntity, "unknown group")
			return
		}
	}
	accepted := [][]byte{}
	for _, p := range req.Devices {
		p.FolderSet, p.FolderID = req.FolderSet, req.FolderID
		switch err := a.DB.Expect(r.Context(), p, u.Login, migrationTTL); {
		case errors.Is(err, store.ErrAlreadyHere):
			continue
		case err != nil:
			a.Log.Error("expect a device", "err", err)
			jsonErr(w, http.StatusInternalServerError, "internal error")
			return
		}
		a.audit(r, u, "server.migrate.expect", "server", "", p.Name, "ok", nil)
		accepted = append(accepted, p.Pubkey)
	}
	out := a.targetIdentity(r)
	out["accepted"] = accepted
	writeJSON(w, http.StatusOK, out)
}

func (a *Admin) incomingList(w http.ResponseWriter, r *http.Request, _ *store.User) {
	out, err := a.DB.IncomingList(r.Context())
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// incomingDrop forgets devices that are not going to come; one that already came is not touched.
func (a *Admin) incomingDrop(w http.ResponseWriter, r *http.Request, _ *store.User) {
	var req struct {
		Pubkeys [][]byte `json:"pubkeys"`
	}
	if !decodeMigration(w, r, &req) {
		return
	}
	for _, k := range req.Pubkeys {
		e, err := a.DB.ExpectedByKey(r.Context(), k)
		if err != nil || e.Arrived {
			continue
		}
		if err := a.DB.DropExpected(r.Context(), k); err != nil {
			jsonErr(w, http.StatusInternalServerError, "internal error")
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
