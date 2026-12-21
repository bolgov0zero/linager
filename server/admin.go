package server

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/bolgov0zero/linager/internal/config"
	"github.com/bolgov0zero/linager/internal/pki"
	"github.com/bolgov0zero/linager/internal/protocol"
	"github.com/bolgov0zero/linager/server/store"
)

const (
	cookieName = "linager_session"
	// appSessionTTL is the sliding lifetime of a session of the desktop application (the application port)
	appSessionTTL  = 7 * 24 * time.Hour
	maxEnrollTries = 5
)

type ctxKey int

const (
	keyUser ctxKey = iota
	keySession
	keyDevice
)

// Admin serves the JSON API of the server (the application port).
type Admin struct {
	routes  []routeInfo
	DB      *store.Store
	Keys    *Keys
	Hub     *Hub
	Live    *Live
	Metrics *Metrics
	Updates *Updates
	Log     *slog.Logger
	Cfg     *config.Server
	Access  *AccessGuard
	Conn    *Connection // the ports (nil in tests that do not start the listeners)
	SSH     *SSHInstaller
	Health  *Health   // the state of the machine of the server (Settings, Server)
	Disk    DiskProbe // the disk of the database (nil when it cannot be measured, and in tests)
	sshL    *ipLimiter

	loginL *ipLimiter
	gate   deviceGate // the confirmation of devices (devices.go)

	leases     leaseSet      // the connections that stay open, tied to their sign-in (lease.go)
	leaseEvery time.Duration // how often they check it (0: leaseEvery); the tests make it short

	termMu    sync.Mutex
	terms     map[string]int
	termMarks map[string]termMark // open terminals by the mark of the application (guarded by termMu)
	desks     map[string]int      // open remote desktops per server (guarded by termMu)
	tunnels   map[int64]int       // open tunnels of the web resources (guarded by termMu)
	tcpUse    tcpUses             // what went through the open TCP resources, for the journal

	assists    map[string][]*assistPeer     // open Assistants per server and session (guarded by termMu)
	assistLive map[*StreamHandle]assistLive // the streams of the open Assistants (guarded by termMu)
	assistBlks map[string]assistBlock       // the sessions whose keyboard and mouse are blocked, by server and session (guarded by termMu)

	editJobs dockerEditJobs // settings of a container waiting for their stream (api_docker_edit.go)
}

// NewAdmin builds the admin handler set.
func NewAdmin(db *store.Store, keys *Keys, hub *Hub, live *Live, metrics *Metrics, updates *Updates, cfg *config.Server, log *slog.Logger) (*Admin, error) {
	guard := newAccessGuard(db, log)
	guard.loadHosts(context.Background()) // the last known addresses of host names, before the first request
	guard.Load(context.Background())
	ad := &Admin{DB: db, Keys: keys, Hub: hub, Live: live, Metrics: metrics, Updates: updates, Log: log, Cfg: cfg, Access: guard, loginL: newLimiter(max(cfg.Admin.LoginRate, 10), time.Minute), terms: map[string]int{}, sshL: newLimiter(10, 10*time.Minute)}
	ad.SSH = ad.newSSHInstaller()
	ad.Health = newHealth(db, hub, live, cfg.DataDir, log)
	return ad, nil
}

