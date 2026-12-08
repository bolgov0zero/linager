//go:build !windows && !darwin

package agent

import (
	"os"
	"sort"
)

// listFilesystems reads the mounted real filesystems and their usage (the numbers are the same as df shows).
func listFilesystems() []fsInfo {
	b, _ := os.ReadFile("/proc/mounts")
	var out []fsInfo
	for _, mt := range parseMounts(string(b)) {
		st, ok := statfs.stat(mt.point)
		if !ok || st.Blocks == 0 {
			continue
		}
		bs := uint64(st.Bsize) //nolint:gosec // block size is positive
		out = append(out, fsInfo{mount: mt.point, device: mt.device, fs: mt.fs, total: st.Blocks * bs, used: (st.Blocks - st.Bfree) * bs,
			avail: st.Bavail * bs, files: st.Files, free: st.Ffree})
	}
	sort.Slice(out, func(i, j int) bool { return len(out[i].mount) < len(out[j].mount) })
	return out
}
