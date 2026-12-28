# Changelog

All notable changes to kenno (formerly gum).
release-please writes each release from the commit messages; do not add entries by hand.
The section "Before 0.1.0" was written by hand.

## 0.1.0 (2026-12-28)


### ⚠ BREAKING CHANGES

* the binary is kenno and the Go module path is github.com/shalomb/kenno. Scripts calling gum keep working through the compatibility link only when Charm's gum is not installed.

### Features

* add --crontab flag for ideal crontab generation ([9f49411](https://github.com/shalomb/kenno/commit/9f49411d2382c9d6bb40efb43002f392bbbbbed6))
* add database integrity verification and concurrency testing ([7c3e4db](https://github.com/shalomb/kenno/commit/7c3e4dbce1c570e9e6bd1f1c242ec3a0bd1eea42))
* add user-friendly install targets ([1a9face](https://github.com/shalomb/kenno/commit/1a9face9a20d77ec37b43eb7ceb30d891c1eaa1b))
* add version subcommand with build information ([dae6003](https://github.com/shalomb/kenno/commit/dae60037544c7d8857e9f3452cc9c6d84fd6f116))
* **clone:** Use an owner's folder in the home directory ([47c3888](https://github.com/shalomb/kenno/commit/47c38883bacc9b4ec065122bb287039c3a413d0f))
* Database migration to fix cache inconsistency bug ([052a901](https://github.com/shalomb/kenno/commit/052a901f090517387fd73af79b6ba3a694882aff))
* implement GitHub repository metadata sync ([d1fa8db](https://github.com/shalomb/kenno/commit/d1fa8dbd97473b3e5847cf6f5e6597a589404ebc))
* implement historical directory tracking with legacy cwds import ([bfca3e6](https://github.com/shalomb/kenno/commit/bfca3e6f4f3d4996e2b345fdfcf793d02889b5fd))
* implement hybrid project discovery with config stub generation ([9359756](https://github.com/shalomb/kenno/commit/9359756282063b2624494aff5981eba3d1b4c34e))
* implement improved frecency algorithm for directory scoring ([d606c32](https://github.com/shalomb/kenno/commit/d606c32e1f5ec449de1467f3957385a1394b3451))
* implement locate/updatedb integration for fast project discovery ([b04b571](https://github.com/shalomb/kenno/commit/b04b571b7a8f8af3a18e899d031725dd750cb064))
* **now:** add 'kenno now scan' command ([6675d0f](https://github.com/shalomb/kenno/commit/6675d0fdfed50a0e17668e82f2033c650ff86bfc))
* **now:** add tier classification and conventional commit ranking ([a2c1842](https://github.com/shalomb/kenno/commit/a2c1842cb6d14aa440732cd5961062b883f07449))
* **now:** cache scans by git metadata mtime ([0b63b30](https://github.com/shalomb/kenno/commit/0b63b302e03b9c1d3450bec4ed37426abab8d5f4))
* **now:** locate repos through worktrees and compute metadata mtime ([a4e3a93](https://github.com/shalomb/kenno/commit/a4e3a93ba9a964471989b45a6ba393f5926d2595))
* **now:** parse worktree, for-each-ref, status, log and stash output ([bbc628a](https://github.com/shalomb/kenno/commit/bbc628ac6bbcb8fdff8db59a90855d2f36ff1a40))
* **now:** scan repos concurrently into the v1 snapshot ([fa90b72](https://github.com/shalomb/kenno/commit/fa90b72a5d00053e4696075de2d6c5d49522f1e3))
* **paths:** store the index under kenno and adopt the gum cache ([a18ce6e](https://github.com/shalomb/kenno/commit/a18ce6e02f01973972e7d791176cd77ab3bffd8a))
* **projects:** support symlinks during repository discovery ([ab2331e](https://github.com/shalomb/kenno/commit/ab2331eb633c1abd8b3ec404c93dc6a984c73b57))
* rename the tool from gum to kenno ([a6d7691](https://github.com/shalomb/kenno/commit/a6d7691280e6644691b67aa2621998b6ccfbb266))


### Bug Fixes

* **cli:** replace Cobra scaffold help text and drop placeholder flags ([6936243](https://github.com/shalomb/kenno/commit/69362438acf770a9f3820018367be0d8ff7dfb26))
* **clone:** Decide the location from local config ([f9e7918](https://github.com/shalomb/kenno/commit/f9e79188bbbb3544104413b452bb0261ead9b44c))
* **clone:** Find the existing copy ([23b4533](https://github.com/shalomb/kenno/commit/23b4533e6c2fd2bbbcfe1a9622218d65ed841f8e))
* **clone:** Reject names GitHub cannot have ([77324d5](https://github.com/shalomb/kenno/commit/77324d58642b9c11329508efc6c5e9d178189dce))
* **clone:** Reuse a directory that differs only in case ([077ca36](https://github.com/shalomb/kenno/commit/077ca361a5b1014821bb909daabde00e8bbcc757))
* **clone:** use ~/projects/ORG/REPO for third-party, ~/shalomb/REPO for own repos ([6a32f9b](https://github.com/shalomb/kenno/commit/6a32f9b5ca4c5adc6198028d79ba1e591190050b))
* Complete database migration implementation ([8b093a9](https://github.com/shalomb/kenno/commit/8b093a9bd5f4ac985f87e1b7bffeb814cdad6942))
* **database:** return empty slices, not nil, for empty project queries ([058e5f8](https://github.com/shalomb/kenno/commit/058e5f8aec69b20b03cd79a2186f59a53b5cf4e6))
* **dirs:** Keep today's directories within the row limit ([e025cb9](https://github.com/shalomb/kenno/commit/e025cb9800c8d479dddc27fdecb7f7c97c2b1e2f))
* **dirs:** Rank the last 24 hours first ([1018b71](https://github.com/shalomb/kenno/commit/1018b716e90795854bfed78d717aab5ea874827f))
* harden the scan cache and adopt a symlinked gum cache dir ([#23](https://github.com/shalomb/kenno/issues/23)) ([2d3ecae](https://github.com/shalomb/kenno/commit/2d3ecae3eeb91c552c55af7fd2f6ed5fca302317)), refs [#11](https://github.com/shalomb/kenno/issues/11) [#12](https://github.com/shalomb/kenno/issues/12)
* **install:** replace our own pre-rename gum instead of keeping it ([bad8f32](https://github.com/shalomb/kenno/commit/bad8f3201bb6a9cdb0dc02501f73a26efd262021))
* **now:** emit worktree.untracked as a boolean per contract v1 ([efce07a](https://github.com/shalomb/kenno/commit/efce07aad248945f726cf13480cf10c437115b08))
* **now:** invalidate the scan cache on fetch, push, stash and nested branch moves ([8932f58](https://github.com/shalomb/kenno/commit/8932f58b683c49b1dee1ea0d87fc61c164d7411a))
* **now:** never cache a failed branch read as merged ([67380d6](https://github.com/shalomb/kenno/commit/67380d6b76087485e26ba942a8917a566822cc27))
* **now:** never lazy-fetch from a partial clone's promisor remote ([bb8217e](https://github.com/shalomb/kenno/commit/bb8217eb058d7fc3f443a21e0c5d0fe679e08d27))
* **now:** read worktree state live on scan cache hits ([#15](https://github.com/shalomb/kenno/issues/15)) ([74eb3fd](https://github.com/shalomb/kenno/commit/74eb3fd7000b5c918bee50d6e5109c56b9626c02))
* **now:** report untracked files in worktrees ([#14](https://github.com/shalomb/kenno/issues/14)) ([639f7ff](https://github.com/shalomb/kenno/commit/639f7ff42d406dadf1321a967bb38cd9725365d1))
* **now:** scan the target repo even when git exported GIT_DIR ([eb63c36](https://github.com/shalomb/kenno/commit/eb63c367842e2af1777963bc3413f40a121de55e))
* **paths:** adopt the gum cache atomically and resumably ([fcc086a](https://github.com/shalomb/kenno/commit/fcc086a89e5d269fd54d57e8cba49cd002ba1870))
* **projects:** replace Printf JSON building with json.Encoder to fix invalid JSON output ([4f21189](https://github.com/shalomb/kenno/commit/4f21189337e924a2afb2c58676bfff6d68e28e74))
* **test:** pass stress-test results by pointer so go vet passes ([22e26a9](https://github.com/shalomb/kenno/commit/22e26a9202e81d1c09182c76c0ced947576587b8))
* **version:** Report the version for go install ([#27](https://github.com/shalomb/kenno/issues/27)) ([dc09b9b](https://github.com/shalomb/kenno/commit/dc09b9b25ab4c612f96c43fc905992908a58d5d9))


### Performance Improvements

* **now:** cache branch history by head and base sha; skip shortstat in partial clones ([98fde8a](https://github.com/shalomb/kenno/commit/98fde8ad8eab00b6e90472a00125db95a2599ae8))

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