// Handler returns the full admin handler including the base path and security headers.
func (a *Admin) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/login", a.login)
	a.route(mux, "POST /api/logout", "any", a.logout)
	a.route(mux, "GET /api/me", "any", a.me)
	a.route(mux, "POST /api/me/totp/setup", "any", a.totpSetup)
	a.route(mux, "POST /api/me/totp/enable", "any", a.totpEnable)
	a.route(mux, "POST /api/me/totp/disable", "any", a.totpDisable)
	a.route(mux, "POST /api/me/password", "any", a.changeOwnPassword)
	a.route(mux, "POST /api/me/recovery-codes", "any", a.recoveryRegenerate)
	a.route(mux, "GET /api/users", "admin", a.usersList)
	a.route(mux, "POST /api/users", "admin", a.userCreate)
	a.route(mux, "DELETE /api/users/{id}", "admin", a.userDelete)
	a.route(mux, "PUT /api/users/{id}/name", "admin", a.userRename)
	a.route(mux, "PUT /api/users/{id}/notify", "admin", a.userNotify)
	a.route(mux, "PUT /api/users/{id}/disabled", "admin", a.userDisable)
	a.route(mux, "PUT /api/users/{id}/access", "admin", a.userAccess)
	a.route(mux, "POST /api/users/{id}/password", "admin", a.userSetPassword)
	a.route(mux, "POST /api/users/{id}/2fa/reset", "admin", a.userReset2FA)
	a.route(mux, "GET /api/snippets", "mod:terminal", a.snippetsList)
	a.route(mux, "POST /api/snippets", "admin", a.snippetCreate)
	a.route(mux, "PUT /api/snippets/order", "admin", a.snippetsOrder)
	a.route(mux, "PUT /api/snippets/{id}", "admin", a.snippetUpdate)
	a.route(mux, "DELETE /api/snippets/{id}", "admin", a.snippetDelete)
	a.route(mux, "POST /api/snippets/{id}/ran", "mod:terminal", a.snippetRan)
	a.route(mux, "GET /api/enrollments", "admin", a.listEnrollments)
	a.route(mux, "POST /api/enrollments/{id}/approve", "admin", a.approve)
	a.route(mux, "POST /api/enrollments/{id}/reject", "admin", a.reject)
	a.route(mux, "GET /api/devices", "admin", a.devicesGet)
	a.route(mux, "PUT /api/devices/gate", "admin", a.devicesGate)
	a.route(mux, "POST /api/devices/{id}/approve", "admin", a.deviceDecide(store.DeviceApproved, "device.approve"))
	a.route(mux, "POST /api/devices/{id}/deny", "admin", a.deviceDecide(store.DeviceDenied, "device.deny"))
	a.route(mux, "PUT /api/devices/{id}", "admin", a.deviceLabel)
	a.route(mux, "DELETE /api/devices/{id}", "admin", a.deviceRemove)
	a.route(mux, "GET /api/servers", "any", a.listServers)
	a.route(mux, "GET /api/favorites", "any", a.favoritesList)
	a.route(mux, "GET /api/keyboard", "any", a.keyboardGet)
	a.route(mux, "PUT /api/keyboard", "any", a.keyboardSet)
	a.route(mux, "PUT /api/servers/{id}/favorites/{mode}", "srv", a.favoriteSet(true))
	a.route(mux, "DELETE /api/servers/{id}/favorites/{mode}", "srv", a.favoriteSet(false))
	a.route(mux, "DELETE /api/servers/{id}", "srv:admin", a.deleteServer)
	// moving devices to another server (migration.go): "migrations" is the source side, "incoming" the target side
	a.route(mux, "GET /api/migrations", "admin", a.migrationsList)
	a.route(mux, "POST /api/migrations", "admin", a.migrationsStart)
	a.route(mux, "DELETE /api/migrations", "admin", a.migrationsCancel)
	a.route(mux, "POST /api/migrations/manifest", "admin", a.migrationManifest)
	a.route(mux, "DELETE /api/migrations/{id}", "admin", a.migrationCancel)
	a.route(mux, "POST /api/migrations/{id}/retry", "admin", a.migrationRetry)
	a.route(mux, "POST /api/migrations/{id}/finish", "admin", a.migrationFinish)
	a.route(mux, "POST /api/migrations/incoming/check", "admin", a.incomingCheck)
	a.route(mux, "GET /api/migrations/incoming", "admin", a.incomingList)
	a.route(mux, "POST /api/migrations/incoming", "admin", a.incomingExpect)
	a.route(mux, "DELETE /api/migrations/incoming", "admin", a.incomingDrop)
	a.route(mux, "GET /api/servers/{id}", "srv", a.serverDetail)
	a.route(mux, "GET /api/servers/{id}/metrics", "srv:page", a.history)
	a.route(mux, "GET /api/servers/{id}/metrics.csv", "srv:page", a.historyCSV)
	a.route(mux, "GET /api/connect", "admin", a.connectInfo)
	a.route(mux, "GET /api/join-tokens", "admin", a.joinList)
	a.route(mux, "POST /api/join-tokens", "admin", a.joinCreate)
	a.route(mux, "DELETE /api/join-tokens/{id}", "admin", a.joinRevoke)
	a.route(mux, "POST /api/ssh-install", "admin", a.sshStart)
	a.route(mux, "GET /api/ssh-install/{id}", "admin", a.sshGet)
	a.route(mux, "POST /api/ssh-install/{id}/answer", "admin", a.sshAnswer)
	a.route(mux, "POST /api/ssh-install/{id}/install", "admin", a.sshInstall)
	a.route(mux, "DELETE /api/ssh-install/{id}", "admin", a.sshClose)
	a.route(mux, "GET /api/groups", "any", a.groupsList)
	a.route(mux, "POST /api/groups", "admin", a.groupCreate)
	a.route(mux, "PUT /api/groups/{id}/move", "admin", a.groupMove)
	a.route(mux, "PUT /api/groups/{id}", "admin", a.groupRename)
	a.route(mux, "DELETE /api/groups/{id}", "admin", a.groupDelete)
	a.route(mux, "PUT /api/servers/{id}/name", "srv:admin", a.serverRename)
	a.route(mux, "PUT /api/servers/{id}/group", "srv:admin", a.serverSetGroup)
	a.route(mux, "PUT /api/servers/{id}/note", "srv:admin", a.serverNoteSet)
	a.route(mux, "PUT /api/servers/{id}/terminal-autorun", "srv:admin", a.serverAutorunSet)
	a.route(mux, "PUT /api/servers/{id}/proxy", "srv:admin", a.serverProxySet)
	a.route(mux, "GET /api/web/resources", "any", a.webList)
	a.route(mux, "POST /api/web/resources", "admin", a.webCreate)
	a.route(mux, "PUT /api/web/resources/{id}", "admin", a.webUpdate)
	a.route(mux, "DELETE /api/web/resources/{id}", "admin", a.webDelete)
	a.route(mux, "POST /api/web/resources/{id}/open", "any", a.webOpen)
	a.route(mux, "POST /api/web/resources/{id}/close", "any", a.webClose)
	a.route(mux, "POST /api/web/resources/{id}/check", "any", a.webCheckOne)
	a.route(mux, "GET /api/web/resources/{id}/tunnel", "any", a.webTunnel)
	a.route(mux, "PUT /api/web/resources/{id}/folder", "admin", a.webMove)
	a.route(mux, "PUT /api/web/resources/{id}/favorite", "any", a.webFavorite(true))
	a.route(mux, "DELETE /api/web/resources/{id}/favorite", "any", a.webFavorite(false))
	a.route(mux, "POST /api/web/check", "any", a.webCheckNow)
	a.route(mux, "POST /api/web/probe", "admin", a.webProbe)
	a.route(mux, "GET /api/servers/{id}/tags", "srv", a.serverTagsGet)
	a.route(mux, "PUT /api/servers/{id}/tags", "srv:admin", a.serverTagsSet)
	a.route(mux, "GET /api/quicksupport/computers", "any", a.qsComputers)     // the handler lists what the user may reach
	a.route(mux, "POST /api/servers/{id}/qs/access", "srv:admin", a.qsAccess) // only of a Quick Support computer, whose guard lets operators in
	a.route(mux, "GET /api/quicksupport/files", "admin", a.qsFiles)
	a.route(mux, "POST /api/quicksupport/files", "admin", a.qsFileCreate)
	a.route(mux, "PUT /api/quicksupport/files/{id}", "admin", a.qsFileUpdate)
	a.route(mux, "DELETE /api/quicksupport/files/{id}", "admin", a.qsFileDelete)
	a.route(mux, "GET /api/quicksupport/files/{id}/download", "admin", a.qsFileDownload)
	a.route(mux, "GET /api/quicksupport/files/{id}/log", "admin", a.qsFileLog)
	a.route(mux, "POST /api/quicksupport/files/{id}/revoke", "admin", a.qsFileRevoke)
	a.route(mux, "GET /api/quicksupport/tags", "admin", a.qsTagsList)
	a.route(mux, "POST /api/quicksupport/tags", "admin", a.qsTagCreate)
	a.route(mux, "PUT /api/quicksupport/tags/{id}", "admin", a.qsTagUpdate)
	a.route(mux, "DELETE /api/quicksupport/tags/{id}", "admin", a.qsTagDelete)
	a.route(mux, "GET /api/tags", "admin", a.tagsList)
	a.route(mux, "POST /api/tags", "admin", a.tagCreate)
	a.route(mux, "PUT /api/tags/{id}", "admin", a.tagUpdate)
	a.route(mux, "DELETE /api/tags/{id}", "admin", a.tagDelete)
	a.route(mux, "GET /api/dashboard", "any", a.dashboard)
	a.route(mux, "GET /api/live", "any", a.liveHandler)
	a.route(mux, "GET /api/updates", "admin", a.updatesGet)
	a.route(mux, "GET /api/updates/summary", "admin", a.updatesSummary)
	a.route(mux, "POST /api/updates/check", "admin", a.updatesCheck)
	a.route(mux, "PUT /api/updates/channel", "admin", a.updatesChannel)
	a.route(mux, "POST /api/updates/cache", "admin", a.updatesCache)
	a.route(mux, "POST /api/updates/cache/prune", "admin", a.updatesCachePrune)
	a.route(mux, "POST /api/updates/server", "admin", a.updatesServer)
	a.route(mux, "POST /api/updates/agents", "admin", a.updatesAgents)
	a.route(mux, "POST /api/updates/agents/stop", "admin", a.updatesAgentsStop)
	a.route(mux, "GET /api/audit", "admin", a.auditList)
	a.route(mux, "GET /api/server/health", "admin", a.healthGet)
	a.route(mux, "PUT /api/server/health/thresholds", "admin", a.healthThresholdsPut)
	a.route(mux, "GET /api/metrics/settings", "admin", a.metricsSettingsGet)
	a.route(mux, "GET /api/warnings", "admin", a.warningsGet)
	a.route(mux, "PUT /api/warnings", "admin", a.warningsPut)
	a.route(mux, "PUT /api/metrics/settings", "admin", a.metricsSettingsPut)
	a.route(mux, "GET /api/certificates", "admin", a.certsGet)
	a.route(mux, "POST /api/certificates/server", "admin", a.certServerReplace)
	a.route(mux, "POST /api/certificates/ca", "admin", a.certCAReplace)
	a.route(mux, "DELETE /api/certificates/ca/previous", "admin", a.certCADrop)
	a.route(mux, "POST /api/certificates/agents", "admin", a.certAgentReissue)
	a.route(mux, "POST /api/certificates/agents/{id}", "admin", a.certAgentReissue)
	a.route(mux, "GET /api/connection", "admin", a.connGet)
	a.route(mux, "PUT /api/connection", "admin", a.connPut)
	a.route(mux, "POST /api/connection/close-old", "admin", a.connCloseOld)
	a.route(mux, "POST /api/app-access/resolve", "admin", a.appAccessResolve)
	a.route(mux, "GET /api/app-access/log", "admin", a.appAccessLog)
	a.route(mux, "GET /api/app-access", "admin", a.appAccessGet)
	a.route(mux, "PUT /api/app-access", "admin", a.appAccessPut)
	a.route(mux, "POST /api/app-access/check", "admin", a.appAccessCheck)
	a.route(mux, "GET /api/servers/{id}/services", "srv:services", a.servicesList)
	a.route(mux, "GET /api/servers/{id}/services-ignored", "srv:services", a.servicesIgnored)
	a.route(mux, "PUT /api/servers/{id}/services-ignored", "srv:services", a.servicesIgnore)
	a.route(mux, "GET /api/servers/{id}/services/{unit}/info", "srv:services", a.serviceInfo)
	a.route(mux, "POST /api/servers/{id}/services/{unit}/{action}", "srv:services", a.serviceAction)
	a.route(mux, "GET /api/servers/{id}/apt", "srv:apt", a.aptList)
	a.route(mux, "PUT /api/servers/{id}/apt-ignore", "srv:apt", a.ignoreUpdates("apt"))
	a.route(mux, "POST /api/servers/{id}/reboot", "srv:admin", a.reboot)
	a.route(mux, "GET /api/servers/{id}/disk", "srv:disk", a.diskState)
	a.route(mux, "POST /api/servers/{id}/disk/scan", "srv:disk", a.diskScan)
	a.route(mux, "POST /api/servers/{id}/disk/clean", "srv:disk", a.diskClean)
	a.route(mux, "GET /api/servers/{id}/security", "srv:security", a.securityState)
	a.route(mux, "GET /api/servers/{id}/sessions", "srv:security|users", a.securitySessions) // the tab "Users" of the manager
	a.route(mux, "POST /api/servers/{id}/security/terminate", "srv:security|users", a.securityTerminate)
	a.route(mux, "POST /api/servers/{id}/security/ban", "srv:security", a.securityBan)
	a.route(mux, "POST /api/servers/{id}/security/unban", "srv:security", a.securityUnban)
	a.route(mux, "PUT /api/servers/{id}/security/fail2ban", "srv:security", a.securityF2bSettings)
	a.route(mux, "GET /api/servers/{id}/security/bans", "srv:security", a.securityBanHistory)
	a.route(mux, "POST /api/servers/{id}/security/keys/remove", "srv:security", a.securityKeyRemove)
	a.route(mux, "GET /api/servers/{id}/users", "srv:users", a.hostUsersState)
	a.route(mux, "POST /api/servers/{id}/users", "srv:users", a.hostUserAdd)
	a.route(mux, "PUT /api/servers/{id}/users/{name}", "srv:users", a.hostUserUpdate)
	a.route(mux, "POST /api/servers/{id}/users/{name}/delete", "srv:users", a.hostUserDelete)
	a.route(mux, "POST /api/servers/{id}/users/{name}/password", "srv:users", a.hostUserPassword)
	a.route(mux, "POST /api/servers/{id}/users/{name}/kill", "srv:users", a.hostUserKill)
	a.route(mux, "GET /api/servers/{id}/processes", "srv:processes", a.processesList)
	a.route(mux, "POST /api/servers/{id}/processes/{pid}/kill", "srv:processes", a.killProcess)
	a.route(mux, "GET /api/servers/{id}/stream", "srv", a.streamWS)
	a.route(mux, "POST /api/servers/{id}/win/{module}/{action}", "srv", a.winCall) // the rights are checked by the action
	a.route(mux, "GET /api/servers/{id}/desktop", "srv:desktop", a.desktopWS)
	a.route(mux, "GET /api/servers/{id}/desktop/state", "srv:desktop", a.desktopState)
	a.route(mux, "POST /api/servers/{id}/desktop/enable", "srv:desktop", a.desktopEnable)
	a.route(mux, "POST /api/servers/{id}/desktop/files", "srv:desktop", a.desktopFiles)
	a.route(mux, "POST /api/servers/{id}/desktop/disable", "srv:desktop", a.desktopDisable)
	a.route(mux, "GET /api/servers/{id}/assistant", "srv:assistant|assistant_view", a.assistantWS)
	a.route(mux, "GET /api/servers/{id}/assistant/sessions", "srv:assistant|assistant_view", a.assistantSessions)
	a.route(mux, "POST /api/servers/{id}/assistant/sas", "srv:assistant", a.assistantSas)
	a.route(mux, "GET /api/servers/{id}/terminal/drop", "srv:terminal", a.terminalDropDir)
	a.route(mux, "POST /api/servers/{id}/terminal/drop", "srv:terminal", a.terminalDrop)
	a.route(mux, "GET /api/servers/{id}/assistant/drop", "srv:assistant", a.assistantDropDirs)
	a.route(mux, "POST /api/servers/{id}/assistant/drop", "srv:assistant", a.assistantDrop)
	a.route(mux, "GET /api/servers/{id}/assistant/settings", "srv:assistant|assistant_view", a.assistantSettingsGet)
	a.route(mux, "PUT /api/servers/{id}/assistant/settings", "srv:assistant", a.assistantSettingsSet)
	// the same settings without a computer: the settings page of a phone (the two routes above stay for earlier applications)
	a.route(mux, "GET /api/me/assistant", "any", a.assistantSettingsGet)
	a.route(mux, "PUT /api/me/assistant", "any", a.assistantSettingsSet)
	a.route(mux, "GET /api/server/identity", "admin", a.identityGet)
	a.route(mux, "PUT /api/server/name", "admin", a.identitySetName)
	a.route(mux, "GET /api/connection/limits", "admin", a.connectionLimitsGet)
	a.route(mux, "PUT /api/connection/limits", "admin", a.connectionLimitsSet)
	a.route(mux, "GET /api/assistant/operators", "admin", a.assistantOperatorsGet)
	a.route(mux, "PUT /api/assistant/operators", "admin", a.assistantOperatorsSet)
	a.route(mux, "GET /api/servers/{id}/files", "srv:files", a.filesList)
	a.route(mux, "GET /api/servers/{id}/files/content", "srv:files", a.filesContent)
	a.route(mux, "PUT /api/servers/{id}/files/content", "srv:files", a.simpleFileOp("write", "files.write", false))
	a.route(mux, "POST /api/servers/{id}/files/mkdir", "srv:files", a.simpleFileOp("mkdir", "files.mkdir", false))
	a.route(mux, "POST /api/servers/{id}/files/create", "srv:files", a.simpleFileOp("create", "files.create", false))
	a.route(mux, "POST /api/servers/{id}/files/rename", "srv:files", a.fileRename)
	a.route(mux, "GET /api/servers/{id}/files/stat", "srv:files", a.fileStat)
	a.route(mux, "GET /api/servers/{id}/files/du", "srv:files", a.fileDu)
	a.route(mux, "POST /api/servers/{id}/files/chmod", "srv:files", a.filePerm("chmod"))
	a.route(mux, "POST /api/servers/{id}/files/chown", "srv:files", a.filePerm("chown"))
	a.route(mux, "POST /api/servers/{id}/files/copy", "srv:files", a.fileTransfer("copy"))
	a.route(mux, "POST /api/servers/{id}/files/move", "srv:files", a.fileTransfer("move"))
	a.route(mux, "GET /api/servers/{id}/files/zip", "srv:files", a.fileZip)
	a.route(mux, "POST /api/servers/{id}/files/compress", "srv:files", a.fileCompress)
	a.route(mux, "POST /api/servers/{id}/files/extract", "srv:files", a.fileExtract)
	a.route(mux, "POST /api/servers/{id}/files/delete", "srv:files", a.simpleFileOp("delete", "files.delete", true))
	a.route(mux, "GET /api/servers/{id}/files/download", "srv:files", a.fileDownload)
	a.route(mux, "POST /api/files/relay", "mod:files", a.filesRelay)
	a.route(mux, "POST /api/servers/{id}/files/upload", "srv:files", a.fileUpload)
	a.route(mux, "GET /api/servers/{id}/network", "srv:network", a.networkState)
	a.route(mux, "POST /api/servers/{id}/network/validate", "srv:network", a.networkValidate)
	a.route(mux, "PUT /api/servers/{id}/network/draft", "srv:network", a.networkSaveDraft)
	a.route(mux, "DELETE /api/servers/{id}/network/draft", "srv:network", a.resetDraft("network"))
	a.route(mux, "POST /api/servers/{id}/network/apply", "srv:network", a.networkApply)
	a.route(mux, "POST /api/servers/{id}/network/config", "srv:network", a.networkApplyConfig)
	a.route(mux, "POST /api/servers/{id}/network/dns", "srv:network", a.networkApplyDNS)
	a.route(mux, "POST /api/servers/{id}/network/confirm", "srv:network", a.confirmOrRollback("network", "confirm"))
	a.route(mux, "POST /api/servers/{id}/network/rollback", "srv:network", a.confirmOrRollback("network", "rollback"))
	a.route(mux, "GET /api/servers/{id}/firewall", "srv:firewall", a.firewallState)
	a.route(mux, "POST /api/servers/{id}/firewall/validate", "srv:firewall", a.firewallValidate)
	a.route(mux, "GET /api/servers/{id}/firewall/ports", "srv:firewall", a.firewallPorts)
	a.route(mux, "GET /api/servers/{id}/firewall/log", "srv:firewall", a.firewallLog)
	a.route(mux, "PUT /api/servers/{id}/firewall/draft", "srv:firewall", a.firewallSaveDraft)
	a.route(mux, "DELETE /api/servers/{id}/firewall/draft", "srv:firewall", a.resetDraft("firewall"))
	a.route(mux, "POST /api/servers/{id}/firewall/apply", "srv:firewall", a.firewallApply)
	a.route(mux, "POST /api/servers/{id}/firewall/confirm", "srv:firewall", a.confirmOrRollback("firewall", "confirm"))
	a.route(mux, "POST /api/servers/{id}/firewall/rollback", "srv:firewall", a.confirmOrRollback("firewall", "rollback"))
	a.route(mux, "GET /api/servers/{id}/virt", "srv:virt", a.virtList)
	a.route(mux, "GET /api/servers/{id}/virt/machines/{vid}", "srv:virt", a.virtInfo)
	a.route(mux, "POST /api/servers/{id}/virt/machines/{vid}/{action}", "srv:virt", a.virtAction)
	a.route(mux, "POST /api/servers/{id}/virt/machines/{vid}/snapshots", "srv:virt", a.virtSnapshotCreate)
	a.route(mux, "POST /api/servers/{id}/virt/machines/{vid}/snapshots/{sid}/rollback", "srv:virt", a.virtSnapshotRollback)
	a.route(mux, "POST /api/servers/{id}/virt/machines/{vid}/snapshots/{sid}/delete", "srv:virt", a.virtSnapshotDelete)
	a.route(mux, "GET /api/servers/{id}/docker", "srv:docker", a.dockerState)
	a.route(mux, "GET /api/servers/{id}/docker/containers/{cid}/config", "srv:docker", a.dockerConfig)
	a.route(mux, "POST /api/servers/{id}/docker/containers/{cid}/edit", "srv:docker", a.dockerEdit)
	a.route(mux, "POST /api/servers/{id}/docker/containers/{cid}/{action}", "srv:docker", a.dockerContainerAction)
	a.route(mux, "DELETE /api/servers/{id}/docker/images/{iid}", "srv:docker", a.dockerRemoveImage)
	a.route(mux, "POST /api/servers/{id}/docker/check", "srv:docker", a.dockerCheck)
	a.route(mux, "PUT /api/servers/{id}/docker-ignore", "srv:docker", a.ignoreUpdates("docker"))
	return a.secureHeaders(a.accessGuard(mux))
}

