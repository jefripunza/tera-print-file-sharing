package version

import (
	"strings"
	"testing"
)

func TestGetReturnsDefaultsAndFormattedString(t *testing.T) {
	origV, origC, origB := Version, Commit, BuildDate
	t.Cleanup(func() {
		Version, Commit, BuildDate = origV, origC, origB
	})

	Version, Commit, BuildDate = "", "", ""
	info := Get()
	if info.Version != "dev" || info.Commit != "none" || info.BuildDate != "unknown" {
		t.Fatalf("fallback Info tidak sesuai: %+v", info)
	}

	Version = "v1.2.3"
	Commit = "abc1234"
	BuildDate = "2026-12-12T04:10:00Z"
	info = Get()
	if info.Version != "v1.2.3" || info.Commit != "abc1234" || info.BuildDate != "2026-12-12T04:10:00Z" {
		t.Fatalf("Info custom tidak sesuai: %+v", info)
	}

	formatted := info.String()
	if !strings.Contains(formatted, "v1.2.3") || !strings.Contains(formatted, "abc1234") {
		t.Fatalf("String() tidak memuat versi dan commit: %q", formatted)
	}
}
