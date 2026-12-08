//go:build darwin && !cgo

package agent

import (
	"context"
	"errors"
)

// macAssistBuilt: reading the screen needs cgo; a build without it (development only) does not offer the Assistant.
const macAssistBuilt = false

func screenAllowed(bool) bool { return false }

func inputAllowed(bool) bool { return false }

// RunPermissionsWindow is not available without cgo.
func RunPermissionsWindow(bool, string, string, bool) error {
	return errors.New("this build has no window")
}

// RunAssistHelper is not available without cgo.
func RunAssistHelper(context.Context, string, int) (int, error) {
	return helperExitScreen, errors.New("this build cannot read the screen")
}
