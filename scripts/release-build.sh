#!/usr/bin/env bash
# Usage: release-build.sh VERSION [DIST_DIR]
# Builds kenno for this machine's platform (or GOARCH, on a Mac) and writes
# DIST_DIR/kenno_OS_ARCH.tar.gz (default DIST_DIR: dist).
#
# The SQLite driver needs cgo, so each platform is built on a runner with its own
# C compiler; only macOS's can target both architectures. The names carry no version, so that
# releases/latest/download/<name> is a stable link.
set -euo pipefail
version=${1:?usage: release-build.sh VERSION [DIST_DIR]}
dist=${2:-dist}
mkdir -p "$dist"
dist=$(cd "$dist" && pwd)
cd "$(dirname "$0")/.."

os=$(go env GOOS) arch=$(go env GOARCH)
pkg=github.com/shalomb/kenno/cmd
# The commit's date, not today's, so that a rebuild gives the same stamp.
date=$(TZ=UTC git log -1 --date=format-local:%Y-%m-%dT%H:%M:%SZ --format=%cd)
ldflags="-s -w -X $pkg.Version=$version -X $pkg.GitCommit=$(git rev-parse --short HEAD) -X $pkg.BuildDate=$date"
tags=sqlite_omit_load_extension
if [ "$os" = linux ]; then
  # Link statically, so the binary does not depend on the runner's glibc.
  tags+=,netgo,osusergo
  ldflags+=" -linkmode external -extldflags -static"
fi

stage=$(mktemp -d); trap 'rm -rf "$stage"' EXIT
CGO_ENABLED=1 go build -trimpath -tags "$tags" -ldflags "$ldflags" -o "$stage/kenno" .
cp LICENSE README.md "$stage/"
archive="$dist/kenno_${os}_${arch}.tar.gz"
tar -czf "$archive" -C "$stage" kenno LICENSE README.md
echo "$archive"
