#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Optional per-session CPU placement for AC1RTX on a specific Linux 4C/8T layout."""
import argparse
from contextlib import suppress
import os
from pathlib import Path
import subprocess as sp
import sys
import time


def supported():
    if sys.platform != 'linux' or os.sched_getaffinity(0) != set(range(8)):
        return False
    cpu = Path('/sys/devices/system/cpu')
    return all((cpu / f'cpu{i}/topology/thread_siblings_list').read_text().strip() == f'{i},{i + 4}'
               for i in range(4))


def sample(game):
    pids = sp.run(['pgrep', '-u', str(os.getuid()), '-i', '-x', 'NvRemixBridge.e|assassinscreed_'],
                  capture_output=True, text=True, timeout=2).stdout
    readings = {}
    for pid in pids.split():
        proc = Path('/proc', pid)
        with suppress(OSError):
            if (proc / 'cwd').resolve(strict=True) != game:
                continue
            for thread in (proc / 'task').iterdir():
                with suppress(OSError, ValueError, IndexError):
                    name = (thread / 'comm').read_text().strip()
                    ns = int((thread / 'schedstat').read_text().split()[0])
                    readings[thread, name] = ns
    return readings


def choose(before, after, duration):
    usage = sorted(((after[k] - v, k) for k, v in before.items() if k in after), reverse=True)
    by_core = {}
    for used, (path, name) in usage:
        if name.startswith('TaskThread') and used > duration * .36:
            by_core.setdefault(3, path)
        if name == 'NvRemixBridge.e' and path.name == path.parent.parent.name:
            by_core.setdefault(2, path)
        if name == 'dxvk-cs':
            by_core.setdefault(1, path)
    if set(by_core) != {1, 2, 3}:
        return {}
    # Do not mix multiple clients or servers working in the same directory.
    if len({path.parent.parent for path, _ in before}) != 2:
        return {}
    main = {path: core for core, path in by_core.items()}
    return {entry: main.get(entry[0]) for _, entry in usage}


def place(game):
    if not supported():
        return False
    game = game.resolve(strict=True)
    if not (game / 'scripts/AC1RTX.asi').is_file():
        return False
    before = sample(game)
    if not before:
        return False
    start = time.monotonic_ns()
    time.sleep(2.4)
    after = sample(game)
    plan = choose(before, after, time.monotonic_ns() - start)
    changed = set()
    for (path, name), core in plan.items():
        with suppress(OSError):
            if (path / 'cwd').resolve(strict=True) != game or (path / 'comm').read_text().strip() != name:
                continue
            tid = int(path.name)
            if core is None:
                os.sched_setaffinity(tid, {0, 4, 5, 6})
                continue
            os.sched_setaffinity(tid, {3, 7} if core == 3 else {core})
            changed.add(core)
            # Many desktop sessions disallow negative nice values. Affinity still works.
            target = {1: -3, 2: -5, 3: -7}[core]
            if os.getpriority(os.PRIO_PROCESS, tid) > target:
                os.setpriority(os.PRIO_PROCESS, tid, target)
    return changed == {1, 2, 3}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('game', type=Path, help='RTX game folder, after entering the world')
    args = parser.parse_args()
    if sys.platform != 'linux' or os.getuid() == 0:
        parser.error('Run as your regular Linux desktop user.')
    try:
        if place(args.game):
            print('Set CPU affinity for this AC1RTX session. Priorities depend on user permissions.')
            return 0
    except (OSError, ValueError, sp.SubprocessError) as err:
        parser.error(str(err))
    print('Could not apply the full layout. Check CPU topology, game folder and in-game activity.', file=sys.stderr)
    return 1


if __name__ == '__main__':
    sys.exit(main())
