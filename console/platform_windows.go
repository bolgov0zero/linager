//go:build windows

package console

import (
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"

	"github.com/bolgov0zero/linager/agent"
)

var win = winOps{service: windowsService, restart: agent.RestartFromShell, remove: agent.RemoveInstalled, logPath: agent.LogPath}

// elevated reports whether the shell runs as administrator.
func elevated() bool { return windows.GetCurrentProcessToken().IsElevated() }

// defaultLayout: the places of the Windows agent.
func defaultLayout() Layout {
	return Layout{AgentDir: agent.DefaultDataDir, AgentConfig: agent.DefaultConfigPath}
}

// windowsService asks with the rights to read the state only, which anybody has.
func windowsService() Service {
	m, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return Service{State: "unknown"}
	}
	defer func() { _ = windows.CloseServiceHandle(m) }()
	name, err := windows.UTF16PtrFromString("LinagerAgent")
	if err != nil {
		return Service{State: "unknown"}
	}
	h, err := windows.OpenService(m, name, windows.SERVICE_QUERY_STATUS)
	if err != nil {
		return Service{State: "not-found"}
	}
	defer func() { _ = windows.CloseServiceHandle(h) }()
	var st windows.SERVICE_STATUS
	if err := windows.QueryServiceStatus(h, &st); err != nil {
		return Service{State: "unknown"}
	}
	switch svc.State(st.CurrentState) {
	case svc.Running:
		return Service{State: "active"}
	case svc.StartPending:
		return Service{State: "activating"}
	case svc.Stopped, svc.StopPending:
		return Service{State: "inactive"}
	}
	return Service{State: "unknown"}
}
