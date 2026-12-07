package agent

// Proxmox VE, through pvesh on the node (the agent is root there, so no token is needed). One call of
// /cluster/resources gives the whole cluster; the details of a machine are asked when it is opened.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const pveshPath = "/usr/bin/pvesh"

var (
	pveIDRe       = regexp.MustCompile(`^[1-9][0-9]{2,8}$`)
	pveSnapshotRe = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]{1,39}$`)
	pveUPIDRe     = regexp.MustCompile(`UPID:([A-Za-z0-9._-]+):[A-Za-z0-9:._@!-]+:`)
	pveDiskRe     = regexp.MustCompile(`^(scsi|virtio|sata|ide|mp)[0-9]+$|^rootfs$`)
	pveNetRe      = regexp.MustCompile(`^net([0-9]+)$`)
)

// proxmoxAvailable reports whether this host is a node of Proxmox VE.
func proxmoxAvailable() bool {
	if st, err := os.Stat(pveshPath); err != nil || st.IsDir() {
		return false
	}
	st, err := os.Stat("/etc/pve")
	return err == nil && st.IsDir()
}

type pveDriver struct {
	// run calls pvesh; a test replaces it
	run func(ctx context.Context, args ...string) ([]byte, error)

	mu      sync.Mutex
	version string
	cluster string
	factsAt time.Time
	poll    time.Duration
}

func newPveDriver() *pveDriver { return &pveDriver{run: runPvesh, poll: time.Second} }

func runPvesh(ctx context.Context, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, pveshPath, args...) //nolint:gosec // a fixed binary; the arguments are checked and never reach a shell
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		msg := strings.TrimSpace(stderr.String())
		if i := strings.IndexByte(msg, '\n'); i > 0 {
			msg = msg[:i]
		}
		if msg == "" {
			msg = err.Error()
		}
		return nil, errors.New(msg)
	}
	return stdout.Bytes(), nil
}

func (d *pveDriver) get(ctx context.Context, out any, path string, args ...string) error {
	raw, err := d.run(ctx, append(append([]string{"get", path}, args...), "--output-format", "json")...)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("unexpected answer of pvesh for %s", path)
	}
	return nil
}

// pveNum reads a number that Proxmox writes sometimes as a number and sometimes as a string.
type pveNum float64

func (n *pveNum) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	if s == "" || s == "null" || s == "true" || s == "false" {
		if s == "true" {
			*n = 1
		}
		return nil
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return err
	}
	*n = pveNum(v)
	return nil
}

func (n pveNum) u() uint64 {
	if n <= 0 {
		return 0
	}
	return uint64(n)
}

type pveResource struct {
	Type     string `json:"type"`
	Node     string `json:"node"`
	Status   string `json:"status"`
	Name     string `json:"name"`
	Lock     string `json:"lock"`
	VMID     pveNum `json:"vmid"`
	Template pveNum `json:"template"`
	CPU      pveNum `json:"cpu"`
	MaxCPU   pveNum `json:"maxcpu"`
	Mem      pveNum `json:"mem"`
	MaxMem   pveNum `json:"maxmem"`
	MaxDisk  pveNum `json:"maxdisk"`
	Uptime   pveNum `json:"uptime"`
}

func pveState(status, lock string, template bool) string {
	switch {
	case template:
		return "template"
	case status == "paused" || status == "suspended":
		return "paused"
	case status == "running":
		return "running"
	case lock == "suspended":
		return "saved"
	}
	return "stopped"
}

func percent1(fraction pveNum) float64 { return math.Round(float64(fraction)*1000) / 10 }

// pveList turns /cluster/resources into the list. The machines of a node that does not answer are left out: their
// state is not known.
func pveList(resources []pveResource) ([]VirtNode, []VirtMachine) {
	nodes := []VirtNode{}
	online := map[string]bool{}
	for _, r := range resources {
		if r.Type != "node" {
			continue
		}
		up := r.Status == "online"
		online[r.Node] = up
		n := VirtNode{Name: r.Node, Online: up}
		if up {
			n.CPU, n.Cores, n.Mem, n.MaxMem = percent1(r.CPU), int(r.MaxCPU), r.Mem.u(), r.MaxMem.u()
		}
		nodes = append(nodes, n)
	}
	machines := []VirtMachine{}
	for _, r := range resources {
		kind := map[string]string{"qemu": "vm", "lxc": "lxc"}[r.Type]
		if kind == "" {
			continue
		}
		if up, known := online[r.Node]; known && !up {
			continue
		}
		m := VirtMachine{ID: strconv.Itoa(int(r.VMID)), Name: r.Name, Kind: kind, Node: r.Node, State: pveState(r.Status, r.Lock, r.Template > 0),
			Cores: int(r.MaxCPU), MaxMem: r.MaxMem.u(), Disk: r.MaxDisk.u()}
		if m.Name == "" {
			m.Name = m.ID
		}
		if m.State == "running" || m.State == "paused" {
			m.CPU, m.Mem, m.Uptime = percent1(r.CPU), r.Mem.u(), int64(r.Uptime)
		}
		machines = append(machines, m)
	}
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].Name < nodes[j].Name })
	sort.Slice(machines, func(i, j int) bool {
		a, _ := strconv.Atoi(machines[i].ID)
		b, _ := strconv.Atoi(machines[j].ID)
		return a < b
	})
	return nodes, machines
}

// facts are the version and the name of the cluster, asked every ten minutes.
func (d *pveDriver) facts(ctx context.Context) (version, cluster string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.factsAt.IsZero() && time.Since(d.factsAt) < 10*time.Minute {
		return d.version, d.cluster
	}
	var v struct {
		Version string `json:"version"`
	}
	if d.get(ctx, &v, "/version") == nil {
		d.version = v.Version
	}
	var status []struct {
		Type string `json:"type"`
		Name string `json:"name"`
	}
	if d.get(ctx, &status, "/cluster/status") == nil {
		d.cluster = ""
		for _, s := range status {
			if s.Type == "cluster" {
				d.cluster = s.Name
			}
		}
	}
	d.factsAt = time.Now()
	return d.version, d.cluster
}

func (d *pveDriver) list(ctx context.Context) (*VirtList, error) {
	var res []pveResource
	if err := d.get(ctx, &res, "/cluster/resources"); err != nil {
		return nil, err
	}
	out := &VirtList{Platform: "proxmox"}
	out.Nodes, out.Machines = pveList(res)
	out.Version, out.Cluster = d.facts(ctx)
	return out, nil
}

func (d *pveDriver) check(req *virtRequest, what string) error {
	if !pveIDRe.MatchString(req.ID) {
		return errors.New("invalid machine")
	}
	switch what {
	case "action":
		ok := []string{"start", "shutdown", "reboot", "stop"}
		if req.Kind == "vm" {
			ok = append(ok, "reset", "resume")
		}
		if !slices.Contains(ok, req.Action) {
			return errors.New("invalid action")
		}
	case "snapshot":
		if !pveSnapshotRe.MatchString(req.Name) || req.Name == "current" {
			return errors.New("invalid snapshot name")
		}
		if !virtText(req.Description, 500) {
			return errors.New("invalid description")
		}
		if req.Memory && req.Kind != "vm" {
			return errors.New("a container has no memory to keep")
		}
	case "rollback", "deleteSnapshot":
		if !pveSnapshotRe.MatchString(req.Snapshot) || req.Snapshot == "current" {
			return errors.New("invalid snapshot")
		}
	}
	return nil
}

func pvePath(ref virtRef) string {
	t := "qemu"
	if ref.Kind == "lxc" {
		t = "lxc"
	}
	return "/nodes/" + ref.Node + "/" + t + "/" + ref.ID
}

// task runs a call that starts a task of Proxmox and waits for it to end. pvesh usually waits itself; when it only
// prints the ID of the task, the task is followed here.
func (d *pveDriver) task(ctx context.Context, args ...string) error {
	out, err := d.run(ctx, args...)
	if err != nil {
		return err
	}
	m := pveUPIDRe.FindStringSubmatch(string(out))
	if m == nil {
		return nil
	}
	path := "/nodes/" + m[1] + "/tasks/" + strings.TrimSpace(m[0]) + "/status"
	for {
		var st struct {
			Status     string `json:"status"`
			ExitStatus string `json:"exitstatus"`
		}
		if err := d.get(ctx, &st, path); err != nil {
			return err
		}
		if st.Status != "running" {
			if st.ExitStatus != "" && st.ExitStatus != "OK" && !strings.HasPrefix(st.ExitStatus, "WARNINGS") {
				return errors.New(st.ExitStatus)
			}
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(d.poll):
		}
	}
}

func (d *pveDriver) action(ctx context.Context, req virtRequest) error {
	args := []string{"create", pvePath(req.virtRef) + "/status/" + req.Action}
	if req.Action == "stop" && req.Force {
		// a running shutdown holds the lock of the machine; newer versions can be told to take it away
		err := d.task(ctx, append(args, "--overrule-shutdown", "1")...)
		if err == nil || !strings.Contains(err.Error(), "overrule-shutdown") {
			return err
		}
	}
	return d.task(ctx, args...)
}

func (d *pveDriver) snapshot(ctx context.Context, req virtRequest) error {
	args := []string{"create", pvePath(req.virtRef) + "/snapshot", "--snapname", req.Name}
	if req.Description != "" {
		args = append(args, "--description", req.Description)
	}
	if req.Memory && req.Kind == "vm" {
		args = append(args, "--vmstate", "1")
	}
	return d.task(ctx, args...)
}

func (d *pveDriver) status(ctx context.Context, ref virtRef) (state string, guestAgent bool, err error) {
	var st struct {
		Status    string `json:"status"`
		QmpStatus string `json:"qmpstatus"`
		Lock      string `json:"lock"`
		Agent     pveNum `json:"agent"`
	}
	if err := d.get(ctx, &st, pvePath(ref)+"/status/current"); err != nil {
		return "", false, err
	}
	status := st.Status
	if st.QmpStatus == "paused" {
		status = "paused"
	}
	return pveState(status, st.Lock, false), st.Agent > 0, nil
}

func (d *pveDriver) rollback(ctx context.Context, req virtRequest) error {
	if req.First {
		before := req
		before.Name, before.Description, before.Memory = "before-rollback-"+time.Now().Format("20060102-150405"), "Before a rollback to "+req.Snapshot, false
		if err := d.snapshot(ctx, before); err != nil {
			return fmt.Errorf("the snapshot before the rollback failed: %w", err)
		}
	}
	if err := d.task(ctx, "create", pvePath(req.virtRef)+"/snapshot/"+req.Snapshot+"/rollback"); err != nil {
		return err
	}
	if !req.Start {
		return nil
	}
	// a snapshot with the memory resumes by itself
	state, _, err := d.status(ctx, req.virtRef)
	if err != nil || state == "running" {
		return err
	}
	return d.task(ctx, "create", pvePath(req.virtRef)+"/status/start")
}

func (d *pveDriver) deleteSnapshot(ctx context.Context, req virtRequest) error {
	return d.task(ctx, "delete", pvePath(req.virtRef)+"/snapshot/"+req.Snapshot)
}

// pveOptions splits "virtio=AA:BB,bridge=vmbr0,tag=10" into its keys.
func pveOptions(s string) map[string]string {
	out := map[string]string{}
	for i, part := range strings.Split(s, ",") {
		k, v, ok := strings.Cut(part, "=")
		if !ok {
			if i == 0 {
				out[""] = k
			}
			continue
		}
		out[k] = v
	}
	return out
}

func pveSize(s string) uint64 {
	if s == "" {
		return 0
	}
	mult := map[byte]float64{'K': 1 << 10, 'M': 1 << 20, 'G': 1 << 30, 'T': 1 << 40}[s[len(s)-1]]
	if mult == 0 {
		mult = 1
	} else {
		s = s[:len(s)-1]
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || v < 0 {
		return 0
	}
	return uint64(v * mult)
}

var pveSystems = map[string]string{"l26": "Linux", "l24": "Linux 2.4", "win11": "Windows 11 / 2022", "win10": "Windows 10 / 2016", "win8": "Windows 8 / 2012",
	"win7": "Windows 7", "wvista": "Windows Vista", "wxp": "Windows XP", "w2k8": "Windows 2008", "w2k3": "Windows 2003", "w2k": "Windows 2000", "solaris": "Solaris",
	"debian": "Debian", "ubuntu": "Ubuntu", "centos": "CentOS", "fedora": "Fedora", "alpine": "Alpine", "archlinux": "Arch Linux", "opensuse": "openSUSE", "gentoo": "Gentoo", "nixos": "NixOS", "devuan": "Devuan"}

// pveConfig reads the configuration of a machine into the details of it.
func pveConfig(cfg map[string]any, kind string, info *VirtInfo) {
	str := func(k string) string {
		v, ok := cfg[k]
		if !ok {
			return ""
		}
		if f, ok := v.(float64); ok {
			return strconv.FormatFloat(f, 'f', -1, 64)
		}
		s, _ := v.(string)
		return s
	}
	info.Autostart = str("onboot") == "1"
	info.Description = strings.TrimSpace(str("description"))
	info.Tags = append(info.Tags, strings.FieldsFunc(str("tags"), func(r rune) bool { return r == ';' || r == ',' || r == ' ' })...)
	if s := str("ostype"); s != "" {
		if name, ok := pveSystems[s]; ok {
			info.System = name
		} else {
			info.System = s
		}
	}
	keys := make([]string, 0, len(cfg))
	for k := range cfg {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var storages []string
	for _, k := range keys {
		switch {
		case pveNetRe.MatchString(k):
			o := pveOptions(str(k))
			parts := []string{k}
			if o["bridge"] != "" {
				parts = append(parts, o["bridge"])
			}
			if o["tag"] != "" {
				parts = append(parts, "VLAN "+o["tag"])
			}
			info.Networks = append(info.Networks, strings.Join(parts, " · "))
		case pveDiskRe.MatchString(k):
			value := str(k)
			o := pveOptions(value)
			if o["media"] == "cdrom" {
				continue
			}
			volume := o[""]
			if volume == "" {
				volume = o["volume"]
			}
			if name, _, ok := strings.Cut(volume, ":"); ok && !slices.Contains(storages, name) {
				storages = append(storages, name)
			}
			info.Disk += pveSize(o["size"])
		}
	}
	info.Storage = strings.Join(storages, ", ")
	if kind == "vm" {
		info.GuestAgent = "none"
	}
}

// pveSnapshots reads the list of snapshots; its record "current" stands for the running state.
func pveSnapshots(list []pveSnap) (snaps []VirtSnapshot, current string) {
	snaps = []VirtSnapshot{}
	for _, s := range list {
		if s.Name == "current" {
			current = s.Parent
			continue
		}
		snaps = append(snaps, VirtSnapshot{ID: s.Name, Name: s.Name, Parent: s.Parent, Time: int64(s.SnapTime), Description: strings.TrimSpace(s.Description), Memory: s.VMState > 0})
	}
	sort.Slice(snaps, func(i, j int) bool { return snaps[i].Time < snaps[j].Time })
	return snaps, current
}

type pveSnap struct {
	Name        string `json:"name"`
	Parent      string `json:"parent"`
	Description string `json:"description"`
	SnapTime    pveNum `json:"snaptime"`
	VMState     pveNum `json:"vmstate"`
}

// usableAddress drops the loopback and the link-local addresses of a guest.
func usableAddress(s string) (string, bool) {
	s, _, _ = strings.Cut(s, "/")
	ip := net.ParseIP(s)
	if ip == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsUnspecified() {
		return "", false
	}
	return s, true
}

// addAddress keeps IPv4 before IPv6 and no more than a handful.
func addAddresses(info *VirtInfo, list []string) {
	sort.SliceStable(list, func(i, j int) bool { return strings.Contains(list[j], ":") && !strings.Contains(list[i], ":") })
	for _, a := range list {
		if len(info.Addresses) < 8 && !slices.Contains(info.Addresses, a) {
			info.Addresses = append(info.Addresses, a)
		}
	}
}

func (d *pveDriver) info(ctx context.Context, ref virtRef) (*VirtInfo, error) {
	info := &VirtInfo{Addresses: []string{}, Tags: []string{}, Networks: []string{}, Snapshots: []VirtSnapshot{}}
	state, agentOn, err := d.status(ctx, ref)
	if err != nil {
		return nil, err
	}
	info.State = state
	var cfg map[string]any
	if err := d.get(ctx, &cfg, pvePath(ref)+"/config"); err != nil {
		return nil, err
	}
	pveConfig(cfg, ref.Kind, info)
	if t, ok := cfg["template"].(float64); ok && t > 0 {
		info.State = "template"
	}

	if info.State == "running" {
		short, cancel := context.WithTimeout(ctx, 8*time.Second)
		defer cancel()
		switch {
		case ref.Kind == "lxc":
			var ifaces []struct {
				Name  string `json:"name"`
				Inet  string `json:"inet"`
				Inet6 string `json:"inet6"`
			}
			if d.get(short, &ifaces, pvePath(ref)+"/interfaces") == nil {
				var found []string
				for _, i := range ifaces {
					for _, a := range []string{i.Inet, i.Inet6} {
						if ip, ok := usableAddress(a); ok && i.Name != "lo" {
							found = append(found, ip)
						}
					}
				}
				addAddresses(info, found)
			}
		case agentOn:
			var ifaces struct {
				Result []struct {
					Name      string `json:"name"`
					Addresses []struct {
						Address string `json:"ip-address"`
					} `json:"ip-addresses"`
				} `json:"result"`
			}
			if d.get(short, &ifaces, pvePath(ref)+"/agent/network-get-interfaces") == nil {
				info.GuestAgent = "ok"
				var found []string
				for _, i := range ifaces.Result {
					for _, a := range i.Addresses {
						if ip, ok := usableAddress(a.Address); ok {
							found = append(found, ip)
						}
					}
				}
				addAddresses(info, found)
				var os struct {
					Result struct {
						Pretty string `json:"pretty-name"`
					} `json:"result"`
				}
				if d.get(short, &os, pvePath(ref)+"/agent/get-osinfo") == nil && os.Result.Pretty != "" {
					info.System = os.Result.Pretty
				}
			}
		}
	}

	var feature struct {
		Has pveNum `json:"hasFeature"`
	}
	// when the question itself fails the button stays: the attempt will say why it cannot be done
	info.CanSnapshot = d.get(ctx, &feature, pvePath(ref)+"/feature", "--feature", "snapshot") != nil || feature.Has > 0
	var snaps []pveSnap
	if err := d.get(ctx, &snaps, pvePath(ref)+"/snapshot"); err == nil {
		info.Snapshots, info.Current = pveSnapshots(snaps)
	}
	return info, nil
}
