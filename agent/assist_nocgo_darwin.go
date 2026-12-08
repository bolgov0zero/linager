//go:build darwin && !cgo

package agent

import (
	"context"
	"errors"
)

// macAssistBuilt: reading the screen needs cgo; a build without it (development only) does not offer the Assistant.
const macAssistBuilt = false

// RunAssistHelper is not available without cgo.
func RunAssistHelper(context.Context, string, int) (int, error) {
	return helperExitScreen, errors.New("this build cannot read the screen")
}
