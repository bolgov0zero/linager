package agent

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The history of commands of a shell, for the terminal of the panel: it is read from the file the shell itself keeps, of the
// account the terminal is open as. Nothing is collected by the agent; a command typed into a shell is there when the shell
// wrote it (bash of a terminal of the panel writes after every command, see termEnv; zsh writes when it ends).

const (
	histMaxRead     = 1 << 20 // the end of a long file is enough
	histMaxCommands = 500
	histMaxLen      = 2000
)

// termHistory is the answer of the command "terminal.history".
type termHistory struct {
	// Supported is false when the shell keeps no history (cmd.exe, a shell that is not known).
	Supported bool `json:"supported"`
	// Account is whose history it is.
	Account string `json:"account"`
	// Commands are the newest first, each once.
	Commands []string `json:"commands"`
}

// The kinds of history files.
const (
	histBash = "bash"
	histZsh  = "zsh"
	histPS   = "powershell"
)

func termHistoryCmd(_ context.Context, raw json.RawMessage, _ bool) (any, error) {
	var p struct {
		User string `json:"user"`
	}
	_ = json.Unmarshal(raw, &p)
	account, path, kind, err := termHistoryFile(p.User)
	if err != nil {
		return nil, err
	}
	res := termHistory{Account: account, Commands: []string{}}
	if kind == "" {
		return res, nil
	}
	res.Supported = true
	f, err := openHistory(path)
	if errors.Is(err, os.ErrNotExist) {
		return res, nil // nothing was typed yet
	}
	if err != nil {
		return nil, errors.New("the history file cannot be read")
	}
	defer func() { _ = f.Close() }()
	data, err := readTail(f, histMaxRead)
	if err != nil {
		return nil, errors.New("the history file cannot be read")
	}
	res.Commands = recentCommands(parseHistory(kind, data))
	return res, nil
}

// readTail reads the last max bytes of a file, from the start of a line.
func readTail(f *os.File, max int64) ([]byte, error) {
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() {
		return nil, errors.New("not a file")
	}
	cut := st.Size() > max
	if cut {
		if _, err := f.Seek(st.Size()-max, io.SeekStart); err != nil {
			return nil, err
		}
	}
	data, err := io.ReadAll(io.LimitReader(f, max))
	if err != nil {
		return nil, err
	}
	if cut {
		if i := strings.IndexByte(string(data), '\n'); i >= 0 {
			data = data[i+1:]
		}
	}
	return data, nil
}

var (
	bashStamp = regexp.MustCompile(`^#\d+$`)       // written with HISTTIMEFORMAT
	zshStamp  = regexp.MustCompile(`^: *\d+:\d+;`) // the extended history of zsh
)

// parseHistory splits a history file into its commands, the oldest first.
func parseHistory(kind string, data []byte) []string {
	if kind == histZsh {
		data = unmetafy(data)
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	var out []string
	open := false // the previous command goes on
	for _, line := range lines {
		if kind == histBash {
			if !bashStamp.MatchString(line) {
				out = append(out, line)
			}
			continue
		}
		if kind == histZsh && !open {
			line = zshStamp.ReplaceAllString(line, "")
		}
		// a command of several lines: zsh ends a line that goes on with "\", PowerShell with "`"
		mark := byte('\\')
		if kind == histPS {
			mark = '`'
		}
		n := len(line) - len(strings.TrimRight(line, string(mark)))
		more := n%2 == 1
		if more {
			line = line[:len(line)-1]
		}
		if open {
			out[len(out)-1] += "\n" + line
		} else {
			out = append(out, line)
		}
		open = more
	}
	return out
}

// unmetafy undoes how zsh writes bytes it treats as its own (most letters that are not Latin): 0x83 and the byte xor 0x20.
func unmetafy(data []byte) []byte {
	out := make([]byte, 0, len(data))
	for i := 0; i < len(data); i++ {
		if data[i] == 0x83 && i+1 < len(data) {
			i++
			out = append(out, data[i]^0x20)
			continue
		}
		out = append(out, data[i])
	}
	return out
}

// recentCommands turns the commands of a file into the list of the panel: the newest first, each once. A command with control
// characters is left out: typed into a terminal it would act by itself.
func recentCommands(all []string) []string {
	out := []string{}
	seen := map[string]bool{}
	for i := len(all) - 1; i >= 0 && len(out) < histMaxCommands; i-- {
		c := strings.TrimRight(all[i], " \t\n")
		if strings.TrimSpace(c) == "" || len(c) > histMaxLen || seen[c] || !utf8.ValidString(c) ||
			strings.ContainsFunc(c, func(r rune) bool { return r != '\n' && r != '\t' && unicode.IsControl(r) }) {
			continue
		}
		seen[c] = true
		out = append(out, c)
	}
	return out
}
