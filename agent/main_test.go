package agent

import (
	"os"
	"testing"
)

// The tests of this package run on machines where a real agent may be installed (a server of the developer, a test machine): none of
// them may restart its service, stop its timers or arm a rollback of its binary. What reaches the init system is replaced for the whole
// run; a test that wants to see a call replaces it again and puts it back.
func TestMain(m *testing.M) {
	armRollbackFn = func(string, string) error { return nil }
	stopRollbackFn = func() {}
	restartServiceFn = func() error { return nil }
	prepareRollbackFn = func() {}
	os.Exit(m.Run())
}
