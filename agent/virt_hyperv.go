package agent

// Hyper-V, through its PowerShell module. The scripts take values only from the environment (runPS adds LINAGER_ to the
// names), never as part of their text. This file has no build tag, so that the reading of the answers is tested on
// every system; virt_hyperv_windows.go connects it to PowerShell.

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
)

var guidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

const noGUID = "00000000-0000-0000-0000-000000000000"

const hvListScript = `
$os = Get-CimInstance Win32_OperatingSystem
$load = (Get-CimInstance Win32_Processor | Measure-Object -Property LoadPercentage -Average).Average
$vmHost = Get-VMHost
$machines = @(Get-VM | ForEach-Object {
  @{ id = $_.Id.Guid; name = $_.Name; state = [string]$_.State; cpu = [double]$_.CPUUsage; cores = [int]$_.ProcessorCount
     mem = [uint64]$_.MemoryAssigned; startup = [uint64]$_.MemoryStartup; uptime = [long]$_.Uptime.TotalSeconds
     generation = [int]$_.Generation }
})
@{ host = $env:COMPUTERNAME; version = [string]$os.Caption; cpu = [double]$load; cores = [int]$vmHost.LogicalProcessorCount
   mem = [uint64](($os.TotalVisibleMemorySize - $os.FreePhysicalMemory) * 1024); max_mem = [uint64]($os.TotalVisibleMemorySize * 1024)
   machines = $machines } | ConvertTo-Json -Depth 4 -Compress
`

const hvInfoScript = `
$vm = Get-VM -Id $env:LINAGER_ID
$adapters = @(Get-VMNetworkAdapter -VM $vm)
$disk = [uint64]0
foreach ($path in @(Get-VMHardDiskDrive -VM $vm | ForEach-Object { $_.Path })) { try { $disk += (Get-VHD -Path $path).Size } catch {} }
$snapshots = @(Get-VMSnapshot -VM $vm | ForEach-Object {
  @{ id = $_.Id.Guid; name = $_.Name; parent = [string]$_.ParentSnapshotId; time = [long]([DateTimeOffset]$_.CreationTime).ToUnixTimeSeconds()
     description = [string]$_.Notes; type = [string]$_.SnapshotType; state = [string]$_.State }
})
@{ state = [string]$vm.State; autostart = ([string]$vm.AutomaticStartAction -ne 'Nothing'); description = [string]$vm.Notes
   addresses = @($adapters | ForEach-Object { $_.IPAddresses }); networks = @($adapters | ForEach-Object { [string]$_.SwitchName })
   disk = $disk; current = [string]$vm.ParentSnapshotId; snapshots = $snapshots; generation = [int]$vm.Generation } | ConvertTo-Json -Depth 4 -Compress
`

// hvActions are the scripts of the actions. A restart is a shutdown (or a power off, for a reset) and a start: what the
// two mean does not depend on the version of the module.
var hvActions = map[string]string{
	"start":    `Get-VM -Id $env:LINAGER_ID | Start-VM`,
	"shutdown": `Get-VM -Id $env:LINAGER_ID | Stop-VM -Force`,
	"stop":     `Get-VM -Id $env:LINAGER_ID | Stop-VM -TurnOff -Force`,
	"reboot":   "$vm = Get-VM -Id $env:LINAGER_ID\nStop-VM -VM $vm -Force\nStart-VM -VM $vm",
	"reset":    "$vm = Get-VM -Id $env:LINAGER_ID\nStop-VM -VM $vm -TurnOff -Force\nStart-VM -VM $vm",
	"pause":    `Get-VM -Id $env:LINAGER_ID | Suspend-VM`,
	"resume":   `Get-VM -Id $env:LINAGER_ID | Resume-VM`,
	"save":     `Get-VM -Id $env:LINAGER_ID | Save-VM`,
}

const hvFindSnapshot = `
$vm = Get-VM -Id $env:LINAGER_ID
$snapshot = Get-VMSnapshot -VM $vm | Where-Object { $_.Id.Guid -eq $env:LINAGER_SNAPSHOT }
if (-not $snapshot) { throw 'checkpoint not found' }
`

