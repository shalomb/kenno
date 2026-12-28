package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/shalomb/kenno/internal/database"
)

// Vision outcome O-1: listing projects or directories takes under a second and
// never scans the disk (ADR-0001).
func TestListingIsFastAndNeverScansTheDisk(t *testing.T) {
	const rows = 1000
	// Only seeded rows are listed by dirs: no process works under this HOME.
	home, work := t.TempDir(), t.TempDir()
	root := filepath.Join(home, "projects")
	repo := filepath.Join(root, "unindexed")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	runGit(t, repo, "init", "--quiet")

	config := filepath.Join(home, ".config", "kenno", "config.yaml")
	if err := os.MkdirAll(filepath.Dir(config), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(config, []byte("projects:\n  - "+root+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	db, err := database.NewWithPath(filepath.Join(home, ".cache", "kenno", "kenno.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Now()
	if err := db.UpsertProjectDir(&database.ProjectDir{Path: root, LastScanned: now}); err != nil {
		t.Fatal(err)
	}
	var wantProjects, wantDirs []string
	for i := range rows {
		name := fmt.Sprintf("p%04d", i)
		project := &database.Project{
			Path: filepath.Join(root, name), Name: name,
			RemoteURL: "git@example.com:org/" + name + ".git", Branch: "main",
			LastModified: now, GitCount: 1,
		}
		if err := db.UpsertProject(project); err != nil {
			t.Fatal(err)
		}
		dir := &database.DirUsage{Path: "~/work/" + name, Frequency: 1 + i%50, LastSeen: now.Add(-time.Duration(i) * time.Minute)}
		if err := db.UpsertDirUsage(dir); err != nil {
			t.Fatal(err)
		}
		wantProjects = append(wantProjects, project.Path)
		wantDirs = append(wantDirs, dir.Path)
	}
	t.Logf("seeded %d projects and %d dirs in %v", rows, rows, time.Since(now))

	bin := buildKenno(t)
	env := []string{
		"HOME=" + home,
		"XDG_CONFIG_HOME=" + filepath.Join(home, ".config"),
		"XDG_CACHE_HOME=" + filepath.Join(home, ".cache"),
		"XDG_DATA_HOME=" + filepath.Join(home, ".local/share"),
		"PATH=" + os.Getenv("PATH"),
	}
	kenno := func(args ...string) (string, time.Duration) {
		t.Helper()
		cmd := exec.Command(bin, args...)
		cmd.Env, cmd.Dir = env, work
		start := time.Now()
		out, err := cmd.Output()
		elapsed := time.Since(start)
		if err != nil {
			t.Fatalf("kenno %v: %v", args, err)
		}
		return string(out), elapsed
	}
	kenno("projects") // warm up, so the first timed run does not pay for a cold binary

	// A scan has to open the directories it reads, which inotify reports.
	fd, err := syscall.InotifyInit1(syscall.IN_NONBLOCK | syscall.IN_CLOEXEC)
	if err != nil {
		t.Fatalf("inotify is required to prove there is no scan: %v", err)
	}
	defer syscall.Close(fd)
	for _, path := range []string{root, repo} {
		if _, err := syscall.InotifyAddWatch(fd, path, syscall.IN_OPEN|syscall.IN_ACCESS); err != nil {
			t.Fatalf("inotify watch %s: %v", path, err)
		}
	}
	// diskTouched drains the queued events and reports whether there were any.
	diskTouched := func() bool {
		t.Helper()
		buf := make([]byte, 4096)
		touched := false
		for {
			_, err := syscall.Read(fd, buf)
			if errors.Is(err, syscall.EAGAIN) {
				return touched
			}
			if err != nil {
				t.Fatalf("read inotify events: %v", err)
			}
			touched = true
		}
	}

	// Each format prints one entry per line, with the path first.
	lines := func(out string) []string {
		var paths []string
		for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
			path, _, _ := strings.Cut(line, " ")
			paths = append(paths, path)
		}
		return paths
	}
	jsonPaths := func(out string) []string {
		var entries []struct{ Path string }
		if err := json.Unmarshal([]byte(out), &entries); err != nil {
			t.Fatalf("bad json: %v\n%s", err, out)
		}
		var paths []string
		for _, e := range entries {
			paths = append(paths, e.Path)
		}
		return paths
	}

	for _, command := range []struct {
		name string
		want []string
	}{{"projects", wantProjects}, {"dirs", wantDirs}} {
		for format, parse := range map[string]func(string) []string{"default": lines, "json": jsonPaths} {
			args := []string{command.name, "--format", format}
			// The fastest of 3 runs is timed, so that a loaded machine does
			// not fail the test; a slow read path is slow every time.
			fastest := time.Duration(1<<63 - 1)
			for range 3 {
				out, elapsed := kenno(args...)
				if elapsed < fastest {
					fastest = elapsed
				}
				got := parse(out)
				slices.Sort(got) // dirs is ranked; only membership matters here
				if !slices.Equal(got, command.want) {
					t.Errorf("kenno %v: listed %d entries, want exactly the %d seeded (unindexed repository listed: %v)",
						args, len(got), len(command.want), strings.Contains(out, "unindexed"))
				}
			}
			t.Logf("kenno %v: %v", args, fastest)
			if fastest >= time.Second {
				t.Errorf("kenno %v took %v, want under 1s", args, fastest)
			}
			if diskTouched() {
				t.Errorf("kenno %v scanned the disk: the project root or repository was opened", args)
			}
		}
	}

	// Positive control: the watches do see a scan.
	out, _ := kenno("projects", "--refresh")
	if !diskTouched() {
		t.Error("kenno projects --refresh raised no inotify event, so the watches prove nothing")
	}
	if !slices.Contains(lines(out), repo) {
		t.Errorf("kenno projects --refresh did not list %s:\n%s", repo, out)
	}
}
