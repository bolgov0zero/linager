package protocol

import (
	"encoding/base64"
)

// Migration of an agent from one Linager server (the source) to another (the target). The source tells the agent where
// to go (TypeMigrate); the agent registers at the target with its own key, carries the history over if asked, tries the
// target and asks the source for the last word (TypeMigrateStatus "ready", answered by TypeMigrateGo). Only then it
// replaces its state. An agent that does not know the messages ignores them.
const (
	TypeMigrate       = "server.migrate"        // source to agent: Migrate
	TypeMigrateStatus = "server.migrate.status" // agent to source: MigrateStatus
	TypeMigrateGo     = "server.migrate.go"     // source to agent: MigrateID, the answer to "ready"
	TypeMigrateCancel = "server.migrate.cancel" // source to agent: MigrateID
)

// MigrateMinAgent is the first agent version that follows TypeMigrate: the first one after 1.23.2, whatever number
// the release gets (and the number a local build of this tree has).
const MigrateMinAgent = "1.23.3"

// States an agent reports while it migrates.
const (
	MigrateCheck    = "check"    // looking for the target
	MigrateRegister = "register" // registering at the target
	MigrateHistory  = "history"  // carrying the history over
	MigrateReady    = "ready"    // the target works; waiting for the word of the source
	MigrateSwitched = "switched" // the new state is written: the next connection goes to the target
	MigrateFailed   = "failed"
)

// Reasons of MigrateFailed, a code the applications translate.
const (
	MigrateErrAddress  = "address"  // the target does not answer at the address
	MigrateErrPin      = "pin"      // its certificate is not the expected one
	MigrateErrRefused  = "refused"  // the target does not expect this device
	MigrateErrHistory  = "history"  // the history could not be carried over
	MigrateErrInternal = "internal" // anything else on the device
)

// Migrate asks the agent to move to another server.
type Migrate struct {
	ID          string `json:"id"`      // names this attempt; a later command replaces an earlier one
	Address     string `json:"address"` // host:port of the agent port of the target
	Fingerprint string `json:"fingerprint"`
	History     bool   `json:"history"`
}

// MigrateStatus is what the agent reports.
type MigrateStatus struct {
	ID    string `json:"id"`
	State string `json:"state"`
	Error string `json:"error,omitempty"`
}

// MigrateID names an attempt.
type MigrateID struct {
	ID string `json:"id"`
}

// MigrateJoinRequest registers an expected agent at the target. The connection is pinned to the target; the signature
// proves that the sender holds the key the target expects.
type MigrateJoinRequest struct {
	Pubkey       []byte `json:"pubkey"`
	Hostname     string `json:"hostname"`
	OS           string `json:"os"`
	AgentVersion string `json:"agent_version"`
	TS           int64  `json:"ts"`
	Sig          []byte `json:"sig"`
}

// MigrateJoinResponse is the identity of the agent at the target.
type MigrateJoinResponse struct {
	ServerID  string `json:"server_id"`
	CertPEM   string `json:"cert_pem"`
	CmdPubkey []byte `json:"cmd_pubkey"`
}

// MigrateJoinSigningBytes is what the agent signs to register at the target.
func MigrateJoinSigningBytes(pub []byte, ts int64) []byte {
	return []byte("linager-migrate\n" + base64.StdEncoding.EncodeToString(pub) + "\n" + itoa64(ts))
}

// HeaderCursor carries the position of the history export: the source answers with the next one, empty at the end.
const HeaderCursor = "X-Linager-Cursor"
