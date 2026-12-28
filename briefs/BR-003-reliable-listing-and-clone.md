[← Vision](../product/vision.md)

# BR-003: Reliable listing and clone location

**Status:** landed · **Serves:** O-1, O-2, O-3 · **Supersedes:** none

## Outcome

A developer or agent can rely on kenno to list work quickly without a disk scan, to show
today's directories first, and to clone a repository to the same place online or offline.

## Results

| Outcome | What was wrong | Evidence |
|---|---|---|
| O-1 | Nothing proved the speed or the absence of a scan; the code was already correct | `cmd/listing_linux_test.go` |
| O-2 | A busy directory from yesterday outranked one used today; with more than 1,000 directories, today's could be missing | `cmd/dirs_ranking_test.go`, `internal/database/frequent_dirs_test.go` |
| O-3 | The clone location changed when the `gh` login lookup failed, and with the spelling of the repository; an owner's repositories kept in `~/OWNER` got a second copy under `~/projects/OWNER` | `cmd/clone_test.go` |

## Constraints that still hold

- `kenno clone` reads the owner from local config only: `github_user` in `config.yaml`, then
  git's `github.user`. It never asks the network.
- Without `--target`, an existing owner directory under `~/projects` and an existing repository
  directory that differ only in case are reused (exact match first, then sorted order).
  Names are never lower-cased.
- For an owner other than the user, an existing copy (a `REPO` directory containing `.git`) wins:
  home folders which share the owner's name first, then those under `~/projects`. With no copy, a
  home folder which shares the owner's name and holds a repository (a direct subfolder with a
  `.git` directory or file) is used. Creating such a folder changes where later clones go.
  Only the home folder, `~/projects` and the direct subfolders of the owner folders are read.
  An owner folder or a candidate `.git` that cannot be read stops the clone.
- A `config.yaml` that cannot be read or parsed stops a clone that needs the owner; only a
  missing file means an empty config.
- "Worked today" means seen in the last 24 hours, not since midnight. The row limit in
  `GetFrequentDirs` and the ranking in `sortDirEntries` must both apply it.
- Existing clones are never moved, and older directories are never dropped to make room in the ranking.

## Learned

A listing test that only checks its output cannot show that no scan happened. Watching the
project root with inotify does, and `--refresh` serves as the control that the watch works.
