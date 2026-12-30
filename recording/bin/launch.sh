#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-2.0-only
set -euo pipefail
if (( $# < 2 )); then
    echo 'Usage in Steam: bash "/path/to/recording/bin/launch.sh" "/path/to/game/AC1ModernGraphics/launch.sh" %command%' >&2
    exit 2
fi
root=$(cd -- "$(dirname -- "$0")/.." && pwd -P)
tmp="${XDG_RUNTIME_DIR:-/run/user/$(id -u)}/ac1-4k"
unset OBS_VKCAPTURE AC1_COLA
if [[ -O "$tmp/sesion" && -O "$tmp/cola" ]] && read -r pid < "$tmp/sesion" &&
   [[ "$pid" =~ ^[0-9]+$ ]] && kill -0 "$pid" 2>/dev/null; then
    [[ -s "$root/.runtime/captura/usr/lib/libVkLayer_obs_vkcapture.so" ]]
    unset DISABLE_OBS_VKCAPTURE MANGOHUD DXVK_HUD
    export XDG_DATA_DIRS="/usr/share:${XDG_DATA_DIRS:-/usr/local/share}:$root/.runtime/captura"
    export DISABLE_VK_LAYER_VALVE_steam_overlay_1=1 OBS_VKCAPTURE=1 AC1_COLA="$tmp/cola"
    export PROTON_USE_PIPEWIRE=0 PULSE_SINK="ac1_4k_$pid"
fi
exec bash "$@"
