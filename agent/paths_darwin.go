package agent

// Where the agent keeps its identity and its configuration on macOS.
const (
	DefaultDataDir    = "/Library/Application Support/Linager/agent"
	DefaultConfigPath = "/Library/Application Support/Linager/agent.yaml"
)

// secureDir limits a directory to its owner: the 0700 mode of MkdirAll already does it.
func secureDir(string) error { return nil }