const hvRollbackScript = hvFindSnapshot + `
if ($env:LINAGER_FIRST -eq '1') { Checkpoint-VM -VM $vm -SnapshotName ('before-rollback-' + (Get-Date -Format 'yyyyMMdd-HHmmss')) }
Restore-VMSnapshot -VMSnapshot $snapshot -Confirm:$false
if ($env:LINAGER_START -eq '1') {
  $vm = Get-VM -Id $env:LINAGER_ID
  if ([string]$vm.State -ne 'Running') { Start-VM -VM $vm }
}
`

type hvDriver struct {
	ps func(ctx context.Context, script string, env map[string]string) ([]byte, error)
}

type hvMachine struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	State   string  `json:"state"`
	CPU     float64 `json:"cpu"`
	Cores   int     `json:"cores"`
	Mem     uint64  `json:"mem"`
	Startup uint64  `json:"startup"`
	Uptime  int64   `json:"uptime"`

	Generation int `json:"generation"`
}

type hvList struct {
	Host     string      `json:"host"`
	Version  string      `json:"version"`
	CPU      float64     `json:"cpu"`
	Cores    int         `json:"cores"`
	Mem      uint64      `json:"mem"`
	MaxMem   uint64      `json:"max_mem"`
	Machines []hvMachine `json:"machines"`
}

// hvState maps a state of Hyper-V; a passing state is also what the machine is busy with.
func hvState(s string) (state, busy string) {
	switch strings.TrimSuffix(s, "Critical") {
	case "Running":
		return "running", ""
	case "Paused":
		return "paused", ""
	case "Saved", "FastSaved":
		return "saved", ""
	case "Starting":
		return "stopped", "start"
	case "Stopping":
		return "running", "shutdown"
	case "Saving", "FastSaving":
		return "running", "save"
	case "Pausing":
		return "running", "pause"
	case "Resuming":
		return "paused", "resume"
	case "Reset":
		return "running", "reset"
	}
	return "stopped", ""
}

func hvReadList(raw []byte) (*VirtList, error) {
	var in hvList
	if err := json.Unmarshal(raw, &in); err != nil {
		return nil, errors.New("unexpected answer of Hyper-V")
	}
	out := &VirtList{Platform: "hyperv", Version: in.Version, Machines: []VirtMachine{},
		Nodes: []VirtNode{{Name: in.Host, Online: true, CPU: in.CPU, Cores: in.Cores, Mem: in.Mem, MaxMem: in.MaxMem}}}
	for _, m := range in.Machines {
		state, busy := hvState(m.State)
		v := VirtMachine{ID: m.ID, Name: m.Name, Kind: "vm", Node: in.Host, State: state, Cores: m.Cores, MaxMem: max(m.Mem, m.Startup), Generation: m.Generation}
		if state == "running" || state == "paused" {
			v.CPU, v.Mem, v.Uptime = m.CPU, m.Mem, m.Uptime
		}
		if busy != "" {
			v.Task = &VirtTask{Action: busy}
		}
		out.Machines = append(out.Machines, v)
	}
	sort.Slice(out.Machines, func(i, j int) bool {
		return strings.ToLower(out.Machines[i].Name) < strings.ToLower(out.Machines[j].Name)
	})
	return out, nil
}

