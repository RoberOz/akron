#!/usr/bin/env bash
# Builds build/bin/Akron-<version>-x86_64.AppImage: one file that runs on any recent x86_64 Linux.
# GTK and WebKitGTK are bundled, like Tauri and Wails v3 do, so users don't need to install anything.
#
# The bundled WebKit is the build machine's, so release builds run on a supported, up-to-date distro
# (GitHub Actions, see .github/workflows/release.yml); a build on an outdated system ships an outdated WebKit.
#
# Needs what `wails build` needs (see README) plus curl and gdk-pixbuf-thumbnailer (comes with GTK).
# Run from anywhere: scripts/build-appimage.sh
set -euo pipefail
cd "$(dirname "$0")/.."

# Pinned tools, checked against their SHA-256 before use
LINUXDEPLOY_URL=https://github.com/linuxdeploy/linuxdeploy/releases/download/1-alpha-20251107-1/linuxdeploy-x86_64.AppImage
LINUXDEPLOY_SHA256=c20cd71e3a4e3b80c3483cef793cda3f4e990aca14014d23c544ca3ce1270b4d
GTK_PLUGIN_URL=https://raw.githubusercontent.com/linuxdeploy/linuxdeploy-plugin-gtk/7a3fbc31a9e5075073ff8790f26effbac5f84453/linuxdeploy-plugin-gtk.sh
GTK_PLUGIN_SHA256=b0f4cbc684a0103a9651f0955b635eaea0096b3a66c0f5a2c2aa337960375171

VERSION=$(sed -n 's/.*"productVersion": *"\([^"]*\)".*/\1/p' wails.json)
TOOLS=build/appimage-tools
WORK=build/appimage
APPDIR=$WORK/AppDir

fetch() { # url sha256 file
  if [ ! -f "$3" ] || ! echo "$2  $3" | sha256sum -c --quiet - 2>/dev/null; then
    curl -fsSL -o "$3" "$1"
    echo "$2  $3" | sha256sum -c --quiet - || { rm -f "$3"; echo "Checksum mismatch: $3" >&2; exit 1; }
  fi
  chmod +x "$3"
}
mkdir -p "$TOOLS"
fetch "$LINUXDEPLOY_URL" "$LINUXDEPLOY_SHA256" "$TOOLS/linuxdeploy-x86_64.AppImage"
fetch "$GTK_PLUGIN_URL" "$GTK_PLUGIN_SHA256" "$TOOLS/linuxdeploy-plugin-gtk.sh"
# Lets the tools run without FUSE, and lets linuxdeploy find the GTK plugin
export APPIMAGE_EXTRACT_AND_RUN=1 PATH="$PWD/$TOOLS:$PATH" DEPLOY_GTK_VERSION=3 LINUXDEPLOY_OUTPUT_VERSION=$VERSION

# WebKitGTK 4.1 is the maintained one (current distros only ship it); 4.0 only for older build machines
if pkg-config --exists webkit2gtk-4.1; then
  wails build -clean -tags webkit2_41
else
  echo "Warning: building against WebKitGTK 4.0; release builds should use 4.1 on a supported distro" >&2
  wails build -clean
fi

rm -rf "$WORK"
mkdir -p "$WORK"
gdk-pixbuf-thumbnailer -s 256 build/appicon.png "$WORK/akron.png" # linuxdeploy accepts up to 512x512
cat > "$WORK/akron.desktop" <<'EOF'
[Desktop Entry]
Type=Application
Name=Akron
Comment=Achievement tracker for Steam
Exec=akron
Icon=akron
Terminal=false
Categories=Game;
EOF

# 1. The app, its libraries, GTK and WebKitGTK
linuxdeploy-x86_64.AppImage --appdir "$APPDIR" -e build/bin/akron -d "$WORK/akron.desktop" -i "$WORK/akron.png" \
  --plugin gtk

