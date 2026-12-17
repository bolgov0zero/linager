//go:build windows

package agent

import (
	"encoding/base64"
	"errors"
	"os"
	"os/user"
	"path/filepath"
	"strings"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The folder of a PowerShell is not the folder of its process: "cd" changes the location of the PowerShell, and the process keeps
// the folder it started in. So a terminal that starts PowerShell lets its prompt write the folder into a file of its own, and the
// folder of the process is only the answer for cmd.exe (whose "cd" does change it) and for a prompt that has not run yet.

// utf8BOM is what some writers put in front of a UTF-8 file.
const utf8BOM = "\xef\xbb\xbf"

// termCwdFile is the file that the prompt of the shell of a terminal writes its folder to.
func termCwdFile(tid string) string {
	if !termIDRe.MatchString(tid) {
		return ""
	}
	return filepath.Join(os.TempDir(), "linager-term-"+tid+".cwd")
}

// psPromptScript wraps the prompt of PowerShell (the one the profile made, if it did) so that every prompt first writes the folder
// of the FileSystem location into file. A failure never reaches the person: the prompt is shown as it was.
func psPromptScript(file string) string {
	q := strings.ReplaceAll(file, "'", "''")
	return `$global:__lgPrompt = $function:prompt
function global:prompt {
  try { $l = Get-Location; if ($l.Provider.Name -eq 'FileSystem') { [IO.File]::WriteAllText('` + q + `', $l.ProviderPath) } } catch {}
  if ($global:__lgPrompt) { & $global:__lgPrompt } else { 'PS ' + $(Get-Location) + '> ' }
}`
}

// psEncoded is a script as -EncodedCommand wants it: UTF-16 little endian in base64.
func psEncoded(script string) string {
	u := utf16.Encode([]rune(script))
	b := make([]byte, 0, len(u)*2)
	for _, c := range u {
		b = append(b, byte(c), byte(c>>8))
	}
	return base64.StdEncoding.EncodeToString(b)
}

// shellCommandTracked is the command line of a terminal whose PowerShell reports its folder to file; where there is no
// PowerShell it is the plain shell.
func shellCommandTracked(file string) string {
	p := powerShellPath()
	if file == "" || !filepath.IsAbs(p) {
		return shellCommand()
	}
	return `"` + p + `" -NoLogo -NoExit -EncodedCommand ` + psEncoded(psPromptScript(file))
}

// windowsTermWhere finds the folder of the shell of a terminal: what its prompt wrote, or else the folder of its process.
func windowsTermWhere(proc windows.Handle, file string) termWhere {
	who := "SYSTEM"
	if u, err := user.Current(); err == nil && u.Username != "" {
		who = u.Username
	}
	return func() (termPlace, error) {
		if file != "" {
			if b, err := os.ReadFile(file); err == nil { //nolint:gosec // the file of this terminal
				if dir := strings.TrimSpace(strings.TrimPrefix(string(b), utf8BOM)); dir != "" {
					return termPlace{Dir: dir, User: who}, nil
				}
			}
		}
		dir, err := processCwd(proc)
		if err != nil {
			return termPlace{}, err
		}
		return termPlace{Dir: dir, User: who}, nil
	}
}

// processCwd reads the current folder out of the memory of a process: the block of parameters that the process block points to.
func processCwd(h windows.Handle) (string, error) {
	var pbi windows.PROCESS_BASIC_INFORMATION
	if err := windows.NtQueryInformationProcess(h, windows.ProcessBasicInformation, unsafe.Pointer(&pbi), uint32(unsafe.Sizeof(pbi)), nil); err != nil { //nolint:gosec // the size of a fixed struct
		return "", errors.New("cannot find the folder of the terminal")
	}
	if pbi.PebBaseAddress == nil {
		return "", errors.New("cannot find the folder of the terminal")
	}
	read := func(addr uintptr, dst unsafe.Pointer, n uintptr) error {
		var got uintptr
		if err := windows.ReadProcessMemory(h, addr, (*byte)(dst), n, &got); err != nil || got != n {
			return errors.New("cannot find the folder of the terminal")
		}
		return nil
	}
	var peb windows.PEB
	if err := read(uintptr(unsafe.Pointer(pbi.PebBaseAddress)), unsafe.Pointer(&peb), unsafe.Sizeof(peb)); err != nil {
		return "", err
	}
	var params windows.RTL_USER_PROCESS_PARAMETERS
	if err := read(uintptr(unsafe.Pointer(peb.ProcessParameters)), unsafe.Pointer(&params), unsafe.Sizeof(params)); err != nil {
		return "", err
	}
	cur := params.CurrentDirectory.DosPath
	if cur.Length == 0 || cur.Buffer == nil || cur.Length > 32768 {
		return "", errors.New("cannot find the folder of the terminal")
	}
	buf := make([]uint16, cur.Length/2)
	if err := read(uintptr(unsafe.Pointer(cur.Buffer)), unsafe.Pointer(&buf[0]), uintptr(cur.Length)); err != nil {
		return "", err
	}
	return strings.TrimRight(windows.UTF16ToString(buf), `\`) + `\`, nil
}
