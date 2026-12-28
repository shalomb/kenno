package now

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// DefaultConcurrency is the number of repositories scanned at once.
const DefaultConcurrency = 8

const (
	maxLogCommits      = 50
	maxSignificant     = 5
	subagentBranchPref = "pi-subagents/"
)

// RepoInput is a repository to scan. Remote is used for repos that are not
// scanned (cold) so that no git process is needed for them.
type RepoInput struct {
	Path   string
	Remote string
}

// Options configure Scan.
type Options struct {
	Thresholds  Thresholds
	AllTiers    bool // also list cold repos (as unscanned stubs)
	Now         time.Time
	Concurrency int
	GitTimeout  time.Duration
	Warnf       func(format string, args ...any)
	Cache       *Cache // optional: reuse unchanged non-hot repos
}

func (o Options) warnf(format string, args ...any) {
	if o.Warnf != nil {
		o.Warnf(format, args...)
	}
}

// Scan builds a snapshot of the given repositories. Repos that are not git
// repositories, fail to scan, or have nothing in flight are left out; cold
// repos are listed (unscanned, no branches) only with AllTiers.
func Scan(ctx context.Context, inputs []RepoInput, opts Options) Snapshot {
	if opts.Now.IsZero() {
		opts.Now = time.Now()
	}
	if opts.Concurrency <= 0 {
		opts.Concurrency = DefaultConcurrency
	}
	git := Git{Timeout: opts.GitTimeout}

	type job struct {
		loc    RepoLocation
		remote string
	}
	var jobs []job
	seen := map[string]bool{}
	for _, in := range inputs {
		loc, err := LocateRepo(in.Path)
		if err != nil {
			opts.warnf("skipping %s: %v", in.Path, err)
			continue
		}
		if seen[loc.CommonDir] {
			continue
		}
		seen[loc.CommonDir] = true
		jobs = append(jobs, job{loc: loc, remote: in.Remote})
	}

	var (
		mu    sync.Mutex
		repos = []Repo{}
		wg    sync.WaitGroup
		sem   = make(chan struct{}, opts.Concurrency)
	)
	for _, j := range jobs {
		wg.Add(1)
		sem <- struct{}{}
		go func(j job) {
			defer wg.Done()
			defer func() { <-sem }()
			repo, keep, err := scanRepo(ctx, git, j.loc, j.remote, opts)
			if err != nil {
				opts.warnf("scanning %s: %v", j.loc.Root, err)
				return
			}
			if keep {
				mu.Lock()
				repos = append(repos, repo)
				mu.Unlock()
			}
		}(j)
	}
	wg.Wait()

	sort.Slice(repos, func(i, j int) bool {
		if !repos[i].MetadataMtime.Equal(repos[j].MetadataMtime) {
			return repos[i].MetadataMtime.After(repos[j].MetadataMtime)
		}
		return repos[i].Path < repos[j].Path
	})
	return Snapshot{Version: SnapshotVersion, GeneratedAt: opts.Now.UTC().Truncate(time.Second), Repos: repos}
}

// scanRepo returns the repo entry and whether it belongs in the snapshot.
func scanRepo(ctx context.Context, git Git, loc RepoLocation, remote string, opts Options) (Repo, bool, error) {
	mtime := MetadataMtime(loc.CommonDir)
	tier := TierFor(mtime, opts.Now, opts.Thresholds)
	repo := Repo{
		Path:          loc.Root,
		Name:          strings.TrimSuffix(filepath.Base(loc.Root), ".git"),
		Remote:        remote,
		Tier:          tier,
		MetadataMtime: mtime.UTC().Truncate(time.Second),
		Branches:      []Branch{},
	}
	if tier == TierCold {
		return repo, opts.AllTiers, nil
	}
	var entry cacheEntry
	hit := false
	if opts.Cache != nil && tier != TierHot {
		entry, hit = opts.Cache.get(loc.Root)
		hit = hit && entry.reusable(repo.MetadataMtime)
	}
	if hit {
		opts.Cache.hit()
		repo = *entry.Repo
		repo.Tier = tier
		// ADR-0002: cool repos trade fresh worktree state for speed.
		if tier == TierCool && entry.Settled {
			return repo, entry.Keep, nil
		}
	}

	wtOut, err := git.Run(ctx, loc.Root, "worktree", "list", "--porcelain")
	if err != nil {
		return repo, false, err
	}
	worktrees := ParseWorktreePorcelain(wtOut)
	if !hit {
		if repo, err = scanRepoGit(ctx, git, loc, repo, worktrees, opts); err != nil {
			return repo, false, err
		}
	}

	states := worktreeStates(ctx, git, worktrees)
	settled := true
	for _, w := range worktrees {
		st := states[w.Path]
		if st.err != nil {
			opts.warnf("worktree %s: state unknown, reported as clean: %v", w.Path, st.err)
		}
		if st.err != nil || st.missing {
			settled = false
		}
	}
	out, keep := withWorktreeStates(repo, worktrees, states)
	if opts.Cache != nil {
		opts.Cache.put(loc.Root, cacheEntry{Mtime: out.MetadataMtime, Scanned: opts.Now, Repo: &out, Keep: keep, Settled: settled})
	}
	return out, keep, nil
}

