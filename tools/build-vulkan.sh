#!/usr/bin/env bash
# SPDX-License-Identifier: MIT
set -euo pipefail
here=$(cd -- "$(dirname -- "$0")" && pwd -P)
out=$(realpath -m -- "${1:-dist}")
work=$(mktemp -d)
trap 'python3 -c "import shutil,sys; shutil.rmtree(sys.argv[1])" "$work"' EXIT
cd "$work"
rev=d5c38ed1fc26ef1e9600aca77858ab9305750bf0
git init -q vkBasalt
git -C vkBasalt remote add origin https://github.com/Redemp/vkBasalt.git
git -C vkBasalt fetch -q --depth=1 origin "$rev"
git -C vkBasalt checkout -q --detach FETCH_HEAD
test "$(git -C vkBasalt rev-parse HEAD)" = "$rev"
patches="$here/../patches/vkBasalt"
git -C vkBasalt apply "$patches/depth-lifecycle.patch"
meson setup -Dwith_json=false --buildtype=release build vkBasalt
if [[ "${TEST_DEPTH:-0}" == 1 ]]; then
    ninja -C build -j "${JOBS:-2}"
    "${CXX:-c++}" -std=c++20 -IvkBasalt/src -Ibuild/src -o check "$patches/test.cpp" \
      build/src/libvkbasalt.so.p/*.o build/src/libkeyboard_input_x11.a build/src/reshade/libreshade.a -lX11
    # The simulated image view failure logs a single VK_ERROR_OUT_OF_DEVICE_MEMORY.
    ./check
fi
git -C vkBasalt apply "$patches/ac1.patch"
git -C vkBasalt diff --check
ninja -C build -j "${JOBS:-2}"
strip --strip-unneeded build/src/libvkbasalt.so
(
    echo "Modified vkBasalt $rev for AC1 Modern Graphics Overhaul."
    cat vkBasalt/LICENSE vkBasalt/src/reshade/LICENSE.md
    cd vkBasalt/src
    head -16 shader/cas.frag.glsl
    head -24 shader/deband.frag.glsl
    head -21 shader/dls.frag.glsl
    head -19 shader/fxaa3_11.h
    head -27 shader/smaa.h
    sed -n '7523,7539p' stb_image.h
) > Notices.txt
python3 "$here/pack.py" "$out/vkBasalt-AC1ModernGraphics-x86_64.zip" \
    libvkbasalt.so=build/src/libvkbasalt.so Notices.txt=Notices.txt
