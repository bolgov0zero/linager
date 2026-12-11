package agent

import (
	"strings"
	"testing"
)

func TestRemoveScript(t *testing.T) {
	const code = "{833FBE7E-3460-4B6C-A90F-073ECD37A330}"
	if !productCodeRe.MatchString(code) || productCodeRe.MatchString("LinagerAgent") || productCodeRe.MatchString(code+"';calc;'") {
		t.Fatal("product code check")
	}
	keep := removeScript(code, false, `C:\ProgramData\Linager`)
	if !strings.Contains(keep, "'/x','"+code+"'") || strings.Contains(keep, "Remove-Item") {
		t.Fatalf("keeping the keys must not delete anything: %s", keep)
	}
	purge := removeScript(code, true, `C:\Pro'gram\Linager`)
	if !strings.Contains(purge, "ExitCode -eq 0") || !strings.Contains(purge, `'C:\Pro''gram\Linager','HKLM:\SOFTWARE\Linager'`) {
		t.Fatalf("purge: %s", purge)
	}
}
