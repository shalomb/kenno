# Changelog

All notable changes to kenno (formerly gum).
release-please writes each release from the commit messages; do not add entries by hand.
The section "Before 0.1.0" was written by hand.

## [Before 0.1.0]

### Changed
- **Renamed from gum to kenno** so it is not confused with charmbracelet/gum. The binary, command and Go module (`github.com/shalomb/kenno`) are renamed ([BR-002](briefs/BR-002-kenno.md)).
- The index lives at `~/.cache/kenno/kenno.db`. On first run an existing `~/.cache/gum` is moved there and `~/.cache/gum` is left as a link to it; a config at `~/.config/gum/config.yaml` is read until `~/.config/kenno/config.yaml` exists.
- `make install` links `gum` to `kenno` for existing scripts, unless another `gum` is installed.
- README and `docs/architecture.md` rewritten to match the code ([BR-001](briefs/BR-001-oss-readiness.md)).
- ADR-0001 moved to `architecture/ADRs/` ([ADR-0001](architecture/ADRs/ADR-0001-remove-ttl-based-cache-invalidation.md)).
- `kenno clone` decides the location from local config only (`github_user` in `config.yaml`, then git's `github.user`) and no longer asks `gh`. If you relied on the `gh` login and set neither, new clones of your own repositories now go to `~/projects/OWNER/REPO`; set `github_user` to keep `~/OWNER/REPO`. Existing clones are not moved ([BR-003](briefs/BR-003-reliable-listing-and-clone.md)).
- `kenno clone` of someone else's repository now uses any home folder which shares the owner's name (ignoring case) and holds a repository, so `~/OWNER/REPO` instead of a second copy under `~/projects/OWNER`. An existing copy (a `REPO` folder containing `.git`) is found first, in either place. Creating such a folder changes where later clones go. Existing clones are not moved ([BR-003](briefs/BR-003-reliable-listing-and-clone.md)).

### Added
- `kenno now scan`: work in flight across your repositories (unmerged and unpushed branches, dirty worktrees, stashes, significant commits), tiered by recent activity and cached ([BR-002](briefs/BR-002-kenno.md) KR-4).
- CI workflow, Dependabot, contributing guide, security policy, issue and PR templates ([BR-001](briefs/BR-001-oss-readiness.md)).
- Declarative-repository L1 planes: `catalog-info.yaml`, `AGENTS.md`, `GLOSSARY.md`, `product/`, `briefs/`, `architecture/` ([BR-001](briefs/BR-001-oss-readiness.md)).
- `make docs` generates the command reference from `--help`; `make check` and `make ci` stations.
- Apache-2.0 licence.

### Fixed
- `kenno clone` accepted names GitHub cannot have, such as a URL with `?tab=readme`; owner and repository may now contain only ASCII letters, digits, `.`, `_` and `-` ([BR-003](briefs/BR-003-reliable-listing-and-clone.md)).
- `kenno clone` of someone else's repository could make a second copy, because any folder named `REPO` counted as one and only one home folder was searched. A copy must now contain `.git`, every folder matching the owner is searched, and a folder that cannot be read stops the clone ([BR-003](briefs/BR-003-reliable-listing-and-clone.md)).
- `kenno dirs` could list an old, heavily used directory above one you worked in today. Directories seen in the last 24 hours now come first; each group is still ordered by frecency score, ties by path. Scores and output fields are unchanged. With more than 1,000 indexed directories, one used today could be missing from the list ([BR-003](briefs/BR-003-reliable-listing-and-clone.md)).
- `gum --help` showed the Cobra scaffold text; removed the dead `--toggle` and `--clear-all-cache` flags.
- Empty project queries returned `null` in JSON output instead of `[]`.
- `kenno clone` could put one repository in different places, depending on network access or spelling (`.git`, trailing slash). Input that is not exactly `OWNER/REPO` is now rejected ([BR-003](briefs/BR-003-reliable-listing-and-clone.md)).
- `kenno clone` treated `ACME/Tool` and `acme/tool` as different places; an existing directory that differs only in case is now reused ([BR-003](briefs/BR-003-reliable-listing-and-clone.md)).
- A `config.yaml` that cannot be read or parsed was silently ignored, so `kenno clone` could choose another place. It now fails and names the file (`--target` still works), and `kenno projects --refresh` warns ([BR-003](briefs/BR-003-reliable-listing-and-clone.md)).

### Removed
- The unused clone-suggestion code; `kenno clone --help` now describes how the location is really chosen ([BR-003](briefs/BR-003-reliable-listing-and-clone.md)).
- Tracked binary, coverage output, ad-hoc test scripts and stale planning docs.
