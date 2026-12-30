#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Index a user's local uncompressed TexMod ZIP for the optional RTX build."""
import argparse
from pathlib import Path
import struct
import zipfile


def build_index(path):
    records, seen = [], set()
    length = path.stat().st_size
    with path.open("rb") as raw, zipfile.ZipFile(path) as z:
        definition = z.getinfo("texmod.def")
        if definition.file_size > 4 * 1024**2:
            raise ValueError("texmod.def exceeds 4 MiB")
        for line in z.read(definition).decode("utf-8-sig").splitlines():
            if not line.strip():
                continue
            key, name = line.split("|", 1)
            if not name.lower().endswith(".dds"):
                continue
            key = int(key, 16)
            if not 0 <= key < 2**32 or key in seen:
                raise ValueError("Invalid or duplicate texture key")
            seen.add(key)
            entry = z.getinfo(name)
            if entry.compress_type != zipfile.ZIP_STORED or entry.flag_bits & 1:
                raise ValueError(f"{name} must be stored without compression or encryption")
            raw.seek(entry.header_offset + 26)
            n, extra = struct.unpack("<HH", raw.read(4))
            start = entry.header_offset + 30 + n + extra
            raw.seek(start)
            header = raw.read(128)
            if len(header) != 128 or header[:4] != b"DDS " or struct.unpack_from("<I", header, 4)[0] != 124:
                raise ValueError(f"Bad DDS header in {name}")
            height, width, _, _, levels = struct.unpack_from("<5I", header, 12)
            fmt = struct.unpack_from("<I", header, 84)[0]
            levels = levels or 1
            if not 0 < width <= 8192 or not 0 < height <= 8192 or levels > 14:
                raise ValueError(f"Unsupported size in {name}")
            if fmt not in (0x31545844, 0x35545844, 0):
                raise ValueError(f"Unsupported compression in {name}")
            size = 0
            for mip in range(levels):
                w, h = max(1, width >> mip), max(1, height >> mip)
                block_size = 8 if fmt == 0x31545844 else 16
                size += w * h * 4 if not fmt else ((w + 3) // 4) * ((h + 3) // 4) * block_size
            end = start + 128 + size
            if size != entry.file_size - 128 or size > 64 * 1024**2 or end > min(length, 0x7FFFFFFF):
                raise ValueError(f"Unsupported layout in {name}")
            records.append(struct.pack("<7I", key, start + 128, size, width, height, levels, fmt or 21))
    if not records:
        raise ValueError("No compatible DDS textures")
    return b"".join(records)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("zip", type=Path, help="Local scripts/mods/AC1_Natural.zip")
    args = parser.parse_args()
    if args.zip.name != "AC1_Natural.zip":
        parser.error("Expected AC1_Natural.zip")
    data = build_index(args.zip)
    with args.zip.with_suffix(".idx").open("xb") as out:
        out.write(data)
    print(len(data) // 28, "DDS entries")
