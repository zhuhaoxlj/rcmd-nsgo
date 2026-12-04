#!/bin/sh
set -eu

go_cmd=$1
version=$2
module=github.com/nsgo-dev/nsgo
required_nsgo=v0.1.0
patch_file="$PWD/packaging/nsgo-gtk-4.6.patch"
actual_nsgo=$("$go_cmd" list -m -f '{{.Version}}' "$module")
if [ "$actual_nsgo" != "$required_nsgo" ]; then
    echo "Review the GTK compatibility patch for NSGo $actual_nsgo before building Ubuntu." >&2
    exit 1
fi

"$go_cmd" mod download "$module"
source_dir=$("$go_cmd" list -m -f '{{.Dir}}' "$module")
stage=$(mktemp -d "${TMPDIR:-/tmp}/rcmd-nsgo-gtk.XXXXXX")
trap 'rm -rf "$stage"' EXIT
cp -R "$source_dir" "$stage/nsgo"
chmod -R u+w "$stage/nsgo"
(cd "$stage/nsgo" && git apply --recount "$patch_file")

# Keep the compatibility patch in the Linux build only. The nsgo CLI's
# child Go process also reads GOFLAGS when it compiles the application.
cp go.mod "$stage/ubuntu.mod"
cp go.sum "$stage/ubuntu.sum"
"$go_cmd" mod edit -modfile="$stage/ubuntu.mod" -replace="$module=$stage/nsgo"
GOFLAGS="${GOFLAGS:+$GOFLAGS }\"-modfile=$stage/ubuntu.mod\"" \
    "$go_cmd" tool nsgo build -target linux_x64 -installers=false -version "$version"
