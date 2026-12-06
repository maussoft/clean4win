#!/bin/bash
#
# go install github.com/tc-hib/go-winres@latest
# sudo apt install wine
#
# Cross compiles clean4win.exe for Windows and runs it with Wine:
#
#   ./run.sh --demo       # made-up apps, nothing is removed
#
# Wine has no app packages of Windows, so without --demo the list of apps
# stays empty or shows an error. CLEAN4WIN_THEME=dark shows the
# dark colours.
set -e
cd "$(dirname "$0")"

missing=
command -v go >/dev/null || missing="$missing go"
command -v wine >/dev/null || missing="$missing wine"
winres=$(command -v go-winres || echo ~/go/bin/go-winres)
[ -x "$winres" ] || missing="$missing go-winres"
if [ -n "$missing" ]; then
	echo "missing:$missing" >&2
	echo "install with: sudo apt install golang wine" >&2
	echo "              go install github.com/tc-hib/go-winres@latest" >&2
	exit 1
fi

"$winres" make --in winres/winres.json --arch amd64 --out cmd/clean4win/rsrc
GOOS=windows GOARCH=amd64 go build -ldflags=-H=windowsgui -o clean4win.exe ./cmd/clean4win
exec wine clean4win.exe "$@"
