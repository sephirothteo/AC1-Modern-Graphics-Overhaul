#!/usr/bin/env bash
# SPDX-License-Identifier: MIT
# Run in Bash on Linux. Supply a new directory or one containing the three
# optional components built by build-{altair,vulkan,rtx}.sh.
set -euo pipefail
out=$(realpath -m -- "${1:-dist}")
cd -- "$(dirname -- "$0")/.."
work=$(mktemp -d)
trap 'python3 -c "import shutil,sys; shutil.rmtree(sys.argv[1])" "$work"' EXIT
export CGO_ENABLED=0
go test ./...
go vet ./...
mkdir -p "$out"
tools/manual.sh "$out"
for platform in windows-amd64 windows-386 windows-arm64 linux-amd64 linux-arm64 darwin-amd64 darwin-arm64; do
    os=${platform%-*}
    cpu=${platform#*-}
    exe=ac1-graphics
    if [[ $os == windows ]]; then exe+=.exe; fi
    echo "$platform"
    GOOS=$os GOARCH=$cpu go build -p "${JOBS:-2}" -trimpath -buildvcs=false -ldflags="-s -w" -o "$work/$exe" .
    extra=()
    if [[ $os == linux && $cpu == amd64 ]]; then extra+=(tools/rtx-affinity.py=tools/rtx-affinity.py); fi
    python3 tools/pack.py "$out/AC1-Modern-Graphics-Overhaul-1.2.0-$platform.zip" \
        "$exe=$work/$exe" LICENSE=LICENSE README.md=README.md \
        docs/ES.md=docs/ES.md docs/Manual.txt=docs/Manual.txt docs/RTX.md=docs/RTX.md \
        docs/Components.md=docs/Components.md tools/index-textures.py=tools/index-textures.py "${extra[@]}"
done
cd "$out"
test ! -e SHA256SUMS
shopt -s nullglob
LC_ALL=C sha256sum -- *.zip *.jpg >SHA256SUMS
sha256sum --check SHA256SUMS
