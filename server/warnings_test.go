package server

import (
	"reflect"
	"testing"

	"github.com/bolgov0zero/linager/internal/protocol"
)

func TestProblemsOfCountsOnlyWhatIsChosen(t *testing.T) {
	sick := serverCard{Online: true, Sample: &protocol.Sample{CPU: 80, MemPct: 50, DiskPct: 85, FailedServices: 2, RebootRequired: true, Updates: 3, ImageUpdates: 7}}
	all := warnSet(warnKinds)
	if got := problemsOf(sick, all, "unsupported"); !reflect.DeepEqual(got, []string{"cpu", "disk", "svc", "reboot", "img", "agent"}) {
		t.Fatalf("everything counts: %v", got)
	}
	if got := problemsOf(sick, warnSet(warnDefault), "unsupported"); !reflect.DeepEqual(got, []string{"cpu", "disk", "svc", "reboot"}) {
		t.Fatalf("the default: %v", got)
	}
	if got := problemsOf(sick, warnSet([]string{"mem", "upd"}), ""); len(got) != 0 || got == nil {
		t.Fatalf("a device with nothing that counts has an empty list, not nil: %#v", got)
	}
	// the limits are strict: 75, 85, 80 are not trouble, 10 updates are
	edge := serverCard{Online: true, Sample: &protocol.Sample{CPU: 75, MemPct: 85, DiskPct: 80, Updates: 10, ImageUpdates: 4}}
	if got := problemsOf(edge, all, "current"); !reflect.DeepEqual(got, []string{"upd"}) {
		t.Fatalf("at the limits: %v", got)
	}
	// no sample, no unknown "-1" images
	if got := problemsOf(serverCard{Online: true}, all, ""); len(got) != 0 {
		t.Fatalf("no sample: %v", got)
	}
	if got := problemsOf(serverCard{Online: true, Sample: &protocol.Sample{ImageUpdates: -1}}, all, ""); len(got) != 0 {
		t.Fatalf("unknown images: %v", got)
	}
}

func TestAnOfflineDeviceHasOnlyTheTroubleOfBeingOffline(t *testing.T) {
	off := serverCard{Online: false, Sample: &protocol.Sample{CPU: 99, Updates: 50}}
	if got := problemsOf(off, warnSet(warnDefault), ""); len(got) != 0 {
		t.Fatalf("an offline device is not a problem by default: %v", got)
	}
	if got := problemsOf(off, warnSet([]string{"cpu", "off"}), ""); !reflect.DeepEqual(got, []string{"off"}) {
		t.Fatalf("offline counts when chosen: %v", got)
	}
}

func TestWarnSetDropsWhatIsNotAKind(t *testing.T) {
	if got := warnList(warnSet([]string{"disk", "nonsense", "cpu", "cpu"})); !reflect.DeepEqual(got, []string{"cpu", "disk"}) {
		t.Fatalf("%v", got)
	}
}
