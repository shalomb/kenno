package now

import (
	"context"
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
	c.put("/r", cacheEntry{Mtime: time.Unix(100, 0).UTC(), Repo: &Repo{Name: "r"}, Worktrees: []WorktreeEntry{{Path: "/r", Branch: "main"}}})
	if err := c.Save(path); err != nil {
		t.Fatal(err)
	}
	got, err := LoadCache(path)
	if err != nil {
		t.Fatal(err)
	}
	if e, ok := got.get("/r"); !ok || !e.reusable(time.Unix(100, 0)) || e.Repo.Name != "r" || e.Worktrees[0].Branch != "main" {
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

// Entries written before the worktree list was cached cannot be refreshed, so
// they must be rescanned rather than trusted.
func TestScanCacheRescansEntryWithoutWorktrees(t *testing.T) {
	repo := filepath.Join(t.TempDir(), "proj")
	newRepo(t, repo)
	gitT(t, repo, "checkout", "-q", "-b", "feat/topic")
	opts := scanOpts()
	opts.Now = time.Now().Add(72 * time.Hour) // warm
	opts.Cache = NewCache()
	loc, err := LocateRepo(repo)
	if err != nil {
		t.Fatal(err)
	}
	opts.Cache.put(loc.Root, cacheEntry{
		Mtime: MetadataMtime(loc.CommonDir).UTC().Truncate(time.Second),
		Repo:  &Repo{Path: loc.Root, Name: "proj", Scanned: true},
	})

	snap := Scan(context.Background(), []RepoInput{{Path: repo}}, opts)
	if opts.Cache.Hits != 0 {
		t.Fatalf("old entry served from cache: hits=%d", opts.Cache.Hits)
	}
	branchByName(t, repoByName(t, snap, "proj"), "feat/topic")
}
