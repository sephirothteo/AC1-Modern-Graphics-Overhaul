#!/usr/bin/env bash
# SPDX-License-Identifier: MIT
# Exercise shutdown in an isolated upstream build. Nothing is installed.
set -euo pipefail
umask 077
ulimit -c 0
here=$(cd -- "$(dirname -- "$0")" && pwd -P)
base=7b1e43e0d713808195b561b1544a9c37ad6ad2a0
if (( $# != 1 )); then echo 'Usage: bash check.sh NEW_LOG_DIRECTORY' >&2; exit 2; fi
mkdir -- "$1"
out=$(cd -- "$1" && pwd -P)
work=$(mktemp -d)
cleanup() {
  python3 - "$work" <<'CLEAN'
import shutil, sys
shutil.rmtree(sys.argv[1])
CLEAN
}
trap cleanup EXIT
export XDG_CACHE_HOME="$work/cache" GIT_TERMINAL_PROMPT=0
export CC="${CC:-cc}" CXX="${CXX:-c++}"
if ! command -v meson >/dev/null; then
  python3 -m venv "$work/env"
  "$work/env/bin/python" -m pip --disable-pip-version-check install 'meson==1.13.1'
  export PATH="$work/env/bin:$PATH"
fi
# Light Arch installs can lack these development files. Extract only in the build tree.
arch_headers() {
  local url hash name
  read -r url hash name < <(pacman -Sddp --print-format '%l %h %n' "$1")
  [[ "$url" == https://* && "$hash" =~ ^[0-9a-f]{64}$ && "$name" == "$1" ]]
  shift
  curl -fsSL --retry 2 --max-time 120 --proto '=https' --proto-redir '=https' "$url" -o "$work/package"
  printf '%s  %s\n' "$hash" "$work/package" | sha256sum --status -c -
  bsdtar -xf "$work/package" -C "$work" "$@"
}
if command -v pacman >/dev/null; then
  if ! pkg-config --exists catch2-with-main; then
    arch_headers catch2 usr/include usr/lib usr/share/pkgconfig
  fi
  if [[ ! -e /usr/include/vulkan/vulkan.h ]]; then
    arch_headers vulkan-headers usr/include
  fi
  if [[ ! -e /usr/include/wayland-protocols/ext-image-copy-capture-v1-enum.h ]]; then
    arch_headers wayland-protocols usr/include usr/share
    sed -i "s|^prefix=.*|prefix=$work/usr|" "$work/usr/share/pkgconfig/wayland-protocols.pc"
  fi
  export CPATH="$work/usr/include${CPATH:+:$CPATH}" LIBRARY_PATH="$work/usr/lib${LIBRARY_PATH:+:$LIBRARY_PATH}"
  export PKG_CONFIG_PATH="$work/usr/share/pkgconfig:$work/usr/lib/pkgconfig${PKG_CONFIG_PATH:+:$PKG_CONFIG_PATH}"
fi
cd "$work"
git init -q source
git -C source remote add origin https://github.com/ValveSoftware/gamescope.git
git -C source fetch -q --depth=1 origin "$base"
git -C source checkout -q --detach FETCH_HEAD
test "$(git -C source rev-parse HEAD)" = "$base"
git -C source submodule update --init --depth 1 -- src/reshade subprojects/libliftoff \
  subprojects/vkroots subprojects/wlroots thirdparty/SPIRV-Headers
git -C source apply --check "$here/exit.patch"
git -C source diff --exit-code
meson setup --prefix=/usr -Dbuildtype=debugoptimized -Db_ndebug=true -Doptimization=2 \
  -Ddebug=false -Denable_openvr_support=false -Denable_gamescope_wsi_layer=false \
  -Dbenchmark=disabled -Denable_tests=true build source >"$out/meson.log" 2>&1 || { tail -25 "$out/meson.log"; exit 1; }
build_scope() {
  ninja -C build -j "${JOBS:-3}" src/gamescope tests/gamescope_tests tests/reaper_test_helper >"$out/$1-build.log" 2>&1 ||
    { tail -20 "$out/$1-build.log"; return 1; }
  cp build/src/gamescope "$1"
  "./$1" --version >"$out/$1-version.log" 2>&1
  build/tests/gamescope_tests --reporter compact >"$out/$1-tests.log" 2>&1
  tail -3 "$out/$1-tests.log"
}
build_scope original
git -C source apply "$here/exit.patch"
git -C source diff --check
build_scope candidate
printf 'revision=%s\nbackend=headless\n' "$base" >"$out/environment.txt"
if command -v nvidia-smi > /dev/null; then
  nvidia-smi --query-gpu=name,driver_version --format=csv >>"$out/environment.txt" || true
fi
unset DISPLAY WAYLAND_DISPLAY
python3 "$here/run.py" "$work/original" "$work/candidate" "$out"
