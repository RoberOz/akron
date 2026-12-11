#!/usr/bin/env bash
# Puts Akron's LICENSE and the licenses of the Go modules and npm packages compiled into it (MIT/BSD/…) in DIR,
# and appends their list to DIR/THIRD_PARTY_NOTICES.txt. Used by the Linux AppImage and the Windows installer.
# Needs Go and the frontend's npm packages installed. Usage: scripts/third-party-notices.sh DIR
set -euo pipefail
cd "$(dirname "$0")/.."
DIR=$1
NOTICES=$DIR/THIRD_PARTY_NOTICES.txt

# Go and npm print Windows paths on Windows; Git Bash's tools want Unix ones
unix_path() { if command -v cygpath >/dev/null; then cygpath -u "$1"; else echo "$1"; fi; }
license_of() { find "$1" -maxdepth 1 -type f -iregex '.*/\(licen[cs]e\|copying\|notice\)[^/]*' | sort | head -n 1; }

mkdir -p "$DIR/go/std"
cp LICENSE "$DIR/LICENSE"
cat >> "$NOTICES" <<EOF

Compiled into Akron, under their own licenses (license texts in the go and npm folders next to this file):
Go standard library $(go env GOVERSION)
EOF
cp "$(unix_path "$(go env GOROOT)")/LICENSE" "$DIR/go/std/"
go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}} {{.Dir}}{{end}}{{end}}' . | sort -u |
  while read -r mod ver dir; do
    lic=$(license_of "$(unix_path "$dir")")
    [ -n "$lic" ] || { echo "No license file in Go module $mod" >&2; exit 1; }
    mkdir -p "$DIR/go/$mod" && cp "$lic" "$DIR/go/$mod/"
    echo "$mod $ver" >> "$NOTICES"
  done
(cd frontend && npm ls --omit=dev --all --parseable) | tail -n +2 | sort -u | while read -r dir; do
  name=$(node -p 'const p = require(process.argv[1] + "/package.json"); p.name + " " + p.version' "$dir")
  lic=$(license_of "$(unix_path "$dir")")
  # packages that don't ship their license file: its text from the package's own repo, kept in scripts/licenses
  [ -n "$lic" ] || [ ! -d "scripts/licenses/${name% *}" ] || lic=$(license_of "scripts/licenses/${name% *}")
  [ -n "$lic" ] || { echo "No license file in npm package $name" >&2; exit 1; }
  mkdir -p "$DIR/npm/${name% *}" && cp "$lic" "$DIR/npm/${name% *}/"
  echo "$name" >> "$NOTICES"
done
