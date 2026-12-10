package server

// The certificates (Settings, Certificates): what the server shows to its clients, the CA that signs the certificates of
// the agents, and who has moved after a replacement. Two branches that do not touch each other: a new server certificate
// carries the signature of the one before it (see pki.NewSuccessor) and is shown at once; a new CA issues new agent
// certificates while the old one stays trusted until the administrator removes it.

import (
	"context"
	"crypto/ed25519"
	"crypto/x509"
	"errors"
	"net/http"
	"time"

	"github.com/bolgov0zero/linager/internal/pki"
	"github.com/bolgov0zero/linager/internal/protocol"
	"github.com/bolgov0zero/linager/internal/release"
	"github.com/bolgov0zero/linager/server/store"
)

// clientsSeenWithin is how long an application counts after its last request: one that is gone for longer would keep
// "not everybody is ready" on the page for ever.
const clientsSeenWithin = 90 * 24 * time.Hour

// followsReplacement reports whether an agent or an application of this version follows a replaced server certificate. A
// build without a version number ("dev") is taken for a current one; one that never reported a version is not.
func followsReplacement(version string) bool {
	v := release.ParseVersion(version)
	if !v.Valid {
		return version != ""
	}
	return release.Compare(v, release.ParseVersion(protocol.SuccessorMinVersion)) >= 0
}

// issueAgentCert sends a connected agent a new certificate and makes it connect again, so that it is used at once. Every
// version of the agent takes a certificate the server sends, asked for or not.
func issueAgentCert(ctx context.Context, keys *Keys, hub *Hub, srv *store.Server, life time.Duration) error {
	certPEM, err := keys.CA().IssueAgentCert(ed25519.PublicKey(srv.AgentPubkey), srv.ID, life)
	if err != nil {
		return err
	}
	if err := hub.Send(ctx, srv.ID, protocol.TypeCertRenewed, protocol.CertRenewed{CertPEM: string(certPEM)}); err != nil {
		return err
	}
	// the message is in front of the close in the same connection, so the agent has the certificate when it connects again
	time.AfterFunc(time.Second, func() { hub.Drop(srv.ID) })
	return nil
}

type certServer struct {
	Generation     int       `json:"generation"`
	Issued         time.Time `json:"issued"`
	NotAfter       time.Time `json:"not_after"`
	Fingerprint    string    `json:"fingerprint"`
	FingerprintAlt string    `json:"fingerprint_alt"`
}

type certCA struct {
	Generation int       `json:"generation"`
	Issued     time.Time `json:"issued"`
	NotAfter   time.Time `json:"not_after"`
	// Previous tells that the replaced CA is still trusted.
	Previous bool `json:"previous"`
}

type certAgent struct {
	ID               string     `json:"id"`
	Name             string     `json:"name"`
	OS               string     `json:"os"`
	Version          string     `json:"version"`
	Online           bool       `json:"online"`
	Ready            bool       `json:"ready"`
	NotAfter         *time.Time `json:"not_after"`
	CA               int        `json:"ca"`
	ServerGeneration int        `json:"server_generation"`
}

type certClient struct {
	ID               int64     `json:"id"`
	Login            string    `json:"login"`
	Name             string    `json:"name"`
	Platform         string    `json:"platform"`
	Version          string    `json:"version"`
	Ready            bool      `json:"ready"`
	LastSeen         time.Time `json:"last_seen"`
	ServerGeneration int       `json:"server_generation"`
}

type certsView struct {
	Server     certServer   `json:"server"`
	CA         certCA       `json:"ca"`
	MinVersion string       `json:"min_version"`
	Agents     []certAgent  `json:"agents"`
	Clients    []certClient `json:"clients"`
}

func (a *Admin) certsView(ctx context.Context) (*certsView, error) {
	leaf, err := x509.ParseCertificate(a.Keys.LeafDER())
	if err != nil {
		return nil, err
	}
	ca := a.Keys.CA().Cert
	out := &certsView{
		Server:     certServer{Generation: pki.Generation(leaf.Raw), Issued: leaf.NotBefore, NotAfter: leaf.NotAfter},
		CA:         certCA{Generation: CAGeneration(ca), Issued: ca.NotBefore, NotAfter: ca.NotAfter, Previous: a.Keys.PrevCA() != nil},
		MinVersion: protocol.SuccessorMinVersion, Agents: []certAgent{}, Clients: []certClient{},
	}
	out.Server.Fingerprint, out.Server.FingerprintAlt = a.Keys.Fingerprints()
	agents, err := a.DB.AgentCerts(ctx)
	if err != nil {
		return nil, err
	}
	for _, g := range agents {
		out.Agents = append(out.Agents, certAgent{ID: g.ID, Name: g.Name, OS: g.OS, Version: g.Version, Online: a.Hub.Online(g.ID),
			Ready: followsReplacement(g.Version), NotAfter: g.NotAfter, CA: g.CA, ServerGeneration: g.ServerGeneration})
	}
	devices, err := a.DB.ListDevices(ctx)
	if err != nil {
		return nil, err
	}
	for _, d := range devices {
		if d.Status == store.DeviceDenied || time.Since(d.LastSeen) > clientsSeenWithin {
			continue
		}
		name := d.Label
		if name == "" {
			name = d.Model
		}
		out.Clients = append(out.Clients, certClient{ID: d.ID, Login: d.Login, Name: name, Platform: d.Platform, Version: d.AppVersion,
			Ready: followsReplacement(d.AppVersion), LastSeen: d.LastSeen, ServerGeneration: d.ServerGeneration})
	}
	return out, nil
}

