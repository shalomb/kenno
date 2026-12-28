package cmd

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/shalomb/kenno/internal/database"
)

func TestDirsListsLast24HoursFirst(t *testing.T) {
	// No process has this HOME, or anything under it, as its working
	// directory, so only the seeded rows are listed.
	home, work := t.TempDir(), t.TempDir()
	env := []string{
		"HOME=" + home,
		"XDG_CONFIG_HOME=" + filepath.Join(home, ".config"),
		"XDG_CACHE_HOME=" + filepath.Join(home, ".cache"),
		"XDG_DATA_HOME=" + filepath.Join(home, ".local/share"),
		"PATH=" + os.Getenv("PATH"),
	}
	dirs := func(args ...string) string {
		t.Helper()
		cmd := exec.Command(buildKenno(t), append([]string{"dirs"}, args...)...)
		cmd.Env, cmd.Dir = env, work
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("kenno dirs %v: %v", args, err)
		}
		return string(out)
	}

	dirs() // creates the index
	db, err := database.NewWithPath(filepath.Join(home, ".cache", "kenno", "kenno.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	// Each list is in expected order: the later sighting scores higher,
	// and path order deliberately disagrees.
	recent := []string{"~/recent-e", "~/recent-d", "~/recent-c", "~/recent-b", "~/recent-a"}
	older := []string{"~/older-e", "~/older-d", "~/older-c", "~/older-b", "~/older-a"}
	now := time.Now()
	seed := func(paths []string, frequency int, age time.Duration) {
		for i, path := range paths {
			lastSeen := now.Add(-age - time.Duration(i)*10*time.Minute)
			if err := db.UpsertDirUsage(&database.DirUsage{Path: path, Frequency: frequency, LastSeen: lastSeen}); err != nil {
				t.Fatal(err)
			}
		}
	}
	seed(recent, 3, 2*time.Hour)
	seed(older, 500, 25*time.Hour)
	want := slices.Concat(recent, older)

	lines := func(out string) []string { return strings.Fields(out) }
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

	for _, refresh := range [][]string{nil, {"--refresh"}} {
		for format, parse := range map[string]func(string) []string{
			"default": lines, "simple": lines, "fzf": lines, "json": jsonPaths,
		} {
			args := append([]string{"--format", format}, refresh...)
			if got := parse(dirs(args...)); !slices.Equal(got, want) {
				t.Errorf("kenno dirs %v\n got %v\nwant %v", args, got, want)
			}
		}
	}
}

func TestSortDirEntries(t *testing.T) {
	now := time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)
	entry := func(path string, score int64, age time.Duration) *DirEntry {
		return &DirEntry{Path: path, Score: score, LastSeen: now.Add(-age)}
	}
	tests := []struct {
		name    string
		entries []*DirEntry
		want    []string
	}{
		{"just under 24h beats a higher score just over",
			[]*DirEntry{entry("~/over", 9000, 24*time.Hour+time.Second), entry("~/under", 1, 24*time.Hour-time.Second)},
			[]string{"~/under", "~/over"}},
		{"exactly 24h is older",
			[]*DirEntry{entry("~/exact", 9000, 24*time.Hour), entry("~/under", 1, 24*time.Hour-time.Second)},
			[]string{"~/under", "~/exact"}},
		{"equal scores break by path",
			[]*DirEntry{entry("~/b", 5, time.Hour), entry("~/a", 5, 2*time.Hour)},
			[]string{"~/a", "~/b"}},
	}
	for _, tt := range tests {
		sortDirEntries(tt.entries, now)
		var got []string
		for _, e := range tt.entries {
			got = append(got, e.Path)
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
}