// scanRepoGit runs the shallow git reads for a non-cold repo, except for the
// state of its worktrees, which withWorktreeStates adds.
func scanRepoGit(ctx context.Context, git Git, loc RepoLocation, repo Repo, worktrees []WorktreeEntry, opts Options) (Repo, error) {
	repo.Scanned = true

	if url, err := git.Run(ctx, loc.Root, "config", "--get", "remote.origin.url"); err == nil {
		repo.Remote = strings.TrimSpace(url)
	}

	refsOut, err := git.Run(ctx, loc.Root, "for-each-ref", "refs/heads", "--format="+ForEachRefFormat)
	if err != nil {
		return repo, err
	}
	refs := ParseForEachRef(refsOut)

	repo.DefaultBranch = defaultBranch(ctx, git, loc.Root, refs, worktrees)
	base := baseRef(ctx, git, loc.Root, refs, repo.DefaultBranch)
	baseSha := ""
	if base != "" {
		if out, err := git.Run(ctx, loc.Root, "rev-parse", "--verify", "-q", base); err == nil {
			baseSha = strings.TrimSpace(out)
		}
	}
	partial := isPartialClone(ctx, git, loc.Root)

	stashes := map[string]int{}
	if out, err := git.Run(ctx, loc.Root, "stash", "list", "--format=%gs"); err == nil {
		stashes = ParseStashBranches(out)
	}

	for _, ref := range refs {
		b := Branch{
			Name:         ref.Name,
			Head:         ref.Head,
			Base:         base,
			LastCommitAt: ref.CommittedAt,
			LastSubject:  ref.Subject,
			Unpushed:     ref.Unpushed,
			Stashes:      stashes[ref.Name],
			Significant:  []Commit{},
			Scopes:       map[string]int{},
		}
		if ref.Upstream != "" {
			up := ref.Upstream
			b.Upstream = &up
		}
		cacheKey := loc.Root + "\x00" + ref.Name
		if e, ok := opts.Cache.branch(cacheKey, ref.Head, baseSha); ok {
			b.Ahead, b.Behind, b.Merged, b.Significant, b.Scopes = e.Ahead, e.Behind, e.Merged, e.Significant, e.Scopes
		} else {
			// Only a complete read is cached; a failure is retried next scan.
			if readBranchHistory(ctx, git, loc.Root, base, repo.DefaultBranch, partial, &b) == nil {
				opts.Cache.storeBranch(cacheKey, branchEntry{Head: ref.Head, BaseSha: baseSha, Ahead: b.Ahead,
					Behind: b.Behind, Merged: b.Merged, Significant: b.Significant, Scopes: b.Scopes})
			}
		}
		repo.Branches = append(repo.Branches, b)
	}
	return repo, nil
}

// withWorktreeStates returns a copy of repo with the state of its worktrees
// replaced by states, and whether the repo has anything in flight. It leaves
// repo unchanged because the cache may hold it.
func withWorktreeStates(repo Repo, worktrees []WorktreeEntry, states map[string]worktreeStatus) (Repo, bool) {
	byBranch := map[string]WorktreeEntry{}
	for _, w := range worktrees {
		if w.Branch != "" {
			byBranch[w.Branch] = w
		}
	}

	keep := false
	branches := make([]Branch, 0, len(repo.Branches))
	for _, b := range repo.Branches {
		b.Worktree, b.Orphan = nil, false
		if w, ok := byBranch[b.Name]; ok && !w.Bare {
			st := states[w.Path]
			b.Worktree = &WorktreeState{Path: w.Path, Dirty: st.dirty, Untracked: st.untracked > 0}
			b.Orphan = st.missing
		}
		if strings.HasPrefix(b.Name, subagentBranchPref) {
			b.Orphan = true
		}
		if b.Name != repo.DefaultBranch || b.Ahead > 0 || b.Unpushed > 0 || (b.Worktree != nil && b.Worktree.Dirty) {
			keep = true
		}
		branches = append(branches, b)
	}
	repo.Branches = branches

	// Detached worktrees carry no branch; they matter when dirty, missing or
	// not the main checkout.
	for i, w := range worktrees {
		if w.Bare || w.Branch != "" {
			continue
		}
		st := states[w.Path]
		if st.dirty || st.missing || i > 0 {
			keep = true
		}
	}
	return repo, keep
}

