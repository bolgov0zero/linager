//go:build darwin

package agent

import "testing"

func TestParseLsofCwd(t *testing.T) {
	dir, uid, _, err := parseLsofCwd([]byte("p501\nu501\nfcwd\nn/Users/anna/work\n"))
	if err != nil || dir != "/Users/anna/work" || uid != 501 {
		t.Errorf("%q %d %v", dir, uid, err)
	}
	// the first process that has a folder wins; a process without one is skipped
	dir, uid, _, err = parseLsofCwd([]byte("p10\nu0\nfcwd\nnnot-a-path\np11\nu502\nfcwd\nn/tmp\n"))
	if err != nil || dir != "/tmp" || uid != 502 {
		t.Errorf("%q %d %v", dir, uid, err)
	}
	if _, _, _, err := parseLsofCwd([]byte("")); err == nil {
		t.Error("nothing to read is not a folder")
	}
}
