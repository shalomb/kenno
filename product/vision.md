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
| O-1 | Listing projects or directories takes under a second and never scans the disk. | unmeasured | The code reads the index ([ADR-0001](../architecture/ADRs/ADR-0001-remove-ttl-based-cache-invalidation.md)); no test checks the time or the absence of a scan |
| O-2 | The top five `kenno dirs` entries are where you worked today. | unmeasured | Only the score formula is tested, and it can rank a busy directory from yesterday above one used today |
| O-3 | `kenno clone OWNER/REPO` always puts a repository in the same, predictable place. | partial | Your own repositories go to a different place when your GitHub login cannot be looked up; no test covers the location |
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

1. **O-3**: make the clone location independent of a network lookup, and test it.
2. **O-2**: decide what "worked today" means, then test the ranking against it.
   Several tests in `cmd/dirs_test.go` are empty placeholders.
