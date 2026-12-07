package agent

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

const pveResources = `[
 {"type":"node","node":"pve2","status":"offline"},
 {"type":"node","node":"pve1","status":"online","cpu":0.23,"maxcpu":8,"mem":44023414784,"maxmem":68719476736},
 {"type":"storage","node":"pve1"},
 {"type":"qemu","node":"pve1","vmid":101,"name":"gitlab","status":"running","cpu":0.3412,"maxcpu":4,"mem":6549825126,"maxmem":8589934592,"maxdisk":128849018880,"uptime":1036800,"template":0},
 {"type":"lxc","node":"pve1","vmid":"100","name":"proxy","status":"stopped","maxcpu":2,"maxmem":1073741824},
 {"type":"qemu","node":"pve1","vmid":9000,"name":"tpl","status":"stopped","template":1},
 {"type":"qemu","node":"pve1","vmid":104,"status":"stopped","lock":"suspended"},
 {"type":"qemu","node":"pve2","vmid":201,"name":"lost","status":"unknown"}
]`

func TestProxmoxList(t *testing.T) {
	var res []pveResource
	if err := json.Unmarshal([]byte(pveResources), &res); err != nil {
		t.Fatal(err)
	}
	nodes, machines := pveList(res)
	if len(nodes) != 2 || nodes[0].Name != "pve1" || !nodes[0].Online || nodes[0].CPU != 23 || nodes[1].Online {
		t.Fatalf("nodes: %+v", nodes)
	}
	var got []string
	for _, m := range machines {
		got = append(got, m.ID+" "+m.Kind+" "+m.State)
	}
	want := []string{"100 lxc stopped", "101 vm running", "104 vm saved", "9000 vm template"}
	if !slices.Equal(got, want) {
		t.Fatalf("machines (those of an offline node are left out): %v", got)
	}
	if machines[1].CPU != 34.1 || machines[1].Uptime != 1036800 || machines[2].Name != "104" {
		t.Fatalf("details: %+v", machines)
	}
}

func TestProxmoxConfigAndSnapshots(t *testing.T) {
	var cfg map[string]any
	_ = json.Unmarshal([]byte(`{"onboot":1,"tags":"prod;ci","ostype":"l26","description":"GitLab\n","net0":"virtio=AA:BB,bridge=vmbr0,tag=10",
		"scsi0":"local-zfs:vm-101-disk-0,size=100G","scsi1":"local-zfs:vm-101-disk-1,size=20G","ide2":"local:iso/debian.iso,media=cdrom"}`), &cfg)
	info := &VirtInfo{}
	pveConfig(cfg, "vm", info)
	if !info.Autostart || info.System != "Linux" || info.Storage != "local-zfs" || info.Disk != 120<<30 || info.Networks[0] != "net0 · vmbr0 · VLAN 10" || len(info.Tags) != 2 {
		t.Fatalf("config: %+v", info)
	}
	var list []pveSnap
	_ = json.Unmarshal([]byte(`[{"name":"b","parent":"a","snaptime":200},{"name":"a","snaptime":100,"vmstate":1},{"name":"current","parent":"b"}]`), &list)
	snaps, current := pveSnapshots(list)
	if current != "b" || len(snaps) != 2 || snaps[0].Name != "a" || !snaps[0].Memory || snaps[1].Parent != "a" {
		t.Fatalf("snapshots: %q %+v", current, snaps)
	}
}

// fakePvesh records the calls and answers by the path.
type fakePvesh struct {
	mu      sync.Mutex
	calls   []string
	answers map[string]string
	fail    map[string]error
}

func (f *fakePvesh) run(_ context.Context, args ...string) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	line := strings.Join(args, " ")
	f.calls = append(f.calls, line)
	for k, err := range f.fail {
		if strings.Contains(line, k) {
			return nil, err
		}
	}
	for k, v := range f.answers {
		if strings.Contains(line, k) {
			return []byte(v), nil
		}
	}
	return nil, nil
}

