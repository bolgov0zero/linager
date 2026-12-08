//go:build darwin && !cgo

package agent

// readDarwinCounters needs the Mach interface: a build without cgo (development only) has no processor, memory and
// traffic figures. The released agent is built on a Mac with cgo.
func readDarwinCounters() darwinCounters { return darwinCounters{} }
