[← Vision](../product/vision.md)

# BR-002: Become kenno

**Status:** landed · **Serves:** all outcomes · **Supersedes:** none

## Outcome

The tool has one unambiguous name. `gum` collided with the better-known
[charmbracelet/gum](https://github.com/charmbracelet/gum), and agents reached for Charm's flags.

## Key results

| KR | Key result | Evidence |
|---|---|---|
| KR-1 | Module, binary, command, paths, docs and repository are named kenno | `cmd/root_name_test.go`; the old repository URL redirects |
| KR-2 | Existing users keep their index, history and cron jobs | `internal/paths/paths_test.go`, `scripts/install_test.sh` |
| KR-3 | An agent can tell kenno from Charm's gum | README, AGENTS.md, GLOSSARY.md |
| KR-4 | `kenno now scan` reports work in flight | `internal/now/` tests (#8) |
| KR-5 | Everything reached `main` through green pull requests | #6, #7, #8, #9 |

All were met.

## Constraints that still hold

- Never overwrite or shadow another `gum` binary when installing the compatibility link.
- Migrating the cache never deletes the old directory's data.

## Learned

Tests that run the binary or git inherit the developer's `HOME` and `GIT_DIR`.
Both are now isolated (`TestMain`, `now.CleanEnv`).
