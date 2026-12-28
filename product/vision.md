[← AGENTS](../AGENTS.md)

# Vision

**When you or an agent asks "where is my work, and what is live in it?",
one local command answers.**

**For** developers, and the agents working for them, whose work is spread
across dozens of local Git repositories
**who** lose time finding the right directory and lose track of what they left unfinished,
**kenno** is a local index **that** keeps projects and working directories
ranked and ready for a picker like `fzf`, and reports the work in flight in them.
**Unlike** `find`-based shell scripts or shell-hook jumpers, **it** discovers
in the background, learns from where processes actually run with no shell
hook to install, and looks inside each repository for unfinished work.

## Outcomes

**Where is my work?**

- Listing projects or directories answers from the index, without a disk scan
  ([ADR-0001](../architecture/ADRs/ADR-0001-remove-ttl-based-cache-invalidation.md)).
- The top five `kenno dirs` entries are where you worked today.
- `kenno clone OWNER/REPO` always puts a repository in the same, predictable place.

**What is live in it?**

- `kenno now scan` shows the unmerged and unpushed branches, dirty worktrees
  and stashes in every project active within its scan window. Worktree state in
  repositories idle for weeks may be served from a cache
  ([ADR-0002](../architecture/ADRs/ADR-0002-serve-cool-repos-from-the-scan-cache.md)).
- An agent gets the same answer as a person, as JSON.

## Out of scope

- A user interface; kenno prints lines or JSON, the picker draws.
- Changing your work. kenno reports branches, commits and worktrees;
  the only Git writes it makes are `clone` and `fetch`.
- Multi-user or networked operation. GitHub is a source of metadata, not a place to sync to.
