package cmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const (
	ghSucceeds = "echo shalomb"
	ghFails    = "exit 1"
)

// cloneEnv is an isolated HOME with a stub gh first on PATH.
type cloneEnv struct {
	home, ghCalled string
	env            []string
}

func newCloneEnv(t *testing.T, gh string) cloneEnv {
	t.Helper()
	home, bin := t.TempDir(), t.TempDir()
	e := cloneEnv{home: home, ghCalled: filepath.Join(bin, "gh-called"), env: []string{
		"HOME=" + home,
		"XDG_CONFIG_HOME=" + filepath.Join(home, ".config"),
		"XDG_CACHE_HOME=" + filepath.Join(home, ".cache"),
		"XDG_DATA_HOME=" + filepath.Join(home, ".local/share"),
		"PATH=" + bin + string(os.PathListSeparator) + os.Getenv("PATH"),
		"GIT_CONFIG_NOSYSTEM=1",
	}}
	stub := "#!/bin/sh\ntouch '" + e.ghCalled + "'\n" + gh + "\n"
	if err := os.WriteFile(filepath.Join(bin, "gh"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	return e
}

func (e cloneEnv) run(t *testing.T, name string, args ...string) string {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Env, cmd.Dir = e.env, e.home
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
	return string(out)
}

// setOwners configures config.yaml github_user and git github.user; "" skips.
func (e cloneEnv) setOwners(t *testing.T, yamlUser, gitUser string) {
	t.Helper()
	if yamlUser != "" {
		dir := filepath.Join(e.home, ".config", "kenno")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		data := []byte("github_user: " + yamlUser + "\n")
		if err := os.WriteFile(filepath.Join(dir, "config.yaml"), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if gitUser != "" {
		e.run(t, "git", "config", "--global", "github.user", gitUser)
	}
}

func (e cloneEnv) assertSuggests(t *testing.T, repo, want string) {
	t.Helper()
	out := e.run(t, buildKenno(t), "clone", "--suggest", repo)
	line, _, _ := strings.Cut(out, "\n")
	if suffix := " would be cloned to: " + filepath.Join(e.home, want); !strings.HasSuffix(line, suffix) {
		t.Errorf("clone --suggest %s = %q, want suffix %q", repo, line, suffix)
	}
}

func TestCloneLocationComesFromLocalConfigOnly(t *testing.T) {
	tests := []struct {
		name, yamlUser, gitUser, repo, want string
	}{
		{"no owner", "", "", "shalomb/kenno", "projects/shalomb/kenno"},
		{"git github.user", "", "shalomb", "shalomb/kenno", "shalomb/kenno"},
		{"config github_user", "shalomb", "", "shalomb/kenno", "shalomb/kenno"},
		{"config wins over git", "shalomb", "other", "shalomb/kenno", "shalomb/kenno"},
		{"git owner overridden", "shalomb", "other", "other/kenno", "projects/other/kenno"},
		{"configured spelling", "shalomb", "", "Shalomb/kenno", "shalomb/kenno"},
		{"third party", "shalomb", "", "kubernetes/kubectl", "projects/kubernetes/kubectl"},
	}
	for _, tt := range tests {
		for ghName, gh := range map[string]string{"gh ok": ghSucceeds, "gh down": ghFails} {
			t.Run(tt.name+"/"+ghName, func(t *testing.T) {
				e := newCloneEnv(t, gh)
				e.setOwners(t, tt.yamlUser, tt.gitUser)
				e.assertSuggests(t, tt.repo, tt.want)
				if _, err := os.Stat(e.ghCalled); err == nil {
					t.Error("clone called gh")
				}
			})
		}
	}
}

func TestCloneSpellingsShareOnePath(t *testing.T) {
	e := newCloneEnv(t, ghFails)
	for _, repo := range []string{
		"acme/tool",
		"acme/tool.git",
		"acme/tool/",
		"https://github.com/acme/tool",
		"https://github.com/acme/tool.git",
		"https://github.com/acme/tool/",
		"https://github.com/acme/tool.git/",
		"git@github.com:acme/tool",
		"git@github.com:acme/tool.git",
	} {
		e.assertSuggests(t, repo, "projects/acme/tool")
	}
}

func TestCloneRejectsInvalidRepositories(t *testing.T) {
	e := newCloneEnv(t, ghFails)
	for _, repo := range []string{
		"", "tool", "/tool", "acme/", "acme//tool", "acme/tool//", "acme/tool/extra",
		"./tool", "../tool", "acme/.", "acme/..", "acme/..git", "acme/.git",
		"https://github.com/acme", "https://github.com/acme/tool/tree/main",
		"https://github.com/../tool", "git@github.com:acme", "git@github.com:acme/..",
		"https://gitlab.com/acme/tool",
	} {
		out := e.run(t, buildKenno(t), "clone", "--suggest", repo)
		if want := "Invalid repository format: " + repo + "\n"; out != want {
			t.Errorf("clone --suggest %q = %q, want %q", repo, out, want)
		}
	}
}

func TestCloneLandsAtSuggestedPath(t *testing.T) {
	tests := []struct{ repo, want string }{
		{"Shalomb/kenno", "shalomb/kenno"},
		{"https://github.com/acme/tool.git/", "projects/acme/tool"},
	}
	e := newCloneEnv(t, ghFails)
	e.setOwners(t, "shalomb", "")
	// Serve https://github.com/ from local repositories, so no network is needed.
	remote := t.TempDir()
	e.run(t, "git", "config", "--global", "url.file://"+remote+"/.insteadOf", "https://github.com/")
	for _, name := range []string{"Shalomb/kenno.git", "acme/tool.git"} {
		e.run(t, "git", "init", "--bare", filepath.Join(remote, name))
	}
	for _, tt := range tests {
		out := e.run(t, buildKenno(t), "clone", tt.repo)
		if _, err := os.Stat(filepath.Join(e.home, tt.want, ".git")); err != nil {
			t.Errorf("clone %s did not land in %s: %v\n%s", tt.repo, tt.want, err, out)
		}
	}
}
