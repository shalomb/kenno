package cmd

import (
	"runtime/debug"
	"testing"
)

func TestResolveBuild(t *testing.T) {
	info := func(version string, settings ...debug.BuildSetting) *debug.BuildInfo {
		return &debug.BuildInfo{Main: debug.Module{Version: version}, Settings: settings}
	}
	revision := debug.BuildSetting{Key: "vcs.revision", Value: "abc123"}

	tests := []struct {
		name                    string
		version, commit         string
		info                    *debug.BuildInfo
		wantVersion, wantCommit string
	}{
		{"go install uses the module version", "dev", "unknown", info("v0.1.0"), "v0.1.0", "unknown"},
		{"go build in a checkout uses the revision", "dev", "unknown", info("(devel)", revision), "dev", "abc123"},
		{"values set by make win", "v0.2.0", "def456", info("v0.1.0", revision), "v0.2.0", "def456"},
		{"empty module version keeps the default", "dev", "unknown", info(""), "dev", "unknown"},
		{"no build information keeps the defaults", "dev", "unknown", nil, "dev", "unknown"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			version, commit := resolveBuild(tt.version, tt.commit, tt.info)
			if version != tt.wantVersion || commit != tt.wantCommit {
				t.Errorf("got %q, %q; want %q, %q", version, commit, tt.wantVersion, tt.wantCommit)
			}
		})
	}
}
