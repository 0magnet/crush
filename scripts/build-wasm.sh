#!/bin/sh
# build-wasm.sh [OUTDIR]
#
# Builds crush for GOOS=js GOARCH=wasm, for a page built on
# github.com/0magnet/bottle (the Skywire wasm visor's desk), into OUTDIR
# (default build/wasm): crush.wasm.gz, its sha256 and the license.
#
# github.com/atotto/clipboard, which bubbles/textinput imports, has no js
# file, so one is added to a vendored copy for this build only: a clipboard
# that reports it is not available. vendor/ is not committed.
set -eu
out=${1:-build/wasm}
cd "$(dirname "$0")/.."
go mod vendor
clip=vendor/github.com/atotto/clipboard
if [ ! -f "$clip/clipboard_js.go" ]; then
	cat >"$clip/clipboard_js.go" <<'EOF'
//go:build js

package clipboard

import "errors"

var errNoClipboard = errors.New("clipboard: not available in js/wasm")

func readAll() (string, error) { return "", errNoClipboard }

func writeAll(string) error { return errNoClipboard }
EOF
fi
# The version is the commit, dirty only when a tracked file differs: Go's
# own VCS stamp would call every build dirty for the untracked vendor/.
commit=$(git rev-parse HEAD)
version="0magnet-$(git rev-parse --short=12 HEAD)"
git diff --quiet HEAD -- . ':!vendor' || version="$version-dirty"
pkg=github.com/charmbracelet/crush/internal/version
mkdir -p "$out"
GOOS=js GOARCH=wasm go build -mod=vendor -trimpath -buildvcs=false -tags sqlite3_dotlk \
	-ldflags="-s -w -X $pkg.Version=$version -X $pkg.Commit=$commit -X $pkg.BuildID=$commit" \
	-o "$out/crush.wasm" .
gzip -9 -n -f "$out/crush.wasm"
(cd "$out" && sha256sum crush.wasm.gz >crush.wasm.gz.sha256)
cp LICENSE.md "$out/crush.LICENSE.md"
ls -la "$out"
cat "$out/crush.wasm.gz.sha256"
