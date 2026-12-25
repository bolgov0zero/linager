package agent

import (
	"context"
	"log/slog"
	"path/filepath"
	"slices"

	"github.com/bolgov0zero/linager/internal/config"
	"github.com/bolgov0zero/linager/internal/version"
)

// registerPlatform registers the modules of a Mac: terminal, assistant, services of launchd, processes, the journal,
// files, disks, the list of software updates and the web proxy. The modules of Linux (apt, firewall, network, users,
// docker, security) have no counterpart here.
func (r *Registry) registerPlatform(cfg *config.Agent, col Collector, log *slog.Logger, dataDir string) {
	if devLinux {
		r.registerLinux(cfg, col, log, dataDir)
		return
	}
	r.cmds["update.apply"] = r.updateApplyCmd(version.Version)
	loadIgnores(dataDir)
	if cfg.Enabled("terminal") {
		r.streams["terminal"] = termStream
		r.cmds["terminal.history"] = termHistoryCmd
		if cfg.Enabled("files") {
			registerTermDrop(r)
		}
	}
	registerAssistant(r, cfg)
	if cfg.Enabled("services") {
		r.cmds["services.list"] = macSvcList
		r.cmds["services.action"] = macSvcAction
		r.cmds["services.info"] = macSvcInfo
	}
	if cfg.Enabled("processes") {
		r.cmds["processes.list"] = macProcList
		r.cmds["processes.kill"] = procKill
	}
	if cfg.Enabled("logs") {
		r.streams["logs"] = macLogsStream
	}
	if cfg.Enabled("files") {
		r.cmds["files.list"] = filesList
		r.cmds["files.read"] = filesRead
		r.cmds["files.write"] = filesWrite
		r.cmds["files.mkdir"] = filesMkdir
		r.cmds["files.create"] = filesCreate
		r.cmds["files.delete"] = filesDelete
		r.cmds["files.rename"] = filesRename
		r.cmds["files.stat"] = filesStat
		r.cmds["files.du"] = filesDu
		r.cmds["files.chmod"] = filesChmod
		r.cmds["files.chown"] = filesChown
		r.cmds["files.copy"] = transfer(false)
		r.cmds["files.move"] = transfer(true)
		r.streams["files.zip"] = filesZip
		r.streams["files.compress"] = filesCompress
		r.streams["files.extract"] = filesExtract
		r.streams["files.download"] = filesDownload
		r.streams["files.upload"] = filesUpload
	}
	if cfg.Enabled("disk") {
		dm := newDiskModule(dataDir)
		dm.noClean = true // nothing is cleaned on a Mac: no apt, no journal to trim, no old kernels
		// the start disk is shown as "/", but what people keep is on its data volume, a file system of its own
		dm.scanRoot = func(mount string) string {
			if mount == "/" {
				return "/System/Volumes/Data"
			}
			return filepath.Clean(mount)
		}
		dm.start()
		r.cmds["disk.state"] = dm.stateCmd
		r.cmds["disk.scan"] = dm.scanCmd
	}
	if cfg.Enabled("macupdate") {
		r.cmds["macupdate.list"] = macUpdateListCmd
	}
	if cfg.Enabled("proxy") {
		r.streams["proxy"] = proxyStream
		r.cmds["proxy.check"] = proxyCheck
		r.cmds["proxy.dial"] = proxyDial
	}
	r.cmds["system.reboot"] = macReboot // always available: rebooting is not a toggleable module
}

// startBackground starts the work that runs next to the connection: on a Mac the window of the permissions that waits
// for somebody to sign in.
func (r *Registry) startBackground(ctx context.Context) {
	if devLinux {
		r.startLinuxBackground(ctx)
		return
	}
	if slices.Contains(r.Modules(), "assistant") {
		go watchPendingPermissions(ctx, r.dataDir, r.log)
	}
}

// devLinux is set by the tests of the server and by the simulator only, never by the agent itself.
var devLinux bool

// DevLinuxHost makes an agent on a developer's Mac act as a Linux host: its modules, their names and the OS name.
func DevLinuxHost() {
	devLinux = true
	devOS = "Debian GNU/Linux 12 (bookworm)"
	config.AgentModules = config.ModulesFor("linux")
}
