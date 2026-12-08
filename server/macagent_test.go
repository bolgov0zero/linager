package server

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bolgov0zero/linager/internal/release"
)

func TestJoinMacScript(t *testing.T) {
	s := joinMacScriptText("panel.example.com:9443", "SHA256:abc", "sha256//pin=", "lj_token", strings.Repeat("a", 64))
	for _, want := range []string{"SERVER='panel.example.com:9443'", "FP='SHA256:abc'", "PIN='sha256//pin='", "binary?arch=darwin_arm64",
		`[ "${ver%%.*}" -ge 14 ]`, `agent install --server "$SERVER"`, "printf 'Downloading the agent from %s ...\\n'"} {
		if !strings.Contains(s, want) {
			t.Errorf("no %q in\n%s", want, s)
		}
	}
	if strings.Contains(s, "%!") {
		t.Fatalf("a broken format:\n%s", s)
	}
	if sh, err := exec.LookPath("sh"); err == nil {
		f := filepath.Join(t.TempDir(), "join.sh")
		if err := os.WriteFile(f, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
		if out, err := exec.Command(sh, "-n", f).CombinedOutput(); err != nil { //nolint:gosec // the shell of the system checks our own script
			t.Fatalf("the script does not parse: %s", out)
		}
	}
	if cmd := macInstallCommand("panel.example.com", "9443", "sha256//pin=", "lj_x"); cmd !=
		"curl -fsS --insecure --pinnedpubkey 'sha256//pin=' 'https://panel.example.com:9443/v1/join/lj_x/macos' | sudo sh" {
		t.Fatal(cmd)
	}
}

func TestMacServiceNamesAndReleaseFile(t *testing.T) {
	if !validServiceName("com.openssh.sshd", "macOS 26.2") || validServiceName("a b", "macOS 26.2") || validServiceName("../x", "macOS 26.2") {
		t.Error("labels of launchd")
	}
	if validServiceName("com.openssh.sshd", "Debian GNU/Linux 12") || !validServiceName("ssh.service", "Debian GNU/Linux 12") {
		t.Error("units of systemd are as before")
	}
	m := release.Manifest{Assets: map[string]release.Asset{release.DarwinKey: {Name: release.DarwinBinaryAsset, SHA256: "x"}}}
	if name, ok := releaseBinary(m, release.DarwinKey); !ok || name != release.DarwinBinaryAsset {
		t.Error("the macOS agent is served", name, ok)
	}
	m.Assets[release.DarwinKey] = release.Asset{Name: "../../etc/passwd", SHA256: "x"}
	if _, ok := releaseBinary(m, release.DarwinKey); ok {
		t.Error("only the known file name is served")
	}
}
