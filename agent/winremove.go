package agent

import (
	"regexp"
	"strings"
)

var productCodeRe = regexp.MustCompile(`^\{[0-9A-Fa-f]{8}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{12}\}$`)

// removeScript is the PowerShell that removes the package of the agent after the caller has exited (the package
// cannot replace a program that runs). With purge the keys and the settings go too, but only after a successful
// removal. code is a product code (productCodeRe); dataRoot is the folder of the agent in ProgramData.
func removeScript(code string, purge bool, dataRoot string) string {
	s := "Start-Sleep -Seconds 2; $p = Start-Process msiexec.exe -ArgumentList '/x','" + code + "','/qb','/norestart' -Wait -PassThru"
	if purge {
		s += "; if ($p.ExitCode -eq 0 -or $p.ExitCode -eq 3010) { Remove-Item -Recurse -Force -ErrorAction SilentlyContinue -LiteralPath '" +
			strings.ReplaceAll(dataRoot, "'", "''") + `','HKLM:\SOFTWARE\Linager' }`
	}
	return s
}
