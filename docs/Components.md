# Components and build notes

The original installer, shader, preset and documentation are available under the [MIT license](../LICENSE). The following projects retain their own licenses. The game and game art are not part of this grant.

## Supported DX9 build

The full profiles check the Steam executable of *Assassin's Creed Director's Cut* (app 15100) with SHA-256 `2fa8d50c60398cc249c6d908de46b15f48e445dd0c605b5956e94fa2f445a713`. If the check fails, the shader-only profile is available for testing with your own DirectX 9 ReShade setup. The installer does not alter the executable, Steam account, registry, save files or global graphics driver settings.

## Online and offline installation

The [source list](https://github.com/sephirothteo/AC1-Modern-Graphics-Overhaul/blob/v1.3.0/downloads.go) contains the exact URLs, checksums and selected archive members. The installer reads downloaded files in memory and checks the SHA-256 of each archive before extracting any member. A failed download or mismatched hash aborts installation. It does not run the ReShade setup program. For offline use, place only the archives needed for your profile in the same directory, with the names below, and pass `-offline "path/to/directory"`. `-dry-run` prints the URLs and hashes.

| File | Needed for | Source |
| --- | --- | --- |
| `Ultimate-ASI-Loader-NoPDB.zip` | ReShade, Vulkan, RTX | [ThirteenAG, 10.1.4](https://github.com/ThirteenAG/Ultimate-ASI-Loader/releases/tag/v10.1.4) |
| `EaglePatch+AC1.zip` | ReShade, Vulkan, RTX | [Rodrigo-Matsuura, 1.5.2](https://github.com/Rodrigo-Matsuura/EaglePatchPlus/releases/tag/v1.5.2) |
| `ReShade_Setup_6.9.1.exe` | ReShade | [crosire and contributors, official installer](https://reshade.me/downloads/ReShade_Setup_6.9.1.exe) |
| `AltairFix-1.0.0-Release.zip` | ReShade, Vulkan | [Release 1.0.0](https://github.com/sephirothteo/AC1-Modern-Graphics-Overhaul/releases/tag/v1.0.0), built from [AltairFix bce7838](https://github.com/animus-reforged/AltairFix/tree/bce7838783569f5860126d5d1359b26cd17708cc) |
| `vkBasalt-AC1ModernGraphics-x86_64.zip` | Vulkan | Release 1.0.0, based on [Redemp/vkBasalt d5c38ed](https://github.com/Redemp/vkBasalt/tree/d5c38ed1fc26ef1e9600aca77858ab9305750bf0) |
| `AC1RTX-AC1ModernGraphics-x86.zip` | RTX | Release 1.2.0, [AC1RTX fork bb92484](https://github.com/sephirothteo/Assassin-s-creed1_RTX/tree/bb924848fd46e1c1caab0a0940b3439114e3ac2d) and [MinHook](https://github.com/TsudaKageyu/minhook/tree/c3fcafdc10146beb5919319d0683e44e3c30d537) |

The v1.3.0 installers include the AC1Daylight grade and fetch the unchanged RTX plugin from [release 1.2.0](https://github.com/sephirothteo/AC1-Modern-Graphics-Overhaul/releases/tag/v1.2.0). AltairFix and vkBasalt still come from [release 1.0.0](https://github.com/sephirothteo/AC1-Modern-Graphics-Overhaul/releases/tag/v1.0.0). Their hashes have not changed. The manual ZIP and `-profile shader` use no downloads. Install [ReShade](https://reshade.me/) separately for those. The [RTX runtime](RTX.md) is acquired separately. For any profile, keep the license notices with the components if redistributing them.

## Building the project on Linux

The installer uses only the Go standard library. Go 1.25 or newer is required. The cross-build script uses Bash, Python 3, GNU coreutils and a new output directory. Set `JOBS` for the number of build jobs. Scripts for components fetch their pinned upstream sources and remove temporary build trees on exit.

```sh
go test ./...
go vet ./...
go build -trimpath -o ac1-graphics .
tools/manual.sh manual-output
tools/build-altair.sh dist
TEST_DEPTH=1 tools/build-vulkan.sh dist
tools/build-rtx.sh dist
# Check the component hashes against downloads.go before building installers.
tools/release.sh dist
```

- **AltairFix** uses the upstream MinGW 32-bit release preset, CMake, Ninja, Git submodules, GNU tar and gzip. The reference build used LLVM-MinGW. The component archive contains the license, build scripts, pinned submodule list and complete corresponding source, including submodules. Unpack `source.tar.gz` and run `cmake --preset mingw32-release` followed by `cmake --build --preset mingw32-release --target AltairFix` from the AltairFix directory.
- **vkBasalt** needs a C++20 compiler, Git, Meson, Ninja, Vulkan, SPIR-V and X11 development headers, glslang tools and strip. The packaged x86-64 build needs a recent Linux runtime including GLIBC 2.38 and GLIBCXX 3.4.32. Use a WoW64 Proton build that loads 64-bit Vulkan layers. If the runtime is too old, build locally or use ReShade. The first patch fixes depth view lifetimes. `TEST_DEPTH=1` runs a synthetic Vulkan dispatch test with one intentional image-view allocation failure. The second patch adds AC1 depth selection and 4× MSAA resolve. The archive includes upstream and shader notices.
- **AC1RTX** uses LLVM-MinGW for x86 with full link-time optimization, Git, curl and verified Remix Plus API headers. The optional local DDS adapter applies to the Steam and Remix Plus port of [manusabba97's mod](https://github.com/manusabba97/Assassin-s-creed1_RTX). The archive includes the AC1RTX, MinHook, API and project license notices. No Remix runtime is included.
- **Gamescope** is independent of the installer. [Local patch, shutdown test and reproduction steps](https://github.com/sephirothteo/AC1-Modern-Graphics-Overhaul/tree/v1.0.0/patches/gamescope) are included for Linux testing. No system compositor is replaced.

Archive ordering and timestamps are fixed. Native compiler versions, build environments and flags can change the output bytes. A local rebuild must pass the same tests. To use different local builds with the installer, verify the inputs, update the corresponding digests in your own source tree and compile your installer. Release binaries are unsigned. The SHA-256 values in the release can be checked with `sha256sum -c SHA256SUMS` in a directory containing all listed files.

## Related upstream work

- [AltairFix release build](https://github.com/animus-reforged/AltairFix/pull/4)
- [vkBasalt depth resource handling](https://github.com/Redemp/vkBasalt/pull/5)
- [obs-vkcapture SDR capture](https://github.com/nowrep/obs-vkcapture/pull/321)
- [AC1RTX Steam and Remix Plus compatibility](https://github.com/manusabba97/Assassin-s-creed1_RTX/pull/1)
- [Remix Plus bridge lifetime](https://github.com/RemixPlus/remix-plus/pull/246)

Each change has its own review status. The pinned components here do not depend on these proposals being merged.
