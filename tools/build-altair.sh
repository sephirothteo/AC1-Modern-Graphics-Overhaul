#!/usr/bin/env bash
# SPDX-License-Identifier: MIT
# Bundle the GPL component with all pinned source trees and build files.
set -euo pipefail
here=$(cd -- "$(dirname -- "$0")" && pwd -P)
out=$(realpath -m -- "${1:-dist}")
work=$(mktemp -d)
trap 'python3 -c "import shutil,sys; shutil.rmtree(sys.argv[1])" "$work"' EXIT
cd "$work"
rev=bce7838783569f5860126d5d1359b26cd17708cc
git init -q AltairFix
cd AltairFix
git remote add origin https://github.com/animus-reforged/AltairFix.git
git fetch -q --depth=1 origin "$rev"
git checkout -q --detach FETCH_HEAD
test "$(git rev-parse HEAD)" = "$rev"
git submodule update -q --init --recursive --depth 1
git submodule status --recursive > "$work/submodules.txt"
if grep -q '^[-+U]' "$work/submodules.txt"; then exit 1; fi
tar --sort=name --owner=0 --group=0 --numeric-owner --mtime='2026-01-01 UTC' \
   --exclude='.git' -C "$work" -cf - AltairFix | gzip -n -9 > "$work/source.tar.gz"
for cc in i686-w64-mingw32-gcc i686-w64-mingw32-g++; do command -v "$cc"; done
export CFLAGS="\"-ffile-prefix-map=$work=.\" \"-fdebug-prefix-map=$work=.\""
export CXXFLAGS="$CFLAGS" LDFLAGS="-Wl,--no-insert-timestamp"
cmake --preset mingw32-release
cmake --build --preset mingw32-release --target AltairFix -j "${JOBS:-2}"
cp "$here/build-altair.sh" "$work/build-altair.sh"
python3 "$here/pack.py" "$out/AltairFix-1.0.0-Release.zip" \
    AltairFix.asi=output/scripts/AltairFix.asi LICENSE=LICENSE source.tar.gz="$work/source.tar.gz" \
    submodules.txt="$work/submodules.txt" build-altair.sh="$work/build-altair.sh" pack.py="$here/pack.py"
