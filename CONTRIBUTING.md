# Contributing

Thanks for taking an interest in kenno.

## Before you start

For anything larger than a small fix, open an issue first so we can agree
on the approach. Read [docs/architecture.md](docs/architecture.md), and in
particular its "Known debt" section, which lists the changes most worth making.

## Workflow

1. Fork and branch from `main`.
2. Write a failing test first, then make it pass.
3. Run `make check` locally; CI runs `make ci` (adds the race detector and a build).
   For a non-trivial change, add a brief under [briefs/](briefs/) and reference it with a `Refs: BR-NNN` trailer.
4. If you change a command or flag, run `make docs` and commit the regenerated reference.
5. Use [Conventional Commits](https://www.conventionalcommits.org/) (`feat:`, `fix:`, `docs:` …),
   one logical change per commit.
6. Open a pull request; `main` is protected and needs a green CI run.

## Releases

[release-please](https://github.com/googleapis/release-please) keeps a release pull request open
with the next version and its changelog. Merging it tags `main` and publishes a GitHub release.

GitHub holds CI on the release pull request until a maintainer selects **Approve workflows to run**.
Each update to the pull request may need a new approval, so approve when you are ready to release.

After the tag, the same workflow run builds Linux and macOS binaries and attaches them to the
release with a `checksums.txt`. The release is public a few minutes before its binaries are. If a
build fails, select **Re-run failed jobs** on that run. Pull requests that change the build run it
on every platform without publishing anything.

- `fix:` bumps the patch version and `feat:` the minor version. Before 1.0, a breaking change
  (`feat!:` or a `BREAKING CHANGE:` footer) also bumps the minor version.
- Other types, such as `docs:` and `ci:`, do not cause a release.
- Do not edit `CHANGELOG.md` or `.github/.release-please-manifest.json` by hand.
- To choose a version, add a `Release-As: X.Y.Z` footer to a commit.

## Building

Requires Go (see `go.mod`) and a C compiler for the cgo SQLite driver.

```bash
make build      # ./kenno
make test       # unit tests
make test-race  # with the race detector
```