// secureHeaders sets what an API answer needs: the server speaks JSON and streams to the application, there is no page to
// protect with a policy of its own.
func (a *Admin) secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		if r.TLS != nil {
			h.Set("Strict-Transport-Security", "max-age=31536000")
		}
		h.Set("X-Content-Type-Options", "nosniff")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			h.Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(w, r)
	})
}

// ---- helpers ----

func jsonErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(v); err != nil {
		jsonErr(w, http.StatusBadRequest, "bad request")
		return false
	}
	return true
}

func (a *Admin) audit(r *http.Request, u *store.User, action, ttype, tid, tname, result string, details map[string]any) {
	au := store.Audit{Action: action, TargetType: ttype, TargetID: tid, TargetName: tname, Result: result, Details: details,
		RemoteAddr: remoteAddr(r).String(), ClientIP: clientIP(r)}
	if u != nil {
		au.UserID, au.Actor = &u.ID, u.Login
	}
	if err := a.DB.WriteAudit(context.WithoutCancel(r.Context()), au); err != nil {
		a.Log.Error("audit write failed", "action", action, "err", err)
	}
	if action == "auth.login" {
		login := tname
		if u != nil {
			login = u.Login
		}
		a.Access.logLogin(r, login, result)
	}
}

func (a *Admin) secureCookie(r *http.Request) bool {
	switch a.Cfg.Admin.CookieSecure {
	case "always":
		return true
	case "never":
		return false
	}
	return r.TLS != nil
}