func (a *Admin) certsGet(w http.ResponseWriter, r *http.Request, _ *store.User) {
	out, err := a.certsView(r.Context())
	if err != nil {
		a.Log.Error("certificates", "err", err)
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// confirmed reads the confirmation of a dangerous action.
func confirmed(w http.ResponseWriter, r *http.Request) bool {
	var req struct {
		Confirm bool `json:"confirm"`
	}
	if !decode(w, r, &req) {
		return false
	}
	if !req.Confirm {
		jsonErr(w, http.StatusBadRequest, "confirmation required")
		return false
	}
	return true
}

// certServerReplace issues the successors of the server certificates and shows them from now on. The connections that are
// open are closed a moment later: the agents and the applications connect again and move.
func (a *Admin) certServerReplace(w http.ResponseWriter, r *http.Request, u *store.User) {
	if !confirmed(w, r) {
		return
	}
	if err := a.Keys.RotateServer(a.Cfg.Agents.Hosts); err != nil {
		a.audit(r, u, "cert.server.replace", "certificate", "", "server", "failed", map[string]any{"error": err.Error()})
		a.Log.Error("replace the server certificate", "err", err)
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	fp, alt := a.Keys.Fingerprints()
	a.audit(r, u, "cert.server.replace", "certificate", "", "server", "ok",
		map[string]any{"generation": pki.Generation(a.Keys.LeafDER()), "fingerprint": fp, "fingerprint_alt": alt})
	ids := a.Hub.OnlineIDs()
	time.AfterFunc(time.Second, func() {
		for _, id := range ids {
			a.Hub.Drop(id)
		}
		if a.Conn != nil {
			a.Conn.DropApplications()
		}
	})
	a.certsGet(w, r, u)
}

// certCAReplace makes a new CA and gives every connected agent a certificate of it; the others get one when they connect.
func (a *Admin) certCAReplace(w http.ResponseWriter, r *http.Request, u *store.User) {
	if !confirmed(w, r) {
		return
	}
	if err := a.Keys.RotateCA(); err != nil {
		if errors.Is(err, ErrPreviousCA) {
			jsonErr(w, http.StatusConflict, "previous_ca")
			return
		}
		a.audit(r, u, "cert.ca.replace", "certificate", "", "ca", "failed", map[string]any{"error": err.Error()})
		a.Log.Error("replace the CA", "err", err)
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	a.audit(r, u, "cert.ca.replace", "certificate", "", "ca", "ok", map[string]any{"generation": CAGeneration(a.Keys.CA().Cert)})
	for _, id := range a.Hub.OnlineIDs() {
		srv, err := a.DB.ServerByID(r.Context(), id)
		if err != nil {
			continue
		}
		if err := issueAgentCert(r.Context(), a.Keys, a.Hub, srv, a.Cfg.AgentCertLifetime()); err != nil {
			a.Log.Warn("new agent certificate", "server", srv.Name, "err", err)
		}
	}
	a.certsGet(w, r, u)
}

// certCADrop stops trusting the replaced CA: an agent that still holds a certificate of it has to be paired again.
func (a *Admin) certCADrop(w http.ResponseWriter, r *http.Request, u *store.User) {
	if !confirmed(w, r) {
		return
	}
	if err := a.Keys.DropPrevCA(); err != nil {
		a.Log.Error("remove the previous CA", "err", err)
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	a.audit(r, u, "cert.ca.remove", "certificate", "", "ca", "ok", nil)
	a.certsGet(w, r, u)
}

// certAgentReissue gives one agent, or every connected one, a new certificate now.
func (a *Admin) certAgentReissue(w http.ResponseWriter, r *http.Request, u *store.User) {
	ids := a.Hub.OnlineIDs()
	if id := r.PathValue("id"); id != "" {
		if !a.Hub.Online(id) {
			jsonErr(w, http.StatusConflict, "offline")
			return
		}
		ids = []string{id}
	}
	for _, id := range ids {
		srv, err := a.DB.ServerByID(r.Context(), id)
		if err != nil {
			jsonErr(w, http.StatusNotFound, "not found")
			return
		}
		result := "ok"
		if err := issueAgentCert(r.Context(), a.Keys, a.Hub, srv, a.Cfg.AgentCertLifetime()); err != nil {
			result = "failed"
			a.Log.Warn("new agent certificate", "server", srv.Name, "err", err)
		}
		a.audit(r, u, "cert.agent.reissue", "server", srv.ID, srv.Name, result, nil)
	}
	writeJSON(w, http.StatusOK, map[string]any{"sent": len(ids)})
}
