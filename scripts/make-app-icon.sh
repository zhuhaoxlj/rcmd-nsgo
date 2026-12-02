#!/bin/sh
# Build packaging/icon/AppIcon.icns from the full-bleed master PNG.
#
# macOS draws its own rounded mask over an app icon, so the master must be a
# square that fills the entire canvas. A "sticker" export with transparent
# margins and a baked-in shadow leaves a visible ring around the icon once the
# system mask is applied.
set -eu

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
src=${1:-"$root/packaging/icon/Icon.png"}
out=${2:-"$root/packaging/icon/AppIcon.icns"}

if [ ! -f "$src" ]; then
	echo "make-app-icon: missing master image $src" >&2
	exit 1
fi

width=$(sips -g pixelWidth "$src" | awk '/pixelWidth/ {print $2}')
height=$(sips -g pixelHeight "$src" | awk '/pixelHeight/ {print $2}')
if [ "$width" != "$height" ] || [ "${width:-0}" -lt 1024 ]; then
	echo "make-app-icon: $src must be square and at least 1024px (got ${width}x${height})" >&2
	exit 1
fi

work=$(mktemp -d "${TMPDIR:-/tmp}/rcmd-icon.XXXXXX")
trap 'rm -rf "$work"' EXIT
set -- "$work/AppIcon.iconset"
mkdir -p "$1"

for spec in \
	"icon_16x16 16" \
	"icon_16x16@2x 32" \
	"icon_32x32 32" \
	"icon_32x32@2x 64" \
	"icon_128x128 128" \
	"icon_128x128@2x 256" \
	"icon_256x256 256" \
	"icon_256x256@2x 512" \
	"icon_512x512 512" \
	"icon_512x512@2x 1024"; do
	name=${spec% *}
	side=${spec#* }
	sips -z "$side" "$side" "$src" --out "$1/$name.png" >/dev/null
done

mkdir -p "$(dirname -- "$out")"
iconutil -c icns "$1" -o "$out"
echo "  ✓ $(basename -- "$out")"
