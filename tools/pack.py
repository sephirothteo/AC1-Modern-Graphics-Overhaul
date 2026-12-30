#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Write a release ZIP with stable order and timestamps from an explicit file list."""
from pathlib import Path, PurePosixPath
import stat
import sys
import zipfile

out = Path(sys.argv[1])
files = {}
for item in sys.argv[2:]:
    name, src = item.split("=", 1)
    if not name or PurePosixPath(name).is_absolute() or ".." in PurePosixPath(name).parts or name in files:
        raise ValueError(f"Invalid member {name}")
    files[name] = Path(src)
if not files:
    raise ValueError("No inputs")
out.parent.mkdir(parents=True, exist_ok=True)
with zipfile.ZipFile(out, "x", compression=zipfile.ZIP_DEFLATED) as z:
    for name, src in sorted(files.items()):
        member = zipfile.ZipInfo(name, (2026, 1, 1, 0, 0, 0))
        member.create_system = 3
        mode = 0o755 if name.endswith((".sh", ".command", ".so")) or name == "ac1-graphics" else 0o644
        member.external_attr = (stat.S_IFREG | mode) << 16
        z.writestr(member, src.read_bytes(), compress_type=zipfile.ZIP_DEFLATED, compresslevel=9)
