package release

import "testing"

func TestHostAssetByPlatform(t *testing.T) {
	m := Manifest{SHA256: "a", Assets: map[string]Asset{
		ArchARM64:  {Name: BinaryAsset(ArchARM64), SHA256: "linux"},
		DarwinKey:  {Name: DarwinBinaryAsset, SHA256: "mac"},
		WindowsKey: {Name: WindowsBinaryAsset, SHA256: "win"},
	}}
	wasOS, wasArch := hostOS, HostArch
	defer func() { hostOS, HostArch = wasOS, wasArch }()
	HostArch = ArchARM64
	for os, want := range map[string][2]string{
		"linux": {ArchARM64, "linux"}, "darwin": {DarwinKey, "mac"}, "windows": {WindowsKey, "win"},
	} {
		hostOS = os
		a, ok := m.HostAsset()
		if HostKey() != want[0] || !ok || a.SHA256 != want[1] {
			t.Errorf("%s: %s %v %v", os, HostKey(), a, ok)
		}
	}
	// the macOS entry does not become an architecture: a server that updates itself never takes it for its own binary
	if _, ok := m.AssetList()[DarwinKey]; ok {
		t.Error("the macOS binary is not one of the Linux architectures")
	}
}