# 2. WebKit's helper processes, which the GTK plugin doesn't bundle, with their libraries
WEBKIT=$(ldd build/bin/akron | sed -n 's/^\s*\(libwebkit2gtk-[0-9.]*\)\.so.*/\1/p')
WEBKIT_DIR=${WEBKIT#lib} # e.g. webkit2gtk-4.0
SYSTEM_HELPERS=$(dirname "$(ldd build/bin/akron | sed -n "s/.*$WEBKIT\.so[^ ]* => \([^ ]*\).*/\1/p")")/$WEBKIT_DIR
HELPERS=$APPDIR/usr/lib/x86_64-linux-gnu/$WEBKIT_DIR
mkdir -p "$HELPERS"
cp -a "$SYSTEM_HELPERS"/. "$HELPERS/"
rm -f "$HELPERS/MiniBrowser" # a demo browser, not needed
DEPS=()
for f in "$HELPERS"/*; do DEPS+=(--deploy-deps-only="$f"); done
linuxdeploy-x86_64.AppImage --appdir "$APPDIR" "${DEPS[@]}"

# 3. WebKit looks for those helpers at a path compiled in under /usr. Make it relative ("/usr" → "././", same
# length) and start the app from the bundled usr/, so the bundled helpers are used (Tauri does the same).
sed -i 's|/usr|././|g' "$APPDIR"/usr/lib/"$WEBKIT".so.*
cat > "$APPDIR/apprun-hooks/akron-webkit.sh" <<'EOF'
# WebKit finds its helper processes relative to the working directory (see scripts/build-appimage.sh)
cd "$this_dir/usr"
EOF
sed -i 's|^exec "\$this_dir"/AppRun.wrapped|source "$this_dir"/apprun-hooks/"akron-webkit.sh"\n\nexec "$this_dir"/AppRun.wrapped|' \
  "$APPDIR/AppRun"

# 4. License notices. The bundled libraries (GTK, WebKitGTK, GLib… mostly LGPL) must ship with their licenses
# and a pointer to their source; the WebKit change from step 3 is noted too.
DOC=$APPDIR/usr/share/doc
NOTICES=$DOC/akron/THIRD_PARTY_NOTICES.txt
mkdir -p "$DOC/akron"
cp LICENSE "$DOC/akron/LICENSE"
cat > "$NOTICES" <<EOF
Akron bundles the libraries below from Ubuntu $(lsb_release -rs) packages, under their own licenses.
Each package's license is in usr/share/doc/<package>/copyright; its source is at the link next to it.

They are unmodified, except $WEBKIT: the /usr prefix of its built-in paths is replaced with ././ (same
length) so that it finds its helper processes inside the AppImage (see scripts/build-appimage.sh).

EOF
declare -A SEEN
UNKNOWN=()
while IFS= read -r f; do
  # Find the package by the file's exact system path (a name-only match can hit unrelated software)
  rel=${f#"$APPDIR"/usr/lib/}
  pkg=
  for p in "/usr/lib/x86_64-linux-gnu/$rel" "/usr/lib/$rel" "/lib/x86_64-linux-gnu/$rel"; do
    pkg=$(dpkg -S "$p" 2>/dev/null | head -n 1 | cut -d: -f1 | cut -d, -f1) && [ -n "$pkg" ] && break
  done
  [ -n "$pkg" ] || { UNKNOWN+=("$rel"); continue; }
  [ -z "${SEEN[$pkg]:-}" ] || continue
  SEEN[$pkg]=1
  read -r src ver < <(dpkg-query -W -f='${source:Package} ${source:Version}\n' "$pkg")
  mkdir -p "$DOC/$pkg"
  cp -L "/usr/share/doc/$pkg/copyright" "$DOC/$pkg/copyright"
  echo "$pkg  https://launchpad.net/ubuntu/+source/$src/$ver" >> "$NOTICES"
done < <(find "$APPDIR/usr/lib" -type f \( -name '*.so*' -o -path "*/$WEBKIT_DIR/*" \) | sort)
echo "AppImage runtime (MIT)  https://github.com/AppImage/type2-runtime" >> "$NOTICES"
# Files no package owns (e.g. caches the GTK plugin generates) carry no license; list them to check by hand
[ ${#UNKNOWN[@]} -eq 0 ] || printf 'Not from a package, check: %s\n' "${UNKNOWN[@]}" >&2

# The Go modules compiled into akron and the npm packages in its frontend (MIT/BSD/…) need their notices too
license_of() { find "$1" -maxdepth 1 -type f -iregex '.*/\(licen[cs]e\|copying\|notice\)[^/]*' | sort | head -n 1; }
echo -e "\nCompiled into Akron (licenses in usr/share/doc/akron/go and usr/share/doc/akron/npm):" >> "$NOTICES"
mkdir -p "$DOC/akron/go/std" && cp "$(go env GOROOT)/LICENSE" "$DOC/akron/go/std/"
echo "Go standard library $(go env GOVERSION)" >> "$NOTICES"
go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}} {{.Dir}}{{end}}{{end}}' . | sort -u |
  while read -r mod ver dir; do
    lic=$(license_of "$dir")
    [ -n "$lic" ] || { echo "No license file in Go module $mod" >&2; exit 1; }
    mkdir -p "$DOC/akron/go/$mod" && cp "$lic" "$DOC/akron/go/$mod/"
    echo "$mod $ver" >> "$NOTICES"
  done
(cd frontend && npm ls --omit=dev --all --parseable) | tail -n +2 | sort -u | while read -r dir; do
  name=$(node -p 'const p = require(process.argv[1] + "/package.json"); p.name + " " + p.version' "$dir")
  lic=$(license_of "$dir")
  [ -n "$lic" ] || { echo "No license file in npm package $name" >&2; exit 1; }
  mkdir -p "$DOC/akron/npm/${name% *}" && cp "$lic" "$DOC/akron/npm/${name% *}/"
  echo "$name" >> "$NOTICES"
done

# 5. Pack it
(cd "$WORK" && linuxdeploy-x86_64.AppImage --appdir AppDir --output appimage)
mv "$WORK/Akron-$VERSION-x86_64.AppImage" build/bin/
echo "Built build/bin/Akron-$VERSION-x86_64.AppImage"
