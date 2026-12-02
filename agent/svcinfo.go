package agent

// UnitInfo is what the dialog of one service shows beyond its row in the list. Zero values mean "not known".
type UnitInfo struct {
	PID    int    `json:"pid"`
	Since  int64  `json:"since"`  // when the service started, unix seconds
	Memory uint64 `json:"memory"` // bytes
	// Shared is set when the process hosts other services as well (Windows svchost): the memory is of all of them.
	Shared bool `json:"shared"`
}
