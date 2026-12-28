#!/usr/bin/env bash
# Tests for scripts/release-build.sh: the archive a GitHub release offers for
# this platform must hold a working, correctly stamped, self-contained kenno.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
fail=0
check() { if eval "$2"; then echo "ok   $1"; else echo "FAIL $1"; fail=1; fi; }

tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
os=$(go env GOOS) arch=$(go env GOARCH)
"$here/release-build.sh" v9.8.7 "$tmp/dist" >"$tmp/log" 2>&1 || cat "$tmp/log"

archive="$tmp/dist/kenno_${os}_${arch}.tar.gz"
check "names the archive after the platform" '[ -f "$archive" ]'
mkdir "$tmp/out"; tar -xzf "$archive" -C "$tmp/out" || true
check "ships the licence" '[ -f "$tmp/out/LICENSE" ]'

version=$("$tmp/out/kenno" version || true)
check "reports the release version" '[[ "$version" == *"kenno version v9.8.7"* ]]'
check "reports the commit" '[[ "$version" == *"$(git -C "$here" rev-parse --short HEAD)"* ]]'

# Runs a real query, so a build without a working SQLite driver fails here.
# XDG_* keeps it away from the user's own index.
check "opens a SQLite index" \
  'HOME="$tmp" XDG_CACHE_HOME="$tmp/cache" XDG_CONFIG_HOME="$tmp/config" "$tmp/out/kenno" integrity >"$tmp/integrity" 2>&1 || { cat "$tmp/integrity"; false; }'

if [ "$os" = linux ]; then
  check "needs no shared libraries on Linux" '[ -x "$tmp/out/kenno" ] && ! ldd "$tmp/out/kenno" >/dev/null 2>&1'
fi

usage=$("$here/release-build.sh" 2>&1 || true)
check "refuses to build without a version" '[[ "$usage" == *usage:* ]]'

exit $fail