// auth requires a valid session; non-GET requests also need a matching CSRF token.
func (a *Admin) auth(next func(http.ResponseWriter, *http.Request, *store.User)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(cookieName)
		if err != nil {
			jsonErr(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		se, err := a.DB.SessionByHash(r.Context(), HashToken(c.Value))
		if err != nil {
			jsonErr(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-CSRF-Token")), []byte(se.CSRF)) != 1 {
				jsonErr(w, http.StatusForbidden, "bad csrf token")
				return
			}
		}
		u, err := a.DB.UserByID(r.Context(), se.UserID)
		if err != nil {
			jsonErr(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		if u.Disabled {
			jsonErr(w, http.StatusUnauthorized, "unauthorized") // a session that outlived the turning off (it is deleted with it)
			return
		}
		if u.Role, err = a.DB.RoleOf(r.Context(), u.ID); err != nil {
			jsonErr(w, http.StatusInternalServerError, "internal error")
			return
		}
		if u.Role == "" {
			jsonErr(w, http.StatusUnauthorized, "unauthorized") // an account without a role has no right to anything
			return
		}
		if a.Cfg.Admin.RequireTOTP && !u.TOTPEnabled && !totpSetupPath(r.URL.Path) {
			jsonErr(w, http.StatusForbidden, "2fa_required")
			return
		}
		d, ok := a.deviceCheck(w, r, se, u, a.gateSince(r.Context()))
		if !ok {
			return
		}
		ctx := context.WithValue(r.Context(), keySession, se)
		if d != nil {
			ctx = context.WithValue(ctx, keyDevice, d)
		}
		next(w, r.WithContext(ctx), u)
	}
}

// ---- auth endpoints ----

// ErrTOTPRequired is the error code of the sign-in answer that asks for the 2FA code (second stage).
const ErrTOTPRequired = "totp_required"

type loginReq struct {
	Login    string `json:"login"`
	Password string `json:"password"`
	TOTP     string `json:"totp"`
}

func (a *Admin) login(w http.ResponseWriter, r *http.Request) {
	var req loginReq
	if !decode(w, r, &req) {
		return
	}
	ip := clientIP(r)
	if !a.loginL.Allow(ip) || !a.loginL.Allow("peer:"+remoteAddr(r).String()) {
		a.audit(r, nil, "auth.login", "user", "", req.Login, "rate_limited", nil)
		jsonErr(w, http.StatusTooManyRequests, "too many attempts, try later")
		return
	}
	login := strings.ToLower(strings.TrimSpace(req.Login))
	net := loginNet(r)
	u, err := a.DB.UserByLogin(r.Context(), login)
	// Failures lock a pair (this login from this network), never the account: whoever types a wrong password for a login he knows
	// cannot shut its owner out. A device the user is known by (it signed in before and has its secret) is not stopped by a lock at all,
	// and while the login fails everywhere, only such devices may try it. A login that does not exist is counted and locked the same way,
	// so the answer tells nothing about which logins exist.
	known := false
	if err == nil {
		if tok, has := deviceToken(r); has {
			known, _ = a.DB.KnownDevice(r.Context(), u.ID, tok)
		}
	}
	if !known {
		if pair, attack, _ := a.DB.LoginBlocked(r.Context(), login, net); pair || attack {
			a.audit(r, u, "auth.login", "user", "", login, "locked", nil)
			jsonErr(w, http.StatusTooManyRequests, "too many attempts, try later")
			return
		}
	}
	if err != nil {
		VerifyPassword(req.Password, dummyHash) // equalize timing
		_ = a.DB.RecordLoginFail(r.Context(), login, net, lockDuration)
		a.audit(r, nil, "auth.login", "user", "", login, "failed", nil)
		jsonErr(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	ok := VerifyPassword(req.Password, u.PasswordHash)
	if ok && u.Disabled {
		// the password is right, so it is no secret that the account exists: the person is told it is turned off
		a.audit(r, u, "auth.login", "user", "", login, "disabled", nil)
		jsonErr(w, http.StatusForbidden, "account is disabled")
		return
	}
	method := "password"
	if ok && u.TOTPEnabled && strings.TrimSpace(req.TOTP) == "" {
		// first stage of a two-step sign-in: the password is right, the browser must ask for the 2FA
		// code and repeat the request with it. This is not a failed attempt and creates no session.
		jsonErr(w, http.StatusUnauthorized, ErrTOTPRequired)
		return
	}
	if ok && u.TOTPEnabled {
		if isTOTPCode(req.TOTP) {
			step, err := MatchTOTP(u.TOTPSecret, req.TOTP, time.Now())
			if err != nil {
				ok = false
			} else if fresh, err := a.DB.AdvanceTOTPStep(r.Context(), u.ID, step); err != nil || !fresh {
				ok = false // code already used
			}
			method = "password+totp"
		} else {
			used, err := a.DB.UseRecoveryCode(r.Context(), u.ID, HashRecoveryCode(req.TOTP))
			ok = err == nil && used
			method = "password+recovery"
		}
	}
	if !ok {
		_ = a.DB.RecordLoginFail(r.Context(), login, net, lockDuration)
		a.audit(r, u, "auth.login", "user", "", login, "failed", nil)
		jsonErr(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	a.finishLogin(w, r, u, method)
}

// finishLogin clears the failure counter, opens the session and answers with the session data.
func (a *Admin) finishLogin(w http.ResponseWriter, r *http.Request, u *store.User, method string) {
	if role, err := a.DB.RoleOf(r.Context(), u.ID); err != nil || role == "" {
		a.audit(r, u, "auth.login", "user", "", u.Login, "failed", map[string]any{"reason": "no role"})
		jsonErr(w, http.StatusForbidden, "account has no role")
		return
	}
	_ = a.DB.ClearLoginPair(r.Context(), strings.ToLower(u.Login), loginNet(r))
	token, hash := NewToken()
	csrf := NewCSRF()
	ttl, sliding := appSessionTTL, true // seven days, renewed by every request
	dev, ok := a.loginDevice(w, r, u)
	if !ok {
		return
	}
	var devID *int64
	if dev != nil {
		devID = &dev.ID
	}
	if err := a.DB.CreateSessionFor(r.Context(), hash, u.ID, csrf, clientIP(r), r.UserAgent(), ttl, sliding, devID); err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: token, //nolint:gosec // Secure follows cookie_secure/forwarded proto: plain-HTTP LANs are supported
		Path: "/", HttpOnly: true, Secure: a.secureCookie(r),
		SameSite: http.SameSiteStrictMode, MaxAge: int(ttl.Seconds())})
	a.audit(r, u, "auth.login", "user", "", u.Login, "ok", map[string]any{"method": method})
	body := a.sessionBody(r, u, csrf)
	body["device"] = a.deviceBody(r, dev)
	writeJSON(w, http.StatusOK, body)
}

// sessionBody is the answer of login and me.
func (a *Admin) sessionBody(r *http.Request, u *store.User, csrf string) map[string]any {
	left, _ := a.DB.RecoveryRemaining(r.Context(), u.ID)
	if u.Role == "" {
		u.Role, _ = a.DB.RoleOf(r.Context(), u.ID)
	}
	modules := []string{}
	devices := true
	switch u.Role {
	case store.RoleAdmin:
		modules = append(modules, OperatorModules...)
	case store.RoleOperator:
		if acc, err := a.DB.UserAccess(r.Context(), u.ID); err == nil {
			modules = acc.Modules
			devices = acc.Devices == nil || *acc.Devices
		}
	}
	return map[string]any{"csrf": csrf, "login": u.Login, "id": u.ID, "name": a.DB.UserName(r.Context(), u.ID), "notify": u.NotifyConnect, "totp_enabled": u.TOTPEnabled, "recovery_left": left,
		"totp_required": a.Cfg.Admin.RequireTOTP && !u.TOTPEnabled, "role": u.Role, "modules": modules, "devices": devices, "server": a.serverBrief(r)}
}

// serverBrief is the id and the name of this server, as /api/me tells them to every client.
func (a *Admin) serverBrief(r *http.Request) map[string]any {
	id, name := a.DB.ServerIdentity(r.Context())
	return map[string]any{"id": id, "name": name}
}

func (a *Admin) logout(w http.ResponseWriter, r *http.Request, u *store.User) {
	if c, err := r.Cookie(cookieName); err == nil {
		_ = a.DB.DeleteSession(r.Context(), HashToken(c.Value))
		a.kickSession(HashToken(c.Value))
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteStrictMode}) //nolint:gosec // clearing cookie
	a.audit(r, u, "auth.logout", "user", "", u.Login, "ok", nil)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *Admin) me(w http.ResponseWriter, r *http.Request, u *store.User) {
	se := r.Context().Value(keySession).(*store.Session)
	body := a.sessionBody(r, u, se.CSRF)
	body["device"] = a.deviceBody(r, deviceOfRequest(r))
	writeJSON(w, http.StatusOK, body)
}

// connectInfo returns what a client needs to connect to this server: the agent port, the fingerprint of the agent-port
// certificate and the names/IPs that certificate was issued for. The agent port is not the application port,
// so the application picks the host itself (usually the one it is connected to).
func (a *Admin) connectInfo(w http.ResponseWriter, _ *http.Request, _ *store.User) {
	port := a.agentPort()
	hosts := a.Cfg.Agents.Hosts
	if hosts == nil {
		hosts = []string{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"port": port, "fingerprint": pki.Fingerprint(a.Keys.DER()), "hosts": hosts})
}

func (a *Admin) totpSetup(w http.ResponseWriter, r *http.Request, u *store.User) {
	if u.TOTPEnabled {
		jsonErr(w, http.StatusConflict, "2FA is already enabled")
		return
	}
	secret, uri, err := NewTOTPSecret(u.Login)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	if err := a.DB.SetTOTP(r.Context(), u.ID, secret, false); err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"secret": secret, "uri": uri})
}

type codeReq struct {
	Code     string `json:"code"`
	Password string `json:"password"`
}

func (a *Admin) totpEnable(w http.ResponseWriter, r *http.Request, u *store.User) {
	var req codeReq
	if !decode(w, r, &req) {
		return
	}
	if u.TOTPSecret == "" || u.TOTPEnabled {
		jsonErr(w, http.StatusConflict, "run setup first")
		return
	}
	step, err := MatchTOTP(u.TOTPSecret, req.Code, time.Now())
	if err != nil {
		jsonErr(w, http.StatusUnprocessableEntity, "invalid code")
		return
	}
	if err := a.DB.SetTOTP(r.Context(), u.ID, u.TOTPSecret, true); err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	_, _ = a.DB.AdvanceTOTPStep(r.Context(), u.ID, step)
	// the recovery codes are shown once, right now
	codes, hashes := NewRecoveryCodes()
	if err := a.DB.ReplaceRecoveryCodes(r.Context(), u.ID, hashes); err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	a.audit(r, u, "auth.totp.enable", "user", "", u.Login, "ok", nil)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "recovery_codes": codes})
}

