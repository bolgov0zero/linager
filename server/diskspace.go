package server

import (
	"context"
	"fmt"

	"golang.org/x/sys/unix"

	"github.com/bolgov0zero/linager/server/store"
)

// DiskUsage is the file system of the database as df counts it: Total is what is used plus what can still be written.
type DiskUsage struct {
	Total, Avail uint64
}

// DiskProbe measures the disk; ok is false when it cannot be measured.
type DiskProbe func() (DiskUsage, bool)

// pathUsage measures the file system a path is on.
func pathUsage(path string) (DiskUsage, bool) {
	var st unix.Statfs_t
	if path == "" || unix.Statfs(path, &st) != nil || st.Blocks == 0 {
		return DiskUsage{}, false
	}
	bs := uint64(st.Bsize) //nolint:gosec // block size is positive
	used := (st.Blocks - st.Bfree) * bs
	avail := st.Bavail * bs
	return DiskUsage{Total: used + avail, Avail: avail}, true
}

// databaseDisk finds the file system of the database (PostgreSQL is always local). The account of the server may not be
// allowed to ask where the data is, so the places of Debian and Ubuntu are tried; dataDir is the last resort, as the
// database is on the same disk unless somebody moved it. nil: nothing can be measured.
func databaseDisk(ctx context.Context, db *store.Store, dataDir string) DiskProbe {
	dir, major := db.DataDirectory(ctx)
	for _, p := range []string{dir, fmt.Sprintf("/var/lib/postgresql/%d/main", major), "/var/lib/postgresql", dataDir} {
		if _, ok := pathUsage(p); ok {
			return func() (DiskUsage, bool) { return pathUsage(p) }
		}
	}
	return nil
}
