[← ADRs](README.md)

# ADR-0002: Serve cool repos from the scan cache

**Status:** Accepted (2026-12-28) · **Guards:** `scanRepo` in `internal/now/scan.go`, `cacheEntry` in `internal/now/cache.go`

## Context

`kenno now scan` caches each repo by the newest mtime of its git metadata.
Editing or adding a file does not move that mtime, and removing or moving a worktree may not.
A cached repo can therefore report old worktree state.

Reading worktree state live for every cached repo fixes this, but it is slow.
On a list of 1,278 projects, of which 324 were reported, a cached scan went from about 1.3s to 15.5s (measured on one CPU).
Of those 324 repos, 313 were cool: their git metadata had not changed for 14 to 90 days.

## Decision

In the context of cached scans, facing stale worktree state in some repos and slow scans if every repo is read live, we decided to read worktree state live for hot and warm repos and to serve unchanged cool repos from the cache, and neglected reading every repo live and adding a flag that does so, to achieve fast repeated scans, accepting that edits, new files, and removed or moved worktrees in a cool repo can go unreported until its git metadata changes.

Two states are never served from the cache, because acting on them when they are wrong could lose work:

- A missing worktree, which marks its branch as an orphan.
- A failed `git status`, which would otherwise look clean.

A repo with either state is read live on every scan.

On the same project list, cached scans took 2.4s to 3.7s with this decision in place.

`--cache ""` turns the cache off and reads every repo live.

## Enforced by

`TestScanCacheServesCoolRepoWithoutLiveState`, `TestScanCacheCoolRepoRechecksOrphan`, `TestScanCacheCoolRepoRetriesFailedStatus` and `TestScanCacheHitSeesWorktreeListChanges` in `internal/now/cache_test.go`.