func (a *Admin) totpDisable(w http.ResponseWriter, r *http.Request, u *store.User) {
	var req codeReq
	if !decode(w, r, &req) {
		return
	}
	if !VerifyPassword(req.Password, u.PasswordHash) {
		a.audit(r, u, "auth.totp.disable", "user", "", u.Login, "failed", nil)
		jsonErr(w, http.StatusForbidden, "invalid password")
		return
	}
	if err := a.DB.SetTOTP(r.Context(), u.ID, "", false); err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	_ = a.DB.ReplaceRecoveryCodes(r.Context(), u.ID, nil)
	a.audit(r, u, "auth.totp.disable", "user", "", u.Login, "ok", nil)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// ---- enrollments ----

type enrollmentView struct {
	ID           string    `json:"id"`
	Hostname     string    `json:"hostname"`
	Address      string    `json:"address"`
	RemoteAddr   string    `json:"remote_addr"`
	OS           string    `json:"os"`
	AgentVersion string    `json:"agent_version"`
	KeyFP        string    `json:"key_fingerprint"`
	VerifyCode   string    `json:"verify_code"`
	ExpiresAt    time.Time `json:"expires_at"`
	// Via is the label of the install link the agent came with; such a request needs no key.
	Via      string `json:"via,omitempty"`
	NeedsKey bool   `json:"needs_key"`
}

func (a *Admin) listEnrollments(w http.ResponseWriter, r *http.Request, _ *store.User) {
	list, err := a.DB.PendingEnrollments(r.Context())
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	out := make([]enrollmentView, 0, len(list))
	for _, e := range list {
		via, needsKey := "", true
		if t := a.joinOf(r.Context(), e); t != nil {
			via, needsKey = t.Label, false
		}
		out = append(out, enrollmentView{
			ID: e.ID, Hostname: e.Hostname, Address: e.Address, RemoteAddr: e.RemoteAddr, OS: e.OS, AgentVersion: e.AgentVersion,
			KeyFP:      pki.ShortFingerprint(pki.KeyFingerprint(e.AgentPubkey)),
			VerifyCode: pki.VerificationCode(a.Keys.DER(), e.AgentPubkey, e.Nonce),
			ExpiresAt:  e.ExpiresAt, Via: via, NeedsKey: needsKey,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

func (a *Admin) approve(w http.ResponseWriter, r *http.Request, u *store.User) {
	var req struct {
		Key string `json:"key"`
	}
	if !decode(w, r, &req) {
		return
	}
	id := r.PathValue("id")
	e, err := a.DB.Enrollment(r.Context(), id)
	if err != nil || e.Status != "pending" || time.Now().After(e.ExpiresAt) {
		jsonErr(w, http.StatusNotFound, "request not found or expired")
		return
	}
	// An agent that came with a valid install link needs no key: the link made by an administrator says it is theirs.
	tok := a.joinOf(r.Context(), e)
	want := pki.EnrollmentKey(e.AgentPubkey)
	got := pki.NormalizeKey(req.Key)
	if tok == nil && (got == "" || subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1) {
		n, _ := a.DB.BumpEnrollmentAttempts(r.Context(), id, maxEnrollTries)
		a.audit(r, u, "enroll.approve", "enrollment", id, e.Hostname, "bad_key", map[string]any{"attempts": n})
		if n >= maxEnrollTries {
			jsonErr(w, http.StatusGone, "too many wrong keys, the request was rejected")
			return
		}
		jsonErr(w, http.StatusUnprocessableEntity, "wrong key")
		return
	}
	srv, err := a.DB.ApproveEnrollment(r.Context(), e, func(serverID string) (string, error) {
		pem, err := a.Keys.CA().IssueAgentCert(e.AgentPubkey, serverID, a.Cfg.AgentCertLifetime())
		return string(pem), err
	})
	if err != nil {
		a.Log.Error("approve enrollment", "err", err)
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	details := map[string]any{"address": e.Address}
	if tok != nil {
		details["link"] = tok.Label
		if tok.GroupID != nil {
			_ = a.DB.SetServerGroup(r.Context(), srv.ID, tok.GroupID)
		}
	}
	a.audit(r, u, "enroll.approve", "server", srv.ID, srv.Name, "ok", details)
	a.Live.Publish("dashboard", map[string]any{})
	writeJSON(w, http.StatusOK, srv)
}

func (a *Admin) reject(w http.ResponseWriter, r *http.Request, u *store.User) {
	id := r.PathValue("id")
	if err := a.DB.RejectEnrollment(r.Context(), id); err != nil {
		jsonErr(w, http.StatusNotFound, "request not found")
		return
	}
	a.audit(r, u, "enroll.reject", "enrollment", id, "", "ok", nil)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// ---- servers ----

type serverView struct {
	*store.Server
	Online  bool   `json:"online"`
	GroupID *int64 `json:"group_id"`
	// ProxyEnabled: the intermediary of the server (web resources) is on
	ProxyEnabled bool `json:"proxy_enabled"`
}

func (a *Admin) listServers(w http.ResponseWriter, r *http.Request, u *store.User) {
	list, err := a.DB.Servers(r.Context())
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	visible, err := a.visibleServers(r, u)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	groups, _ := a.DB.ServerGroups(r.Context())
	proxies, _ := a.DB.ProxyServers(r.Context())
	out := make([]serverView, 0, len(list))
	for _, s := range list {
		if visible != nil && !visible[s.ID] {
			continue
		}
		v := serverView{Server: s, Online: a.Hub.Online(s.ID), ProxyEnabled: proxies[s.ID]}
		if g, ok := groups[s.ID]; ok {
			v.GroupID = &g
		}
		out = append(out, v)
	}
	writeJSON(w, http.StatusOK, out)
}

// deleteServer removes a client from the server. The caller must repeat the server name
// (protection against mis-clicks). With uninstall=true and the agent online, the agent is
// first told (signed command) to remove itself from its host.
func (a *Admin) deleteServer(w http.ResponseWriter, r *http.Request, u *store.User) {
	var req struct {
		Name      string `json:"name"`
		Uninstall bool   `json:"uninstall"`
	}
	if !decode(w, r, &req) {
		return
	}
	id := r.PathValue("id")
	srv, err := a.DB.ServerByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			jsonErr(w, http.StatusNotFound, "server not found")
		} else {
			jsonErr(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	if req.Name != srv.Name {
		jsonErr(w, http.StatusUnprocessableEntity, "confirmation name does not match")
		return
	}
	online := a.Hub.Online(id)
	sent := false
	if req.Uninstall && online {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		sent = a.Hub.Send(ctx, id, protocol.TypeAgentRemove, protocol.Uninstall{Purge: true}) == nil
		cancel()
		if sent {
			time.Sleep(500 * time.Millisecond) // let the frame leave before the connection is closed
		}
	}
	if err := a.DB.DeleteServer(r.Context(), id); err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	_ = a.DB.DeleteMigrationJob(r.Context(), id) // a move of a deleted device is over
	a.Hub.Kick(id)
	a.Metrics.Forget(id)
	a.Live.Publish("dashboard", map[string]any{})
	a.audit(r, u, "server.delete", "server", id, srv.Name, "ok", map[string]any{"was_online": online, "uninstall_requested": req.Uninstall, "uninstall_sent": sent})
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true, "uninstall_sent": sent, "was_online": online})
}

// bg returns a context for work that must outlive a request.
func (a *Admin) bg() context.Context { return context.Background() }

// totpSetupPath lists the endpoints usable before 2FA is enabled when it is required.
func totpSetupPath(p string) bool {
	switch p {
	case "/api/me", "/api/logout", "/api/me/totp/setup", "/api/me/totp/enable":
		return true
	}
	return false
}

// agentPort is the port the agents connect to now (the one set in the panel wins over server.yaml).
func (a *Admin) agentPort() string {
	if a.Conn != nil {
		return strconv.Itoa(a.Conn.State().AgentPort)
	}
	_, p, _ := net.SplitHostPort(a.Cfg.Agents.Listen)
	return p
}
