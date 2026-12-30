# SPDX-License-Identifier: MIT
"""Compare Gamescope shutdown after short, finite vkcube runs."""
import os
from pathlib import Path
import shlex
import signal
import subprocess as sp
import sys

original, candidate, directory = map(Path, sys.argv[1:])
failed = False
with (directory / "results.tsv").open("x", encoding="utf-8") as results:
    def record(*fields):
        print(*fields, sep="\t", flush=True)
        print(*fields, file=results, sep="\t", flush=True)

    record("build", "wsi", "frames", "trial", "exit", "cube", "child_shutdown")
    for version, binary, wsi, counts, repeats in [
        ("original", original, "xcb", (12, 74, 175), 1),
        ("candidate", candidate, "xcb", (12, 74, 175), 2),
        ("candidate", candidate, "wayland", (23, 271), 1),
        ("candidate", candidate, "xcb", (840,), 1),
    ]:
        for i in range(repeats):
            for frames in counts:
                log = directory / f"{version}-{wsi}-{frames}-{i+1}.log"
                display = ["--expose-wayland"] if wsi == "wayland" else []
                args = [str(binary), "--backend", "headless", "-w", "1280", "-h", "720",
                        "-W", "1280", "-H", "720", "-r", "60", "-o", "60", *display,
                        "--", "vkcube", "--wsi", wsi, "--c", str(frames)]
                with log.open("xb") as stream:
                    stream.write((shlex.join(args)+"\n").encode())
                    stream.flush()
                    proc = sp.Popen(args, stdout=stream, stderr=sp.STDOUT, start_new_session=True)
                    try:
                        rc = proc.wait(timeout=45)
                    except sp.TimeoutExpired:
                        os.killpg(proc.pid, signal.SIGTERM)
                        try:
                            proc.wait(timeout=5)
                        except sp.TimeoutExpired:
                            os.killpg(proc.pid, signal.SIGKILL)
                            proc.wait()
                        rc = "timeout"
                data = log.read_text(errors="replace")
                cube = "Selected GPU" in data or "Present mode" in data
                child = "Primary child shut down!" in data
                record(version, wsi, frames, i+1, rc, cube, child)
                if not cube or not child or (version == "candidate" and rc != 0):
                    failed = True
sys.exit(int(failed))
