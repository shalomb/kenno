[← AGENTS](../AGENTS.md)

# Vision

**When you or an agent asks "where is my work, and what is live in it?",
one local command answers.**

kenno is a local index of your projects and working directories. Unlike
`find`-based scripts, it discovers in the background. Unlike shell-hook
jumpers, it learns from where processes actually run.

## Who it serves

| Who | Need |
|---|---|
| A developer with dozens of local repositories | Reach the right directory in under a second, and see what was left unfinished |
| An agent working for that developer | Get the same answers as structured data, without crawling the disk |

## Outcomes

A brief names the outcome it serves by ID. IDs are never reused.

| ID | Outcome | Status | Evidence or gap |
|---|---|---|---|
| O-1 | Listing projects or directories takes under a second and never scans the disk. | met | `TestListingIsFastAndNeverScansTheDisk`: 1,000 projects and 1,000 directories, and the project root is never opened ([ADR-0001](../architecture/ADRs/ADR-0001-remove-ttl-based-cache-invalidation.md)) |
| O-2 | The top five `kenno dirs` entries are where you worked today. | met | `TestDirsListsLast24HoursFirst`, `TestGetFrequentDirsKeepsTheLast24HoursWithinTheLimit`; "today" means the last 24 hours. Older directories fill the list when fewer than five qualify, and kenno only knows directories it sighted while cron or a listing ran ([BR-003](../briefs/BR-003-reliable-listing-and-clone.md)) |
| O-3 | `kenno clone OWNER/REPO` always puts a repository in the same, predictable place. | met | `cmd/clone_test.go`: same place online and offline, in every accepted spelling. Your own repositories need `github_user` in `config.yaml` or git's `github.user` to go to `~/OWNER/REPO`. For other owners, a home folder that shares the name and holds a repository is used, so creating one changes where later clones go ([BR-003](../briefs/BR-003-reliable-listing-and-clone.md)) |
| O-4 | `kenno now scan` shows the unfinished work in every indexed project active in the last 90 days. | met | `internal/now/scan_test.go`, `internal/now/cache_test.go`; worktree state can lag in repositories idle for two weeks or more ([ADR-0002](../architecture/ADRs/ADR-0002-serve-cool-repos-from-the-scan-cache.md)) |
| O-5 | An agent can read projects and work in flight as JSON. | met | `TestOutputProjectsJsonFormat`, `TestScanJSONContract` |

**met**: a test or command proves it. **partial**: it fails in a known case.
**unmeasured**: nothing proves it either way. Update a status when a brief lands.

## Principles

When goals conflict, these decide:

1. **Cron writes, you read.** Slow discovery never runs while someone waits for a list
   ([ADR-0001](../architecture/ADRs/ADR-0001-remove-ttl-based-cache-invalidation.md)).
2. **Stale is acceptable; losing work is not.** Never cache a state that could lead
   someone to delete work ([ADR-0002](../architecture/ADRs/ADR-0002-serve-cool-repos-from-the-scan-cache.md)).
3. **Observe, do not instrument.** Learn from the system as it runs; ask for no shell hook.

## Out of scope

- A user interface; kenno prints lines or JSON, the picker draws.
- Changing your work. The only Git writes kenno makes are `clone` and `fetch`.
- Multi-user or networked operation. GitHub is a source of metadata, not a place to sync to.

## Where next

1. **O-2**: count only real sightings. Every `kenno dirs` run adds one to the frequency of
   every listed directory, which blurs the order within each group.
2. **O-2**: replace the empty placeholder tests in `cmd/dirs_test.go`, or remove them.
