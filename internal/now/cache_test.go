package now

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A warm repo whose metadata mtime has not moved reuses its cached scan, except
// for the worktree state; a hot repo is always rescanned.
func TestScanCacheReusesUnchangedWarmRepo(t *testing.T) {
	tmp := t.TempDir()
	proj := buildFixture(t, tmp)
	opts := scanOpts()
	opts.Now = time.Now().Add(72 * time.Hour) // warm
	opts.Cache = NewCache()

	first := Scan(context.Background(), []RepoInput{{Path: proj}}, opts)
	if len(first.Repos) != 1 || first.Repos[0].Tier != TierWarm {
		t.Fatalf("want one warm repo, got %+v", first.Repos)
	}
	if opts.Cache.Hits != 0 {
		t.Fatalf("first scan hit the cache")
	}

	second := Scan(context.Background(), []RepoInput{{Path: proj}}, opts)
	if opts.Cache.Hits != 1 {
		t.Fatalf("second scan of unchanged warm repo: hits=%d, want 1", opts.Cache.Hits)
	}
	if len(second.Repos) != 1 || len(second.Repos[0].Branches) != len(first.Repos[0].Branches) {
		t.Fatalf("cached repo differs: %+v", second.Repos)
	}

	// A commit moves the metadata mtime: rescan.
	time.Sleep(1100 * time.Millisecond) // mtimes are compared at 1s resolution
	commitFile(t, proj, "later.txt", 1, "feat: later")
	Scan(context.Background(), []RepoInput{{Path: proj}}, opts)
	if opts.Cache.Hits != 1 {
		t.Fatalf("changed repo served from cache: hits=%d", opts.Cache.Hits)
	}
}

func TestScanCacheAlwaysRescansHotRepo(t *testing.T) {
	tmp := t.TempDir()
	proj := buildFixture(t, tmp)
	opts := scanOpts() // now: hot
	opts.Cache = NewCache()
	Scan(context.Background(), []RepoInput{{Path: proj}}, opts)
	Scan(context.Background(), []RepoInput{{Path: proj}}, opts)
	if opts.Cache.Hits != 0 {
		t.Fatalf("hot repo served from cache: hits=%d", opts.Cache.Hits)
	}
}

func TestCacheRoundTripsThroughFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c.json")
	c := NewCache()
	c.put("/r", cacheEntry{Mtime: time.Unix(100, 0).UTC(), Scanned: time.Unix(200, 0).UTC(), Repo: &Repo{Name: "r"}})
	if err := c.Save(path); err != nil {
		t.Fatal(err)
	}
	got, err := LoadCache(path)
	if err != nil {
		t.Fatal(err)
	}
	if e, ok := got.get("/r"); !ok || !e.reusable(time.Unix(100, 0)) || e.Repo.Name != "r" {
		t.Fatalf("round trip: %+v %v", e, ok)
	}
	if _, err := LoadCache(filepath.Join(t.TempDir(), "missing.json")); err != nil {
		t.Fatalf("missing cache file must be an empty cache, got %v", err)
	}
}

// Even in a hot repo, a branch whose head and base have not moved reuses its
// ahead/behind and significant commits: `git log --shortstat` is the cost.
func TestScanCacheReusesUnchangedBranchInHotRepo(t *testing.T) {
	tmp := t.TempDir()
	proj := buildFixture(t, tmp)
	opts := scanOpts()
	opts.Cache = NewCache()

	first := Scan(context.Background(), []RepoInput{{Path: proj}}, opts)
	if opts.Cache.BranchHits != 0 {
		t.Fatalf("first scan had branch hits")
	}
	second := Scan(context.Background(), []RepoInput{{Path: proj}}, opts)
	if opts.Cache.BranchHits == 0 {
		t.Fatalf("unchanged branches were recomputed")
	}
	a := branchByName(t, repoByName(t, first, "proj"), "feat/topic")
	b := branchByName(t, repoByName(t, second, "proj"), "feat/topic")
	if len(a.Significant) != len(b.Significant) || a.Ahead != b.Ahead || a.Behind != b.Behind {
		t.Fatalf("cached branch differs: %+v vs %+v", a, b)
	}

	wt := filepath.Join(proj, ".worktrees", "topic")
	commitFile(t, wt, "e.txt", 3, "feat(core): moved head")
	third := Scan(context.Background(), []RepoInput{{Path: proj}}, opts)
	c := branchByName(t, repoByName(t, third, "proj"), "feat/topic")
	if c.Ahead != a.Ahead+1 {
		t.Fatalf("moved head served stale ahead=%d want %d", c.Ahead, a.Ahead+1)
	}
}

