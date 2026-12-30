#!/usr/bin/env bash
# SPDX-License-Identifier: MIT
# Cross-compile the optional x86 mod. No game files or proprietary runtime.
set -euo pipefail
here=$(cd -- "$(dirname -- "$0")" && pwd -P)
out=$(realpath -m -- "${1:-dist}")
work=$(mktemp -d)
trap 'python3 -c "import shutil,sys; shutil.rmtree(sys.argv[1])" "$work"' EXIT
cd "$work"
get_repo(){
    git init -q "$1"
    git -C "$1" remote add origin "https://github.com/$2.git"
    git -C "$1" fetch -q --depth=1 origin "$3"
    git -C "$1" checkout -q --detach FETCH_HEAD
    test "$(git -C "$1" rev-parse HEAD)" = "$3"
}
get_repo AC1RTX sephirothteo/Assassin-s-creed1_RTX bb924848fd46e1c1caab0a0940b3439114e3ac2d
get_repo MinHook TsudaKageyu/minhook c3fcafdc10146beb5919319d0683e44e3c30d537
git -C AC1RTX apply "$here/../patches/AC1RTX/local-textures.patch"
runtime=aedf244c83591584de6b690da08ad55373b1c732
mkdir -p include/remix include/remixapi obj
while read -r hash path; do
    curl -fsSL --retry 2 --max-time 120 --proto '=https' --proto-redir '=https' \
        "https://raw.githubusercontent.com/RemixPlus/remix-plus/$runtime/public/include/$path" -o "include/$path"
    printf '%s  %s\n' "$hash" "include/$path" | sha256sum --status -c -
done <<'HEADERS'
c71ba59650f5083f8d571c18a0571da60f021435703e810425896b8ac52ce015 remix/remix.h
7ca4be95f9dfe970a2c1bee1a1dff77c37347d6cdbcfa6fa0ab5ab53d139456b remix/remix_c.h
2528fca3f2804404bc57f325b17cb1c17079a104d3be2546dfad0fd52e7a238b remixapi/bridge_remix_api.h
HEADERS
# MinGW consumes the API in the mod, it does not export the bridge functions.
sed -i 's/^#elif defined(_MSC_VER)$/#elif defined(_MSC_VER) || defined(__MINGW32__)/' include/remixapi/bridge_remix_api.h
for f in MinHook/src/{buffer,hook,trampoline,hde/hde32}.c; do
    i686-w64-mingw32-clang -O2 -c -IMinHook/include "$f" -o "obj/$(basename "$f").o"
done
for f in AC1RTX/mod/src/*.cpp; do
    i686-w64-mingw32-clang++ -std=c++20 -O3 -msse2 -flto=full -c -DNOMINMAX -DWIN32_LEAN_AND_MEAN \
        -D_CRT_SECURE_NO_WARNINGS -fms-extensions -IMinHook/include -Iinclude "$f" -o "obj/$(basename "$f").o"
done
i686-w64-mingw32-clang++ -flto=full -O3 -static -shared -o AC1RTX.asi obj/*.o -luser32 -lgdi32 -lgdiplus -Wl,-s,--no-insert-timestamp
python3 "$here/pack.py" "$out/AC1RTX-AC1ModernGraphics-x86.zip" AC1RTX.asi=AC1RTX.asi \
    AC1RTX.txt=AC1RTX/LICENSE MinHook.txt=MinHook/LICENSE.txt Remix-API.txt="$here/../licenses/Remix-API.txt" \
    LICENSE="$here/../LICENSE"
