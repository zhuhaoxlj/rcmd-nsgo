#!/bin/sh
set -eu

version=$1
input=dist/rcmd-nsgo-$version-linux_x64
asset=rcmd-nsgo-$version-linux-x64.deb
stage=$(mktemp -d "${TMPDIR:-/tmp}/rcmd-deb.XXXXXX")
trap 'rm -rf "$stage"' EXIT

mkdir -p "$stage/DEBIAN" "$stage/usr/bin" "$stage/usr/share/applications" \
    "$stage/usr/share/pixmaps" "$stage/usr/share/doc/rcmd-nsgo" dist/releases
install -m 755 "$input/rcmd-nsgo" "$stage/usr/bin/rcmd-nsgo"
install -m 644 "$input/dev.mark.rcmdnsgo.desktop" "$stage/usr/share/applications/"
install -m 644 "$input/dev.mark.rcmdnsgo.png" "$stage/usr/share/pixmaps/"
install -m 644 LICENSE "$stage/usr/share/doc/rcmd-nsgo/copyright"

cat > "$stage/DEBIAN/control" <<EOF
Package: rcmd-nsgo
Version: $version
Architecture: amd64
Section: utils
Priority: optional
Maintainer: rcmd-nsgo maintainers (github.com/zhuhaoxlj/rcmd-nsgo)
Depends: libgtk-4-1 (>= 4.14)
Homepage: https://github.com/zhuhaoxlj/rcmd-nsgo
Description: Keyboard-driven application switcher for Xorg
 Hold Right Alt (AltGr), choose an application's letter, then release to switch.
EOF

if command -v dpkg-deb >/dev/null 2>&1; then
    dpkg-deb --root-owner-group -Zgzip --build "$stage" "dist/releases/$asset"
else
    docker run --rm -v "$stage:/package:ro" -v "$PWD/dist/releases:/output" debian:trixie \
        dpkg-deb --root-owner-group -Zgzip --build /package "/output/$asset"
fi
(cd dist/releases && shasum -a 256 "$asset" > "$asset.sha256")
