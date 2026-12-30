# Optional 4K game capture on Linux

This source-only extra is for the **Vulkan profile**, the 32-bit Steam DX9 game under Proton WoW64 and an NVIDIA GPU that can encode HEVC Main 10. The reference environment is a Wayland session on CachyOS x86-64 with libobs 33.0.3. You can play the mod without installing this tool.

The recorder opens a Vulkan game source and the monitor of a temporary PulseAudio sink. It does not create desktop, camera or microphone sources. It records everything the selected game surface and sink contain, including any overlays already drawn there. Review your recording before sharing it.

## Build and use

1. Install the Vulkan profile. Start the game and confirm it outputs **3840 × 2160** in SDR. Close it before testing the recorder.
2. On Arch or CachyOS, install OBS Studio with the core plugins `obs-outputs`, `obs-ffmpeg`, `obs-libfdk`, `obs-nvenc` and `linux-pulseaudio`, the NVIDIA driver, Steam, Wayland, PipeWire with PulseAudio support, `pactl`, Python 3, Bash, GCC, pkg-config, CMake, Ninja, jq, curl, tar, bsdtar and coreutils. The build looks for OBS core modules under `/usr/lib/obs-modules/core` and helper programs in `/usr/bin`. Other distributions and Flatpak layouts will need changes. SIMDe and Vulkan headers are required. If missing, the script tries the system's Arch package catalog and extracts the headers temporarily without installing packages.
3. In the `recording` directory run `bin/compilar`. It downloads [obs-vkcapture 1.5.6](https://github.com/nowrep/obs-vkcapture/tree/v1.5.6), checks the source archive, applies the adaptation in `src/adaptar.py`, and builds into `recording/.runtime`. Leave this folder in place.
4. Save the Steam command printed by the Vulkan installer. For this game only, replace it with a wrapper around the same command, using both full paths below.

```sh
bash "/path/to/recording/bin/launch.sh" "/path/to/game/AC1ModernGraphics/launch.sh" %command%
```

5. Choose an existing writable directory on a drive with enough free space. The default is `~/Videos`. Run this from `recording` and wait for `AC1_GRABANDO` before playing.

```sh
AC1_RECORDINGS_DIR="/path/to/videos" bin/grabar-ac1
```

6. Exit through the game's menu when saving has finished. Wait for `AC1_FIN` and check the new MKV. Avoid manually sending other applications to the temporary audio sink. Start normally in Steam to play without recording. To remove the recorder, restore the original Vulkan launch command and remove the local build folder while everything is closed.

The command and desktop notifications use Spanish. A locked session directory and a separate Vulkan capture socket keep two copies from recording the same session. The source must identify the game process and have exactly the requested resolution. The recorder stops on sustained signal loss or low disk space. Leave ample room. Image complexity affects file size.

## Format and limitations

HEVC NVENC Main 10 at 60 FPS, P4, CQP 22, SDR Rec. 709 limited range, AAC stereo 48 kHz. A six-image queue absorbs brief differences between capture and presentation timing. A 60 FPS output may contain repeated frames if the game slows down. Check `AC1_JUEGO` for measured game rates and `AC1_STATS` for rendering and encoding counters. The SDR adjustment targets the NVIDIA EGL path tested with this game. Check colour on other hardware.

This folder is distributed under [GNU GPL v2](LICENSE). The queue header is also available under GPL v2 or later, as marked in that file. Third-party projects retain their own licenses. No OBS binaries, game files or recordings are distributed.
