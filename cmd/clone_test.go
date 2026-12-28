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

func (e cloneEnv) configFile() string {
	return filepath.Join(e.home, ".config", "kenno", "config.yaml")
}

func (e cloneEnv) writeConfig(t *testing.T, data string) {
	t.Helper()
	e.mkdir(t, ".config/kenno")
	if err := os.WriteFile(e.configFile(), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

// mkdir creates a directory relative to HOME.
func (e cloneEnv) mkdir(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(e.home, dir), 0o755); err != nil {
		t.Fatal(err)
	}
}

// serveGitHub serves https://github.com/ from local bare repositories, so no
// network is needed.
func (e cloneEnv) serveGitHub(t *testing.T, repos ...string) {
	t.Helper()
	remote := t.TempDir()
	e.run(t, "git", "config", "--global", "url.file://"+remote+"/.insteadOf", "https://github.com/")
	for _, repo := range repos {
		e.run(t, "git", "init", "--bare", filepath.Join(remote, repo+".git"))
	}
}

// setOwners configures config.yaml github_user and git github.user; "" skips.
func (e cloneEnv) setOwners(t *testing.T, yamlUser, gitUser string) {
	t.Helper()
	if yamlUser != "" {
		e.writeConfig(t, "github_user: "+yamlUser+"\n")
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
	e.serveGitHub(t, "Shalomb/kenno", "acme/tool")
	for _, tt := range tests {
		out := e.run(t, buildKenno(t), "clone", tt.repo)
		if _, err := os.Stat(filepath.Join(e.home, tt.want, ".git")); err != nil {
			t.Errorf("clone %s did not land in %s: %v\n%s", tt.repo, tt.want, err, out)
		}
	}
}

func caseSensitive(t *testing.T) bool {
	t.Helper()
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "a"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := os.Stat(filepath.Join(dir, "A"))
	return err != nil
}

func TestCloneReusesDirectoryDifferingInCase(t *testing.T) {
	tests := []struct {
		name               string
		dirs               []string
		repo, want         string
		needsCaseSensitive bool
	}{
		{"owner and repo", []string{"projects/ACME/Tool"}, "acme/tool", "projects/ACME/Tool", false},
		{"owner only", []string{"projects/ACME"}, "acme/Other", "projects/ACME/Other", false},
		{"own repo", []string{"shalomb/Kenno"}, "Shalomb/kenno", "shalomb/Kenno", false},
		{"nothing on disk", nil, "ACME/Tool", "projects/ACME/Tool", false},
		{"exact wins", []string{"projects/ACME/Tool", "projects/acme/tool"}, "acme/tool", "projects/acme/tool", true},
		{"first in sorted order", []string{"projects/aCme", "projects/Acme"}, "ACME/tool", "projects/Acme/tool", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.needsCaseSensitive && !caseSensitive(t) {
				t.Skip("filesystem ignores case")
			}
			e := newCloneEnv(t, ghFails)
			e.setOwners(t, "shalomb", "")
			for _, dir := range tt.dirs {
				e.mkdir(t, dir)
			}
			e.assertSuggests(t, tt.repo, tt.want)
		})
	}
}

func TestCloneThenOtherCaseSharesOnePath(t *testing.T) {
	e := newCloneEnv(t, ghFails)
	e.serveGitHub(t, "ACME/Tool")
	out := e.run(t, buildKenno(t), "clone", "ACME/Tool")
	if _, err := os.Stat(filepath.Join(e.home, "projects/ACME/Tool/.git")); err != nil {
		t.Fatalf("clone ACME/Tool: %v\n%s", err, out)
	}
	e.assertSuggests(t, "acme/tool", "projects/ACME/Tool")
}

// runSplit runs kenno and returns its stdout, stderr and exit error.
func (e cloneEnv) runSplit(t *testing.T, args ...string) (string, string, error) {
	t.Helper()
	cmd := exec.Command(buildKenno(t), args...)
	cmd.Env, cmd.Dir = e.env, e.home
	var stdout, stderr strings.Builder
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	return stdout.String(), stderr.String(), err
}

func TestCloneRefusesBrokenConfig(t *testing.T) {
	broken := map[string]func(*testing.T, cloneEnv){
		"invalid":    func(t *testing.T, e cloneEnv) { e.writeConfig(t, "github_user: [\n") },
		"unreadable": func(t *testing.T, e cloneEnv) { e.mkdir(t, ".config/kenno/config.yaml") },
	}
	for name, breakConfig := range broken {
		t.Run(name, func(t *testing.T) {
			e := newCloneEnv(t, ghFails)
			e.setOwners(t, "", "shalomb")
			e.serveGitHub(t, "shalomb/kenno")
			breakConfig(t, e)

			for _, args := range [][]string{
				{"clone", "--suggest", "shalomb/kenno"},
				{"clone", "shalomb/kenno"},
			} {
				stdout, stderr, err := e.runSplit(t, args...)
				if err == nil || stdout != "" || !strings.Contains(stderr, e.configFile()) {
					t.Errorf("%v: err %v, stdout %q, stderr %q", args, err, stdout, stderr)
				}
			}
			for _, dir := range []string{"shalomb", "projects"} {
				if _, err := os.Stat(filepath.Join(e.home, dir)); err == nil {
					t.Errorf("clone created ~/%s", dir)
				}
			}

			if _, stderr, err := e.runSplit(t, "projects", "--refresh"); err != nil || !strings.Contains(stderr, e.configFile()) {
				t.Errorf("projects --refresh: err %v, stderr %q", err, stderr)
			}

			target := filepath.Join(e.home, "elsewhere")
			out := e.run(t, buildKenno(t), "clone", "--target", target, "shalomb/kenno")
			if _, err := os.Stat(filepath.Join(target, ".git")); err != nil {
				t.Errorf("clone --target: %v\n%s", err, out)
			}
		})
	}
}
