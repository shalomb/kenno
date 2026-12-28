package cmd

import (
	"os"
	"os/exec"
	"os/user"
	"strings"
	"testing"
)

// Tests (and binaries they run) must never read or migrate the real user's
// cache: running kenno adopts ~/.cache/gum (BR-002), which once moved a
// developer's live index during `make check`.
func TestTestsRunInAnIsolatedHome(t *testing.T) {
	u, err := user.Current()
	if err != nil {
		t.Skip("no current user")
	}
	if os.Getenv("HOME") == u.HomeDir {
		t.Errorf("HOME is the real home %q; tests must run in an isolated HOME", u.HomeDir)
	}
	for _, env := range []string{"XDG_CACHE_HOME", "XDG_CONFIG_HOME"} {
		if v := os.Getenv(env); v == "" {
			t.Errorf("%s unset; tests must pin it to an isolated dir", env)
		}
	}
}

// TestMain gives every test in this package, and every binary it runs,
// a throwaway HOME and XDG dirs.
func TestMain(m *testing.M) {
	home, err := os.MkdirTemp("", "kenno-test-home-")
	if err != nil {
		panic(err)
	}
	// Go derives its caches from HOME. Keep the real ones, or buildKenno
	// recompiles the standard library in every run.
	for _, env := range []string{"GOCACHE", "GOMODCACHE"} {
		out, err := exec.Command("go", "env", env).Output()
		if err != nil {
			panic(err)
		}
		os.Setenv(env, strings.TrimSpace(string(out)))
	}
	for env, dir := range map[string]string{
		"HOME":            home,
		"XDG_CACHE_HOME":  home + "/.cache",
		"XDG_CONFIG_HOME": home + "/.config",
		"XDG_DATA_HOME":   home + "/.local/share",
	} {
		os.Setenv(env, dir)
	}
	code := m.Run()
	os.RemoveAll(home)
	os.Exit(code)
}
