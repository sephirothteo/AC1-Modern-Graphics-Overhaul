#!/usr/bin/env bash
# SPDX-License-Identifier: MIT
set -euo pipefail
out=$(realpath -m -- "${1:-dist}")
cd -- "$(dirname -- "$0")/.."
python3 tools/pack.py "$out/AC1-Modern-Graphics-Overhaul-1.1.0-ReShade.zip" \
    AC1ModernGraphics/Shaders/AC1ModernGraphics.fx=assets/AC1ModernGraphics.fx \
    AC1ModernGraphics/AC1ModernGraphics.ini=assets/AC1ModernGraphics.ini \
    README.txt=docs/Manual.txt LICENSE.txt=LICENSE
