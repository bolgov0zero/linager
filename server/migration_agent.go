package server

// The part of a migration the agents talk to, on the agent port. The source hands out the history (export) and hears the
// states; the target registers the expected agents, takes the history and makes the device when the agent connects.

import (
	"compress/gzip"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/bolgov0zero/linager/internal/config"
	"github.com/bolgov0zero/linager/internal/protocol"
	"github.com/bolgov0zero/linager/server/store"
)

const (
	historyPiece    = 4000     // rows of one piece
	maxHistoryBytes = 16 << 20 // of one piece, compressed or not
)

// historyOrder is the order of the tiers in an export: the finest last, so that the gap at the switch is the smallest.
var historyOrder = []string{"1h", "15m", "5m", "1m", "raw"}

// historyChunk is one piece of an export: events, or rows of a tier.
type historyChunk struct {
	Events []store.HistoryEvent `json:"events,omitempty"`
	Rows   *store.HistoryRows   `json:"rows,omitempty"`
}

// agentFrom is the agent of the client certificate of a request.
func (a *AgentPort) agentFrom(r *http.Request) (string, ed25519.PublicKey, bool) {
	if r.TLS == nil || len(r.TLS.PeerCertificates) == 0 {
		return "", nil, false
	}
	id, _, err := a.Keys.VerifyAgentCert(r.TLS.PeerCertificates[0])
	if err != nil {
		return "", nil, false
	}
	pub, ok := r.TLS.PeerCertificates[0].PublicKey.(ed25519.PublicKey)
	return id, pub, ok
}