func TestProxmoxRollbackAndForcedStop(t *testing.T) {
	f := &fakePvesh{answers: map[string]string{"status/current": `{"status":"stopped"}`}, fail: map[string]error{}}
	d := &pveDriver{run: f.run, poll: time.Millisecond}
	req := virtRequest{virtRef: virtRef{ID: "101", Kind: "vm", Node: "pve1"}, Snapshot: "before", First: true, Start: true}
	if err := d.rollback(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	all := strings.Join(f.calls, "\n")
	a, b, c := strings.Index(all, "--snapname before-rollback-"), strings.Index(all, "/snapshot/before/rollback"), strings.Index(all, "/status/start")
	if a < 0 || b < a || c < b {
		t.Fatalf("a snapshot first, the rollback, then the start:\n%s", all)
	}

	// a version without the option of overruling gets a plain stop
	f.calls, f.fail = nil, map[string]error{"--overrule-shutdown": errors.New("Unknown option: overrule-shutdown")}
	if err := d.action(context.Background(), virtRequest{virtRef: req.virtRef, Action: "stop", Force: true}); err != nil || len(f.calls) != 2 {
		t.Fatalf("forced stop: %v %v", err, f.calls)
	}
}

func TestProxmoxFollowsATaskID(t *testing.T) {
	f := &fakePvesh{answers: map[string]string{
		"/status/shutdown": `"UPID:pve1:0001:0002:0003:qmshutdown:101:root@pam:"`,
		"/tasks/":          `{"status":"stopped","exitstatus":"got timeout"}`,
	}, fail: map[string]error{}}
	d := &pveDriver{run: f.run, poll: time.Millisecond}
	err := d.action(context.Background(), virtRequest{virtRef: virtRef{ID: "101", Kind: "vm", Node: "pve1"}, Action: "shutdown"})
	if err == nil || err.Error() != "got timeout" {
		t.Fatalf("the failure of the task must be told: %v", err)
	}
}

func TestVirtChecksAndDanger(t *testing.T) {
	f := &fakePvesh{fail: map[string]error{}}
	m := newVirtModule(&pveDriver{run: f.run, poll: time.Millisecond})
	call := func(cmd CmdFunc, body string, dangerous bool) error {
		_, err := cmd(context.Background(), json.RawMessage(body), dangerous)
		return err
	}
	for _, bad := range []string{
		`{"id":"101; rm -rf /","kind":"vm","node":"pve1","action":"start"}`,
		`{"id":"101","kind":"vm","node":"../etc","action":"start"}`,
		`{"id":"101","kind":"lxc","node":"pve1","action":"reset"}`,
		`{"id":"101","kind":"vm","node":"pve1","action":"destroy"}`,
	} {
		if call(m.actionCmd, bad, true) == nil {
			t.Errorf("must be refused: %s", bad)
		}
	}
	if call(m.snapshotCmd("snapshot"), `{"id":"101","kind":"vm","node":"pve1","name":"current"}`, false) == nil {
		t.Error("the name current is taken by Proxmox")
	}
	stop := `{"id":"101","kind":"vm","node":"pve1","action":"stop"}`
	if err := call(m.actionCmd, stop, false); !errors.Is(err, errDangerous) {
		t.Errorf("a stop needs the confirmation: %v", err)
	}
	if err := call(m.snapshotCmd("rollback"), `{"id":"101","kind":"vm","node":"pve1","snapshot":"a1"}`, false); !errors.Is(err, errDangerous) {
		t.Errorf("a rollback needs the confirmation: %v", err)
	}
	if len(f.calls) != 0 {
		t.Fatalf("nothing may have run: %v", f.calls)
	}
	if err := call(m.actionCmd, stop, true); err != nil || len(f.calls) != 1 || f.calls[0] != "create /nodes/pve1/qemu/101/status/stop" {
		t.Fatalf("stop: %v %v", err, f.calls)
	}
}

func TestVirtTasksOneAtATime(t *testing.T) {
	tasks := newVirtTasks()
	tasks.quick = 10 * time.Millisecond
	release := make(chan struct{})
	if err := tasks.start("101", "shutdown", false, func(context.Context) error { <-release; return errors.New("got timeout") }); err != nil {
		t.Fatal(err)
	}
	if task := tasks.of("101"); task == nil || task.Action != "shutdown" || task.Error != "" {
		t.Fatalf("a running task: %+v", task)
	}
	if err := tasks.start("101", "reboot", false, func(context.Context) error { return nil }); !errors.Is(err, errBusy) {
		t.Fatalf("a busy machine takes nothing else: %v", err)
	}
	close(release)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if task := tasks.of("101"); task != nil && task.Error == "got timeout" {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if task := tasks.of("101"); task == nil || task.Error != "got timeout" {
		t.Fatalf("the failure stays to be seen: %+v", task)
	}
	if err := tasks.start("101", "stop", true, func(context.Context) error { return nil }); err != nil || tasks.of("101") != nil {
		t.Fatalf("a task that ends at once leaves nothing: %v %+v", err, tasks.of("101"))
	}
}

func TestHyperVReading(t *testing.T) {
	l, err := hvReadList([]byte(`{"host":"WIN-HV01","version":"Windows Server 2022","cpu":29,"cores":16,"mem":40,"max_mem":64,"machines":[
		{"id":"b","name":"SQL01","state":"Running","cpu":46,"cores":8,"mem":20,"startup":24,"uptime":100},
		{"id":"a","name":"DC01","state":"Stopping","mem":4,"startup":4},
		{"id":"c","name":"win11","state":"Saved","mem":0,"startup":4}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if l.Platform != "hyperv" || l.Machines[0].Name != "DC01" || l.Machines[0].Task.Action != "shutdown" || l.Machines[1].MaxMem != 24 || l.Machines[2].State != "saved" {
		t.Fatalf("list: %+v", l.Machines)
	}
	info, err := hvReadInfo([]byte(`{"state":"Running","autostart":true,"addresses":["fe80::1","10.0.1.11"],"networks":["External",""],"current":"AA",
		"snapshots":[{"id":"AA","name":"before","parent":"00000000-0000-0000-0000-000000000000","time":5,"type":"Standard","state":"Running"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if info.Current != "aa" || info.Snapshots[0].Parent != "" || !info.Snapshots[0].Memory || info.Snapshots[0].Type != "standard" || len(info.Addresses) != 1 || len(info.Networks) != 1 {
		t.Fatalf("info: %+v", info)
	}
	var env map[string]string
	d := &hvDriver{ps: func(_ context.Context, script string, e map[string]string) ([]byte, error) {
		env = e
		if strings.Contains(script, "O'Brien") {
			t.Error("a value of the panel is in the text of the script")
		}
		return nil, nil
	}}
	req := virtRequest{virtRef: virtRef{ID: "12345678-1234-1234-1234-123456789abc", Kind: "vm", Node: "WIN-HV01"}, Name: "O'Brien; exit"}
	if err := d.check(&req, "snapshot"); err != nil {
		t.Fatal(err)
	}
	if err := d.snapshot(context.Background(), req); err != nil || env["NAME"] != req.Name {
		t.Fatalf("the name goes through the environment: %v %v", err, env)
	}
}

func TestVirtListKeepsWhatTheHypervisorDoes(t *testing.T) {
	m := newVirtModule(&hvDriver{ps: func(context.Context, string, map[string]string) ([]byte, error) {
		return []byte(`{"host":"h","machines":[{"id":"a","name":"x","state":"Stopping"}]}`), nil
	}})
	out, err := m.listCmd(context.Background(), nil, false)
	if err != nil || out.(*VirtList).Machines[0].Task == nil || out.(*VirtList).Machines[0].Task.Action != "shutdown" {
		t.Fatalf("a machine that is stopping is busy: %v %+v", err, out)
	}
}
