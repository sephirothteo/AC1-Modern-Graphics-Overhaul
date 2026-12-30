#!/usr/bin/env bash
# SPDX-License-Identifier: MIT
# Apply only to the command passed by this game's launch options.
set -eu
if (( !$# )); then echo 'Usage: bash "/path/to/AC1ModernGraphics/launch.sh" %command%' >&2; exit 2; fi
dir=$(cd -- "$(dirname -- "$0")" && pwd -P)
export PROTON_USE_XALIA=0 PROTON_FORCE_LARGE_ADDRESS_AWARE=1
export PROTON_USE_WOW64=1 PROTON_ENABLE_WAYLAND=0
export DXVK_FRAME_RATE=60 DXVK_LOG_LEVEL="${DXVK_LOG_LEVEL:-warn}"
dll='dinput8=n,b'
if [[ -f "$dir/vkBasalt.conf" ]]; then
    export AC1MGO_POST=1
    export VKBASALT_CONFIG_FILE="$dir/vkBasalt.conf" VKBASALT_LOG_LEVEL="${VKBASALT_LOG_LEVEL:-error}"
    export XDG_DATA_DIRS="$dir:${XDG_DATA_DIRS:-/usr/local/share:/usr/share}"
    unset ENABLE_VKBASALT DISABLE_VKBASALT
else
    dll="d3d9=n,b;d3dcompiler_47=n,b;$dll"
fi
if [[ -f "$dir/../rtx.conf" ]] && [[ -f "$dir/../scripts/AC1RTX.asi" ]]; then
    export PROTON_ENABLE_NVAPI=1 PROTON_HIDE_NVIDIA_GPU=0 DXVK_ENABLE_NVAPI=1
fi
export WINEDLLOVERRIDES="$dll${WINEDLLOVERRIDES:+;$WINEDLLOVERRIDES}"
export DXVK_CONFIG_FILE="$dir/../dxvk.conf"
shopt -s nocaseglob nullglob
args=()
for arg in "$@"; do
    case "${arg,,}" in
        */assassinscreed_game.exe|*/assassinscreed_dx10.exe)
            for dx9 in "${arg%/*}"/[Aa]ssassinsCreed_Dx9.exe; do
                if [[ -f "$dx9" ]]; then arg=$dx9; break; fi
            done ;;
    esac
    args+=("$arg")
done
exec "${args[@]}"