// migrateJoin registers an agent the target expects: it proves it holds the expected key and gets its certificate.
func (a *AgentPort) migrateJoin(w http.ResponseWriter, r *http.Request) {
	if !a.migrateL.Allow(remoteAddr(r).String()) {
		http.Error(w, "too many requests", http.StatusTooManyRequests)
		return
	}
	var req protocol.MigrateJoinRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(&req); err != nil || len(req.Pubkey) != ed25519.PublicKeySize {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if d := time.Since(time.Unix(req.TS, 0)); d > protocol.MaxSkew || d < -protocol.MaxSkew ||
		!ed25519.Verify(req.Pubkey, protocol.MigrateJoinSigningBytes(req.Pubkey, req.TS), req.Sig) {
		http.Error(w, "bad signature", http.StatusUnauthorized)
		return
	}
	e, err := a.DB.ExpectedByKey(r.Context(), req.Pubkey)
	if err != nil || e.Arrived {
		http.Error(w, "this device is not expected", http.StatusNotFound)
		return
	}
	life := a.CertLifetime
	if life == 0 {
		life = config.DefaultAgentCertLifetime
	}
	cert, err := a.Keys.CA().IssueAgentCert(req.Pubkey, e.ServerID, life)
	if err == nil {
		err = a.DB.MarkJoined(r.Context(), req.Pubkey)
	}
	if err != nil {
		a.Log.Error("migration: register", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, protocol.MigrateJoinResponse{ServerID: e.ServerID, CertPEM: string(cert), CmdPubkey: a.Keys.CmdPubkey})
}

// expectedOf is the expectation of the agent of a request: registered and not arrived yet.
func (a *AgentPort) expectedOf(w http.ResponseWriter, r *http.Request) (*store.Expected, ed25519.PublicKey, bool) {
	id, pub, ok := a.agentFrom(r)
	if !ok {
		http.Error(w, "client certificate required", http.StatusUnauthorized)
		return nil, nil, false
	}
	e, err := a.DB.ExpectedByKey(r.Context(), pub)
	if err != nil || e.ServerID != id || !e.Joined || e.Arrived {
		http.Error(w, "this device is not expected", http.StatusNotFound)
		return nil, nil, false
	}
	return e, pub, true
}

// migrateHello is the trial of the agent: the target takes its new certificate.
func (a *AgentPort) migrateHello(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := a.expectedOf(w, r); ok {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}
}

// migrateImport takes a piece of history of an expected device.
func (a *AgentPort) migrateImport(w http.ResponseWriter, r *http.Request) {
	e, _, ok := a.expectedOf(w, r)
	if !ok {
		return
	}
	if a.Metrics.Paused() {
		http.Error(w, "the disk is full", http.StatusInsufficientStorage)
		return
	}
	var body io.Reader = http.MaxBytesReader(w, r.Body, maxHistoryBytes)
	if r.Header.Get("Content-Encoding") == "gzip" {
		zr, err := gzip.NewReader(body)
		if err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		body = io.LimitReader(zr, maxHistoryBytes)
	}
	var c historyChunk
	if err := json.NewDecoder(body).Decode(&c); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	var err error
	switch {
	case c.Rows != nil:
		m, serr := a.DB.MetricsSettings(r.Context())
		if serr != nil {
			m = store.DefaultMetricsSettings()
		}
		t, known := store.TierByName(c.Rows.Tier)
		if !known {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		err = a.DB.WriteHistory(r.Context(), e.ServerID, c.Rows, time.Now().Add(-m.Keep(t)))
	case len(c.Events) > 0:
		var raw []byte
		if raw, err = json.Marshal(c.Events); err == nil {
			err = a.DB.HoldEvents(r.Context(), e.ServerID, raw)
		}
	}
	if err != nil {
		a.Log.Error("migration: history", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// migrateAbort throws away what an agent sent ahead: it is not coming.
func (a *AgentPort) migrateAbort(w http.ResponseWriter, r *http.Request) {
	e, _, ok := a.expectedOf(w, r)
	if !ok {
		return
	}
	if err := a.DB.DeleteHistory(r.Context(), e.ServerID); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	_ = a.DB.HoldEvents(r.Context(), e.ServerID, []byte("[]"))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// historyCursor is where an export stands: the tier (an index of historyOrder), the last time sent, and the counts.
type historyCursor struct {
	tier        int
	after       int64 // unix microseconds
	sent, total int64
}

func (c historyCursor) String() string {
	return strconv.Itoa(c.tier) + ":" + strconv.FormatInt(c.after, 10) + ":" + strconv.FormatInt(c.sent, 10) + ":" + strconv.FormatInt(c.total, 10)
}

func parseCursor(s string) (c historyCursor, ok bool) {
	p := strings.Split(s, ":")
	if len(p) != 4 {
		return c, false
	}
	var n [4]int64
	for i, v := range p {
		x, err := strconv.ParseInt(v, 10, 64)
		if err != nil || x < 0 {
			return c, false
		}
		n[i] = x
	}
	return historyCursor{int(n[0]), n[1], n[2], n[3]}, n[0] < int64(len(historyOrder))
}

// migrateExport gives the next piece of the history of a device that is moving. Without a cursor: the events and where
// the rows begin. An empty cursor in the answer: that was the last piece.
func (a *AgentPort) migrateExport(w http.ResponseWriter, r *http.Request) {
	id, pub, ok := a.agentFrom(r)
	if !ok {
		http.Error(w, "client certificate required", http.StatusUnauthorized)
		return
	}
	srv, err := a.DB.ServerByID(r.Context(), id)
	if err != nil || !ed25519.PublicKey(srv.AgentPubkey).Equal(pub) {
		http.Error(w, "server is not registered", http.StatusUnauthorized)
		return
	}
	j, err := a.DB.MigrationJob(r.Context(), id)
	if err != nil || !j.Active() || !j.History {
		http.Error(w, "not moving", http.StatusNotFound)
		return
	}
	var chunk historyChunk
	var next string
	fail := func(err error) {
		a.Log.Error("migration: export", "server", srv.Name, "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
	}
	if q := r.URL.Query().Get("cursor"); q == "" {
		if chunk.Events, err = a.DB.AllEvents(r.Context(), id); err != nil {
			fail(err)
			return
		}
		var c historyCursor
		for _, t := range store.Tiers {
			n, err := a.DB.HistoryCount(r.Context(), id, t)
			if err != nil {
				fail(err)
				return
			}
			c.total += n
		}
		next = c.String()
	} else {
		c, ok := parseCursor(q)
		if !ok {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		t, _ := store.TierByName(historyOrder[c.tier])
		rows, err := a.DB.ReadHistory(r.Context(), id, t, time.UnixMicro(c.after), historyPiece)
		if err != nil {
			fail(err)
			return
		}
		chunk.Rows = rows
		c.sent += int64(len(rows.TS))
		if len(rows.TS) == historyPiece {
			c.after = rows.TS[len(rows.TS)-1].UnixMicro()
			next = c.String()
		} else if c.tier+1 < len(historyOrder) {
			c.tier, c.after = c.tier+1, 0
			next = c.String()
		}
		if c.total > 0 {
			_ = a.DB.SetMigrationProgress(r.Context(), id, int(min(c.sent*100/c.total, 100)))
		}
	}
	w.Header().Set(protocol.HeaderCursor, next)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Encoding", "gzip")
	zw := gzip.NewWriter(w)
	_ = json.NewEncoder(zw).Encode(chunk)
	_ = zw.Close()
}

// arrive makes the device of an expected agent that connects for the first time.
func (a *AgentPort) arrive(ctx context.Context, id string, pub ed25519.PublicKey, r *http.Request) (*store.Server, error) {
	e, err := a.DB.ExpectedByKey(ctx, pub)
	if err != nil || e.ServerID != id || !e.Joined || e.Arrived {
		return nil, store.ErrNotFound
	}
	srv, err := a.DB.Arrive(ctx, pub)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) { // a second connection of the same agent: the first one made the row
			return a.DB.ServerByID(ctx, id)
		}
		return nil, err
	}
	ip := remoteAddr(r).String()
	_ = a.DB.WriteAudit(ctx, store.Audit{Actor: "migration", Action: "server.migrate.arrived", TargetType: "server", TargetID: srv.ID, TargetName: srv.Name,
		RemoteAddr: ip, ClientIP: ip, Result: "ok"})
	if a.Live != nil {
		a.Live.Publish("dashboard", map[string]any{})
	}
	return srv, nil
}

// migrateStatus takes what an agent says about its move and answers when it asks for the last word.
func (a *AgentPort) migrateStatus(ctx context.Context, id string, c *conn, st protocol.MigrateStatus) {
	j, err := a.DB.MigrationJob(ctx, id)
	if err != nil || j.Attempt != st.ID || !j.Active() {
		if st.State == protocol.MigrateReady { // canceled or replaced: stay
			_ = c.send(ctx, protocol.TypeMigrateCancel, protocol.MigrateID{ID: st.ID})
		}
		return
	}
	switch st.State {
	case protocol.MigrateCheck, protocol.MigrateRegister, protocol.MigrateHistory:
		_, err = a.DB.SetMigrationState(ctx, id, j.Attempt, st.State, "")
	case protocol.MigrateFailed:
		if _, err = a.DB.SetMigrationState(ctx, id, j.Attempt, "failed", st.Error); err == nil {
			_ = a.DB.WriteAudit(ctx, store.Audit{Actor: j.CreatedBy, Action: "server.migrate.done", TargetType: "server", TargetID: id, TargetName: j.Name,
				Result: "error", Details: map[string]any{"target": j.Target, "reason": st.Error}})
		}
	case protocol.MigrateReady:
		var ok bool
		if ok, err = a.DB.SetMigrationState(ctx, id, j.Attempt, "switching", ""); ok {
			err = c.send(ctx, protocol.TypeMigrateGo, protocol.MigrateID{ID: j.Attempt})
		}
	case protocol.MigrateSwitched:
		err = removeMigrated(ctx, a.DB, a.Hub, a.Metrics, a.Live, j)
	}
	if err != nil {
		a.Log.Warn("migration: state", "server", j.Name, "state", st.State, "err", err)
	}
	if a.Live != nil {
		a.Live.Publish("dashboard", map[string]any{})
	}
}
