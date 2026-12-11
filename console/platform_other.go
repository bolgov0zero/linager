//go:build !windows

package console

import (
	"errors"
	"os"
)

var errNotWindows = errors.New("not Windows")

var win = winOps{
	service: func() Service { return Service{State: "unknown"} },
	restart: func() error { return errNotWindows },
	remove:  func(bool) error { return errNotWindows },
}

// elevated reports whether the user is root.
func elevated() bool { return os.Geteuid() == 0 }

func defaultLayout() Layout { return unixLayout() }