func hvReadInfo(raw []byte) (*VirtInfo, error) {
	var in struct {
		State       string   `json:"state"`
		Autostart   bool     `json:"autostart"`
		Description string   `json:"description"`
		Addresses   []string `json:"addresses"`
		Networks    []string `json:"networks"`
		Disk        uint64   `json:"disk"`
		Current     string   `json:"current"`
		Generation  int      `json:"generation"`
		Snapshots   []struct {
			ID          string `json:"id"`
			Name        string `json:"name"`
			Parent      string `json:"parent"`
			Time        int64  `json:"time"`
			Description string `json:"description"`
			Type        string `json:"type"`
			State       string `json:"state"`
		} `json:"snapshots"`
	}
	if err := json.Unmarshal(raw, &in); err != nil {
		return nil, errors.New("unexpected answer of Hyper-V")
	}
	state, _ := hvState(in.State)
	out := &VirtInfo{State: state, Generation: in.Generation, Autostart: in.Autostart, Description: strings.TrimSpace(in.Description), Disk: in.Disk, CanSnapshot: true,
		Addresses: []string{}, Tags: []string{}, Networks: []string{}, Snapshots: []VirtSnapshot{}}
	var found []string
	for _, a := range in.Addresses {
		if ip, ok := usableAddress(a); ok {
			found = append(found, ip)
		}
	}
	addAddresses(out, found)
	for _, n := range in.Networks {
		if n != "" && !slices.Contains(out.Networks, n) {
			out.Networks = append(out.Networks, n)
		}
	}
	id := func(s string) string {
		if s == noGUID {
			return ""
		}
		return strings.ToLower(s)
	}
	for _, s := range in.Snapshots {
		kind := ""
		switch s.Type {
		case "Standard":
			kind = "standard"
		case "Recovery", "Production":
			kind = "production"
		}
		out.Snapshots = append(out.Snapshots, VirtSnapshot{ID: id(s.ID), Name: s.Name, Parent: id(s.Parent), Time: s.Time,
			Description: strings.TrimSpace(s.Description), Memory: s.State != "" && s.State != "Off", Type: kind})
	}
	sort.Slice(out.Snapshots, func(i, j int) bool { return out.Snapshots[i].Time < out.Snapshots[j].Time })
	out.Current = id(in.Current)
	return out, nil
}

func (d *hvDriver) list(ctx context.Context) (*VirtList, error) {
	cx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	raw, err := d.ps(cx, hvListScript, nil)
	if err != nil {
		return nil, err
	}
	return hvReadList(raw)
}

func (d *hvDriver) info(ctx context.Context, ref virtRef) (*VirtInfo, error) {
	raw, err := d.ps(ctx, hvInfoScript, map[string]string{"ID": ref.ID})
	if err != nil {
		return nil, err
	}
	return hvReadInfo(raw)
}

func (d *hvDriver) check(req *virtRequest, what string) error {
	if !guidRe.MatchString(req.ID) || req.Kind != "vm" {
		return errors.New("invalid machine")
	}
	switch what {
	case "action":
		if hvActions[req.Action] == "" {
			return errors.New("invalid action")
		}
	case "snapshot":
		if strings.TrimSpace(req.Name) == "" || !virtText(req.Name, 100) {
			return errors.New("invalid snapshot name")
		}
	case "rollback", "deleteSnapshot":
		if !guidRe.MatchString(req.Snapshot) {
			return errors.New("invalid snapshot")
		}
	}
	return nil
}

func (d *hvDriver) run(ctx context.Context, script string, env map[string]string) error {
	_, err := d.ps(ctx, script, env)
	return err
}

func (d *hvDriver) action(ctx context.Context, req virtRequest) error {
	return d.run(ctx, hvActions[req.Action], map[string]string{"ID": req.ID})
}

func (d *hvDriver) snapshot(ctx context.Context, req virtRequest) error {
	return d.run(ctx, `Checkpoint-VM -VM (Get-VM -Id $env:LINAGER_ID) -SnapshotName $env:LINAGER_NAME`, map[string]string{"ID": req.ID, "NAME": req.Name})
}

func (d *hvDriver) rollback(ctx context.Context, req virtRequest) error {
	flag := map[bool]string{true: "1", false: "0"}
	return d.run(ctx, hvRollbackScript, map[string]string{"ID": req.ID, "SNAPSHOT": strings.ToLower(req.Snapshot), "FIRST": flag[req.First], "START": flag[req.Start]})
}

func (d *hvDriver) deleteSnapshot(ctx context.Context, req virtRequest) error {
	return d.run(ctx, hvFindSnapshot+`Remove-VMSnapshot -VMSnapshot $snapshot -Confirm:$false`, map[string]string{"ID": req.ID, "SNAPSHOT": strings.ToLower(req.Snapshot)})
}