type worktreeStatus struct {
	missing   bool
	dirty     bool
	untracked int
	err       error // git status failed: the state is unknown
}

// worktreeStates checks each existing non-bare worktree. Explicit normal
// mode reports untracked directories without enumerating their contents,
// even if status.showUntrackedFiles is disabled in the repository.
func worktreeStates(ctx context.Context, git Git, worktrees []WorktreeEntry) map[string]worktreeStatus {
	states := map[string]worktreeStatus{}
	for _, w := range worktrees {
		if w.Bare {
			continue
		}
		if _, err := os.Stat(w.Path); err != nil || w.Prunable {
			states[w.Path] = worktreeStatus{missing: true}
			continue
		}
		var st worktreeStatus
		out, err := git.Run(ctx, w.Path, "status", "--porcelain=v2", "--untracked-files=normal")
		if err != nil {
			st.err = err
		} else {
			st.dirty, st.untracked = ParseStatusV2(out)
		}
		states[w.Path] = st
	}
	return states
}

// defaultBranch finds the repo's default branch: origin/HEAD, else the bare
// repository's HEAD, else the first of main/master/trunk/develop, else the
// only branch.
func defaultBranch(ctx context.Context, git Git, dir string, refs []RefInfo, worktrees []WorktreeEntry) string {
	if out, err := git.Run(ctx, dir, "symbolic-ref", "--short", "refs/remotes/origin/HEAD"); err == nil {
		if name := strings.TrimPrefix(strings.TrimSpace(out), "origin/"); name != "" {
			return name
		}
	}
	if len(worktrees) > 0 && worktrees[0].Bare {
		if out, err := git.Run(ctx, dir, "symbolic-ref", "--short", "HEAD"); err == nil {
			if name := strings.TrimSpace(out); name != "" {
				return name
			}
		}
	}
	for _, candidate := range []string{"main", "master", "trunk", "develop"} {
		for _, r := range refs {
			if r.Name == candidate {
				return candidate
			}
		}
	}
	if len(refs) == 1 {
		return refs[0].Name
	}
	return ""
}

// baseRef is the ref branches are compared against: the local default branch,
// or origin/<default> when only the remote-tracking branch exists.
func baseRef(ctx context.Context, git Git, dir string, refs []RefInfo, def string) string {
	if def == "" {
		return ""
	}
	for _, r := range refs {
		if r.Name == def {
			return def
		}
	}
	remoteRef := "origin/" + def
	if _, err := git.Run(ctx, dir, "rev-parse", "--verify", "-q", "refs/remotes/"+remoteRef); err == nil {
		return remoteRef
	}
	return ""
}

// readBranchHistory fills ahead/behind, merged and the significant commits of
// b against base. In a blob-less partial clone it skips --shortstat, which
// would need blobs (GIT_NO_LAZY_FETCH makes it fail; lazily it would fetch).
func readBranchHistory(ctx context.Context, git Git, dir, base, defaultBranch string, partial bool, b *Branch) error {
	if b.Name != defaultBranch && base != "" {
		out, err := git.Run(ctx, dir, "rev-list", "--left-right", "--count", base+"..."+b.Name)
		if err != nil {
			return err // unknown, not merged: never guess from a failed read
		}
		if b.Behind, b.Ahead, err = ParseLeftRightCount(out); err != nil {
			return err
		}
		b.Merged = b.Ahead == 0
	}
	if b.Ahead > 0 {
		logArgs := []string{"log", base + ".." + b.Name, "--no-merges", "-n", fmt.Sprint(maxLogCommits), "--format=" + LogFormat}
		var out string
		err := errors.New("partial clone: no line counts")
		if !partial {
			out, err = git.Run(ctx, dir, append(logArgs, "--shortstat")...)
		}
		if err != nil {
			// Blob-less partial clone: line counts need blobs we must not fetch.
			out, err = git.Run(ctx, dir, logArgs...)
		}
		if err != nil {
			return err
		}
		commits := ParseLog(out)
		b.Significant = RankSignificant(commits, maxSignificant)
		b.Scopes = CountScopes(commits)
	}
	return nil
}

// isPartialClone reports whether dir has a promisor remote.
func isPartialClone(ctx context.Context, git Git, dir string) bool {
	out, err := git.Run(ctx, dir, "config", "--get-regexp", `^(extensions\.partialclone|remote\..*\.promisor)$`)
	return err == nil && strings.TrimSpace(out) != ""
}
