//go:build windows

package winjoin

import (
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// windowsPowerShell runs script in Windows PowerShell, with extra environment variables, and returns what it printed.
func windowsPowerShell(script string, extra ...string) (string, error) {
	root := os.Getenv("SystemRoot")
	ps := filepath.Join(root, "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	cmd := exec.Command(ps, "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", script)
	var env []string
	for _, e := range os.Environ() { // a PowerShell 7 parent hands down a module path that Windows PowerShell cannot use
		if !strings.HasPrefix(strings.ToUpper(e), "PSMODULEPATH=") {
			env = append(env, e)
		}
	}
	cmd.Env = append(env, extra...)
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// runPin runs the pin code against url with the fingerprint fp.
func runPin(t *testing.T, fp, url string) (string, error) {
	t.Helper()
	return windowsPowerShell(PinSetup(fp) + "; (New-Object Net.WebClient).DownloadString(" + psq(url) + ")")
}

// The command and the script are run by Windows PowerShell on someone else's computer: its parser must accept both.
func TestPowerShellParsesTheCommandAndTheScript(t *testing.T) {
	const check = `$e = $null; [void][System.Management.Automation.Language.Parser]::ParseFile($env:LINAGER_SCRIPT, [ref]$null, [ref]$e); $e | ForEach-Object { $_.ToString() }; exit @($e).Count`
	for name, text := range map[string]string{
		"command": InstallCommand("panel.example.com", "9443", "SHA256:abc", "lk_secret"),
		"script":  ScriptText("panel.example.com:9443", "SHA256:agent", "SHA256:pin", "lk_secret", "deadbeef"),
	} {
		path := filepath.Join(t.TempDir(), name+".ps1")
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		if out, err := windowsPowerShell(check, "LINAGER_SCRIPT="+path); err != nil {
			t.Errorf("%s: %v\n%s", name, err, out)
		}
	}
}

// The pin of the install command must accept the certificate of the server with that fingerprint and refuse any other.
func TestPowerShellPinAcceptsOnlyTheRightCertificate(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("hello-from-the-panel")) }))
	defer srv.Close()
	sum := sha256.Sum256(srv.Certificate().Raw)
	good := "SHA256:" + strings.TrimRight(base64.StdEncoding.EncodeToString(sum[:]), "=")
	out, err := runPin(t, good, srv.URL)
	if err != nil || !strings.Contains(out, "hello-from-the-panel") {
		t.Fatalf("the right fingerprint must be accepted: %v %q", err, out)
	}
	out, err = runPin(t, "SHA256:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", srv.URL)
	if err == nil || strings.Contains(out, "hello-from-the-panel") {
		t.Fatalf("another fingerprint must be refused: %v %q", err, out)
	}
}
