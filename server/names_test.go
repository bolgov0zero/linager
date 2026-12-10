package server

import (
	"slices"
	"testing"
)

func TestCompareNames(t *testing.T) {
	got := []string{"srv10", "Web", "srv2", "cloudVPN-ru", "cloudSRV-web", "srv02a", "web-1"}
	slices.SortFunc(got, compareNames)
	want := []string{"cloudSRV-web", "cloudVPN-ru", "srv2", "srv02a", "srv10", "Web", "web-1"}
	if !slices.Equal(got, want) {
		t.Fatalf("order = %v, want %v", got, want)
	}
}
