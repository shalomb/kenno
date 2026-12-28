[← Vision](../../product/vision.md)

# BR-002: Become kenno

**Status:** landed · **Serves:** all outcomes (one unambiguous name for the index of your work) · **Supersedes:** none

## Outcome

When a human or an agent asks "where is my work, and what is live in it?",
there is one answer, it is called kenno, and nothing else answers to that name.

The old name, `gum`, collided with the better-known
[charmbracelet/gum](https://github.com/charmbracelet/gum), and agents reached for Charm's flags.
*Kenno* is Finnish for a honeycomb cell: one cell per project and directory.

## Key results

| KR | Key result | Result | Evidence |
|---|---|---|---|
| KR-1 | **Identity.** Module, binary, command, paths, docs and repository are named kenno. | Met | `go list -m`; `kenno --help`; the old repository URL redirects; `gum` remains only in history and compatibility code |
| KR-2 | **Continuity.** Existing users keep their index, history and cron jobs. | Met | `internal/paths` adopts `~/.cache/gum`; `scripts/install_test.sh`; a live index of 1275 projects adopted |
| KR-3 | **Agent clarity.** An agent can tell kenno from Charm's gum. | Met in this repo | README, AGENTS.md and GLOSSARY.md disambiguate |
| KR-4 | **What is live.** `kenno now scan` reports work in flight. | Met | Merged in #8 |
| KR-5 | **Clean landing.** Everything reached `main` through green pull requests. | Met | #6, #7, #8, #9 |

## Constraints that still hold

- Never overwrite or shadow another `gum` binary when installing the compatibility link.
- Migrating the cache never deletes the old directory's data.
- The read path never scans the disk ([ADR-0001](../../architecture/ADRs/ADR-0001-remove-ttl-based-cache-invalidation.md)).
- `docs/architecture.md` keeps its URL (linked externally, per BR-001).

## Settled

- Scenarios: `cmd/root_name_test.go`, `cmd/isolation_test.go`, `internal/paths/paths_test.go`, `scripts/install_test.sh`, `internal/now/mtime_refs_test.go`, `internal/now/branch_history_error_test.go`, `internal/now/runner_env_test.go`.
- Learned: tests that run the binary or git inherit the developer's `HOME` and `GIT_DIR`; both are now isolated (`TestMain`, `now.CleanEnv`).
- Left open at landing: minor review findings (#10, #11, #12); dotfiles outside this repo still call `gum` through the compatibility link.