// Editing files never moves git metadata, so a cache hit must still read the
// worktree state live.
func TestScanCacheHitReportsNewUntrackedFile(t *testing.T) {
	repo := filepath.Join(t.TempDir(), "proj")
	newRepo(t, repo)
	gitT(t, repo, "checkout", "-q", "-b", "feat/topic")
	opts := scanOpts()
	opts.Now = time.Now().Add(72 * time.Hour) // warm
	opts.Cache = NewCache()

	first := Scan(context.Background(), []RepoInput{{Path: repo}}, opts)
	if b := branchByName(t, repoByName(t, first, "proj"), "feat/topic"); b.Worktree == nil || b.Worktree.Untracked {
		t.Fatalf("clean worktree: %+v", b.Worktree)
	}
	if err := os.WriteFile(filepath.Join(repo, "new.txt"), []byte("new\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	second := Scan(context.Background(), []RepoInput{{Path: repo}}, opts)
	if opts.Cache.Hits != 1 {
		t.Fatalf("hits=%d, want 1", opts.Cache.Hits)
	}
	if b := branchByName(t, repoByName(t, second, "proj"), "feat/topic"); b.Worktree == nil || !b.Worktree.Untracked {
		t.Fatalf("cache hit hid the untracked file: %+v", b.Worktree)
	}
	if b := branchByName(t, repoByName(t, first, "proj"), "feat/topic"); b.Worktree.Untracked {
		t.Fatal("second scan changed the first snapshot")
	}
}

// A repo omitted as clean must appear once a tracked file is edited.
func TestScanCacheHitKeepsRepoThatBecameDirty(t *testing.T) {
	repo := filepath.Join(t.TempDir(), "proj")
	newRepo(t, repo)
	opts := scanOpts()
	opts.Now = time.Now().Add(72 * time.Hour) // warm
	opts.Cache = NewCache()

	if snap := Scan(context.Background(), []RepoInput{{Path: repo}}, opts); len(snap.Repos) != 0 {
		t.Fatalf("clean default-only repo listed: %+v", snap.Repos)
	}
	if err := os.WriteFile(filepath.Join(repo, "README.md"), []byte("edited\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	snap := Scan(context.Background(), []RepoInput{{Path: repo}}, opts)
	if opts.Cache.Hits != 1 {
		t.Fatalf("hits=%d, want 1", opts.Cache.Hits)
	}
	if b := branchByName(t, repoByName(t, snap, "proj"), "main"); b.Worktree == nil || !b.Worktree.Dirty {
		t.Fatalf("cache hit hid the edit: %+v", b.Worktree)
	}
}

// Removing or moving a worktree need not move the metadata mtime, so a cache hit
// must read the worktree list live or it calls a healthy branch an orphan.
func TestScanCacheHitSeesWorktreeListChanges(t *testing.T) {
	for _, c := range []struct {
		name   string
		change func(repo, wt string)
		want   string // worktree path relative to the temp dir; empty for none
	}{
		{"removed", func(repo, wt string) { gitT(t, repo, "worktree", "remove", wt) }, ""},
		{"moved", func(repo, wt string) { gitT(t, repo, "worktree", "move", wt, wt+"2") }, "wt2"},
	} {
		t.Run(c.name, func(t *testing.T) {
			tmp := t.TempDir()
			repo, wt := filepath.Join(tmp, "proj"), filepath.Join(tmp, "wt")
			newRepo(t, repo)
			gitT(t, repo, "worktree", "add", "-q", "-b", "topic", wt)
			// Later work in the main checkout is the newest metadata.
			later := time.Now().Add(10 * time.Second)
			if err := os.Chtimes(filepath.Join(repo, ".git", "index"), later, later); err != nil {
				t.Fatal(err)
			}
			opts := scanOpts()
			opts.Now = time.Now().Add(72 * time.Hour) // warm
			opts.Cache = NewCache()

			Scan(context.Background(), []RepoInput{{Path: repo}}, opts)
			c.change(repo, wt)
			snap := Scan(context.Background(), []RepoInput{{Path: repo}}, opts)
			if opts.Cache.Hits != 1 {
				t.Fatalf("hits=%d, want 1", opts.Cache.Hits)
			}
			b := branchByName(t, repoByName(t, snap, "proj"), "topic")
			got := ""
			if b.Worktree != nil {
				got = filepath.Base(b.Worktree.Path)
			}
			if b.Orphan || got != c.want {
				t.Fatalf("orphan=%v worktree=%q, want orphan=false worktree=%q", b.Orphan, got, c.want)
			}
		})
	}
}

// Versions that cached worktree state stored repos under "entries". Neither
// version may read the other's repos: the formats differ.
func TestCacheDoesNotShareReposWithOldFormat(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c.json")
	old := `{"entries":{"/r":{"mtime":"2026-01-01T00:00:00Z","keep":true,"repo":{"name":"r"}}},"branches":{}}`
	if err := os.WriteFile(path, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := LoadCache(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := c.get("/r"); ok {
		t.Error("read a repo cached in the old format")
	}

	c.put("/r", cacheEntry{Mtime: time.Unix(100, 0).UTC(), Repo: &Repo{Name: "r"}})
	if err := c.Save(path); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if _, ok := doc["entries"]; ok {
		t.Error("old versions would misread the new cache under \"entries\"")
	}
}

// coolScan returns a function that scans repo as a cool repo with a shared cache.
func coolScan(repo string, opts *Options) func() Snapshot {
	*opts = scanOpts()
	opts.Now = time.Now().Add(30 * 24 * time.Hour)
	opts.Cache = NewCache()
	return func() Snapshot { return Scan(context.Background(), []RepoInput{{Path: repo}}, *opts) }
}

// ADR-0002: an unchanged cool repo is served from the cache without git calls,
// so a new file stays unreported until the repo's metadata moves.
func TestScanCacheServesCoolRepoWithoutLiveState(t *testing.T) {
	repo := filepath.Join(t.TempDir(), "proj")
	newRepo(t, repo)
	gitT(t, repo, "checkout", "-q", "-b", "feat/topic")
	var opts Options
	scan := coolScan(repo, &opts)
	scan()
	if err := os.WriteFile(filepath.Join(repo, "new.txt"), []byte("new\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := repoByName(t, scan(), "proj")
	if b := branchByName(t, r, "feat/topic"); r.Tier != TierCool || opts.Cache.Hits != 1 || b.Worktree == nil || b.Worktree.Untracked {
		t.Fatalf("tier=%s hits=%d worktree=%+v, want the cached state", r.Tier, opts.Cache.Hits, b.Worktree)
	}
}

// A repo that cools down keeps the state that its last live scan saw.
func TestScanCacheCoolRepoKeepsLastLiveState(t *testing.T) {
	repo := filepath.Join(t.TempDir(), "proj")
	newRepo(t, repo)
	gitT(t, repo, "checkout", "-q", "-b", "feat/topic")
	var opts Options
	scan := coolScan(repo, &opts)
	cool := opts.Now
	opts.Now = time.Now().Add(72 * time.Hour) // warm
	scan()
	if err := os.WriteFile(filepath.Join(repo, "new.txt"), []byte("new\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	scan() // warm hit: reads the new file live
	opts.Now = cool
	if b := branchByName(t, repoByName(t, scan(), "proj"), "feat/topic"); b.Worktree == nil || !b.Worktree.Untracked {
		t.Fatalf("lost the last live state: %+v", b.Worktree)
	}
}

// ADR-0002: a missing worktree is rechecked live, so a cool repo never reports
// an orphan from the cache.
func TestScanCacheCoolRepoRechecksOrphan(t *testing.T) {
	tmp := t.TempDir()
	repo, wt := filepath.Join(tmp, "proj"), filepath.Join(tmp, "wt")
	newRepo(t, repo)
	gitT(t, repo, "worktree", "add", "-q", "-b", "topic", wt)
	later := time.Now().Add(10 * time.Second)
	if err := os.Chtimes(filepath.Join(repo, ".git", "index"), later, later); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(wt); err != nil {
		t.Fatal(err)
	}
	var opts Options
	scan := coolScan(repo, &opts)
	if b := branchByName(t, repoByName(t, scan(), "proj"), "topic"); !b.Orphan {
		t.Fatalf("missing worktree not an orphan: %+v", b)
	}
	gitT(t, repo, "worktree", "prune")
	if b := branchByName(t, repoByName(t, scan(), "proj"), "topic"); b.Orphan || b.Worktree != nil {
		t.Fatalf("stale orphan: orphan=%v worktree=%+v", b.Orphan, b.Worktree)
	}
}

// ADR-0002: a failed git status is never cached as clean.
func TestScanCacheCoolRepoRetriesFailedStatus(t *testing.T) {
	repo := filepath.Join(t.TempDir(), "proj")
	newRepo(t, repo)
	gitT(t, repo, "checkout", "-q", "-b", "feat/topic")
	if err := os.WriteFile(filepath.Join(repo, ".git", "index"), []byte("corrupt"), 0o644); err != nil {
		t.Fatal(err)
	}
	var opts Options
	scan := coolScan(repo, &opts)
	warnings := 0
	opts.Warnf = func(string, ...any) { warnings++ }
	scan()
	scan()
	if warnings != 2 {
		t.Fatalf("warnings=%d, want one per scan", warnings)
	}
}

// Concurrent saves must not share a temp file: interleaved writes could leave a
// corrupt cache that then costs a full rescan.
func TestCacheSaveUsesAUniqueTempFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "c.json")
	if err := os.WriteFile(path+".tmp", []byte("another run is writing here"), 0o644); err != nil {
		t.Fatal(err)
	}
	c := NewCache()
	if err := c.Save(path); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(path + ".tmp"); string(got) != "another run is writing here" {
		t.Errorf("Save touched the shared %s.tmp: %q", path, got)
	}
	left, _ := filepath.Glob(filepath.Join(dir, "*.tmp*"))
	if len(left) != 1 {
		t.Errorf("Save left temp files behind: %v", left)
	}
}

// Mtimes are compared at 1s resolution, so a change in the same second as the
// scan can leave the mtime unchanged. Such an entry is not trusted.
func TestCacheEntryScannedInTheSameSecondIsNotReusable(t *testing.T) {
	m := time.Unix(100, 0).UTC()
	cases := []struct {
		name    string
		scanned time.Time
		want    bool
	}{
		{"same second", m.Add(500 * time.Millisecond), false},
		{"unknown scan time (old cache)", time.Time{}, false},
		{"a full second later", m.Add(time.Second), true},
	}
	for _, tc := range cases {
		e := cacheEntry{Mtime: m, Scanned: tc.scanned, Repo: &Repo{}}
		if got := e.reusable(m); got != tc.want {
			t.Errorf("%s: reusable = %v, want %v", tc.name, got, tc.want)
		}
	}
}
