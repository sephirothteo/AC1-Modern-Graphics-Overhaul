# Assassin's Creed 1 – Modern Graphics Overhaul

**[Download v1.3.0](https://github.com/sephirothteo/AC1-Modern-Graphics-Overhaul/releases/tag/v1.3.0)** · [Nexus Mods · ReShade edition](https://www.nexusmods.com/assassinscreed/mods/242) · [Guía en español](docs/ES.md) · [Manual ReShade setup](docs/Manual.txt) · [Source and licenses](docs/Components.md)

Modern Graphics Overhaul gives the original PC release of *Assassin's Creed Director's Cut* more natural lighting in SDR. Look at the shadows where the stone steps meet a wall, the bounce of colour from nearby surfaces and the detail in the folds of a white robe. The shader works with the game's original textures. It uses scene depth and colour, so it only sees surfaces in the current frame.

| ReShade off | ReShade on |
| --- | --- |
| [![Courtyard without the shader](https://github.com/sephirothteo/AC1-Modern-Graphics-Overhaul/releases/download/v1.1.0/CourtyardOff.jpg)](https://github.com/sephirothteo/AC1-Modern-Graphics-Overhaul/releases/download/v1.1.0/CourtyardOff.jpg) | [![Courtyard with the shader](https://github.com/sephirothteo/AC1-Modern-Graphics-Overhaul/releases/download/v1.1.0/CourtyardOn.jpg)](https://github.com/sephirothteo/AC1-Modern-Graphics-Overhaul/releases/download/v1.1.0/CourtyardOn.jpg) |

Two 4K screenshots taken seconds apart in the same game session in Masyaf. Both use the game's original textures, EaglePatch+ and AltairFix. The character and fog move between frames. [Library before](https://github.com/sephirothteo/AC1-Modern-Graphics-Overhaul/releases/download/v1.1.0/LibraryOff.jpg) · [Library after](https://github.com/sephirothteo/AC1-Modern-Graphics-Overhaul/releases/download/v1.1.0/LibraryOn.jpg)

## New in 1.3

The experimental [RTX profile](docs/RTX.md) now uses 16× anisotropic filtering and keeps more detail on nearby buildings. A new daylight grade gives sunlit stone a slightly warmer tone. The profile reduces bloom, removes the simulated lens fringe and vignette, and applies light sharpening after DLSS reconstruction. Keep `AdvancedDynamicLighting=1` and `PostFX=0` in the separate RTX copy. [See the tests and how to adjust these settings](docs/RTX.md#what-to-expect).

Compare the 4K library view with [RTX 1.2](https://github.com/sephirothteo/AC1-Modern-Graphics-Overhaul/releases/download/v1.3.0/RTX-1.2-Library.jpg) and [RTX 1.3](https://github.com/sephirothteo/AC1-Modern-Graphics-Overhaul/releases/download/v1.3.0/RTX-1.3-Library.jpg). Both screenshots use the same optional local textures.

**Upgrading RTX from 1.2.0 or 1.1.0** · Back up the settings for the RTX copy. Use option **6** in the installer you used before ([1.2.0](https://github.com/sephirothteo/AC1-Modern-Graphics-Overhaul/releases/tag/v1.2.0) or [1.1.0](https://github.com/sephirothteo/AC1-Modern-Graphics-Overhaul/releases/tag/v1.1.0)). Review any retained files and move conflicting ones aside. Use option **4** in 1.3.0. Offline installs use the 1.2.0 AC1RTX archive. The other profiles are unchanged. The manual ReShade ZIP on GitHub and Nexus Mods stays at 1.1.0.

## Shader changes in 1.1

The shader uses surface orientation to give upward-facing stone and the underside of an arch different amounts of diffuse light. A depth-aware filter estimates local brightness at two scales. This brings out small features in masonry while limiting sharpening in very dark fabric and sunlit highlights. On Linux the two DXVK raster profiles use a small texture detail bias. If fine lines shimmer, set `d3d9.samplerLodBias = 0` in `dxvk.conf` with the game closed. The installer will keep an edited file when removed.

**Upgrading from 1.0.0** · Back up custom settings. For the manual ReShade edition, replace just `AC1ModernGraphics.fx` and reload effects. For a managed installation, use option **6** in the [old installer](https://github.com/sephirothteo/AC1-Modern-Graphics-Overhaul/releases/tag/v1.0.0), review any retained settings and then install 1.3.0. Never overwrite another mod's files. Your game saves are outside the installer.

## Pick one edition

| I play on… | Download from Releases | How to start |
| --- | --- | --- |
| Windows with a clean Steam DX9 install | `windows-amd64.zip` on a typical 64-bit PC | Extract and run `ac1-graphics.exe`, option **1** |
| Linux x86-64, Vulkan 1.3, Proton WoW64 and X11 or XWayland | `linux-amd64.zip` | Run `./ac1-graphics` in a terminal, option **2** |
| An existing ReShade setup, a different DX9 build or a compatible Wine wrapper | `ReShade.zip` | Follow [the manual guide](docs/Manual.txt). The ZIP contains the shader and preset, with no executable |
| An RTX system set aside for experiments | Installer for Windows or Linux, option **4** | Read [the RTX guide](docs/RTX.md) first. Use a separate game copy |

Match the **suffix** in the table to the release file name. The installer architecture is that of the host. The game and its ASI plugins are 32-bit. Additional builds cover 32-bit Windows, ARM64 Windows and Linux, plus macOS Intel and Apple Silicon (`darwin`). These are file installers for existing compatible setups. They provide no game port or compatibility layer. For macOS, ARM and untested game builds, start with the manual shader. Only the DX9 path has been tested. There is no console version.

## First launch

1. Run the unmodified game once, choose your resolution and close it. Back up your saves and any custom settings. Choose the folder containing `AssassinsCreed_Dx9.exe`. To locate it in Steam, use **Manage → Browse local files**.
2. Run the installer as your own user. Review the file list and downloads before confirming. The full profiles require the [tested Steam executable](docs/Components.md). Matching files are shared. If a file differs, the installer stops and leaves it in place. Use a separate clean copy or the shader edition for an existing mod setup.
3. On Linux, paste the exact Steam launch option printed by the tool. A native 64-bit Vulkan loader must be able to see the layer. The Linux ReShade profile also needs native **32-bit d3dcompiler_47** in the game prefix. Keep the Steam launch option specific to this game.
4. Start **AssassinsCreed_Dx9.exe**. For **ReShade**, turn multisampling off, restart and use Scroll Lock to toggle effects or Home to open ReShade. For **Vulkan**, use 4× MSAA and Home to toggle. If 4× is hidden in the menu, set `Multisampling=2` under `[Graphics]` in your backed-up `Assassin.ini` with the game closed. Recheck the value if you change resolution. Keep VSync off when using the 60 FPS limiter.
5. Check depth as described in [Manual.txt](docs/Manual.txt). For Vulkan, temporarily set `VKBASALT_LOG_LEVEL=debug` in front of the launch command and look for `AC1 scene depth` with your resolution and `samples=4`. A visible change in colour alone does not confirm contact shadows.

Both full raster profiles add 4096-pixel shadow maps, a longer detail distance and a 60 FPS limit. The Linux Vulkan profile also uses post-process SMAA and a depth resolve for 4× MSAA. The presets skip the intro videos. Gameplay and cutscenes are kept. To watch the intro videos, set `SkipIntroVideos=0` in `scripts/EaglePatchAC1.ini`.

### Terminal and offline use

```sh
./ac1-graphics -game "/path/to/Assassins Creed" -profile vulkan -dry-run
./ac1-graphics -game "/path/to/Assassins Creed" -profile vulkan
./ac1-graphics -game "/path/to/Assassins Creed" -verify
./ac1-graphics -game "/path/to/Assassins Creed" -uninstall
```

```powershell
.\ac1-graphics.exe -game "D:\SteamLibrary\steamapps\common\Assassins Creed" -profile reshade
```

`-dry-run` lists the changes, download URLs and SHA-256 values without writing or connecting. Use `-offline "/directory/of/archives"` to read the [pinned downloads](docs/Components.md) locally. `-profile shader` needs no downloads and adds the effect, preset and license for an existing ReShade installation. Add the printed shader directory to ReShade.

**Removal and updates.** Close the game. Choose **6** or use `-uninstall` with the version that created the installation. On Linux restore your previous Steam launch options. Only unchanged files added by the installer are removed. Check the printed list of edited or shared files. Settings written by the game, logs, caches and files you changed are kept. Remove or move conflicting leftovers yourself if switching profiles. Keep `AC1ModernGraphics/install.json` until removal.

## What was measured

Steam DX9 under Proton CachyOS Native 11, GeForce RTX 3080 with driver 620.85.02 and Core i7-6700K. The game ran in an isolated Gamescope session at 3840 × 2160 with a 60 FPS cap. NVENC recorded HEVC Main 10, SDR Rec. 709. Measurements count frames received from the game, including the time spent waiting for slow frames. No frame generation was used.

| 1.1.0 test on this PC | Measured gameplay | Mean rate | Encoder skips during the full recording |
| --- | ---: | ---: | ---: |
| ReShade 6.9.1, MSAA off, original game textures | 58 s | 60.00 FPS | 0 |
| Vulkan, SMAA, 4× MSAA, optional local textures | 100 s | 60.00 FPS | 0 |

The ReShade sample included the library, movement through the doorway and a view of the courtyard. The recording lasted 65 seconds. The Vulkan test included movement through the library and upstairs towards the garden. A separate Vulkan run using the recorder from launch captured 111 seconds of gameplay at 60.00 FPS with no repeated frames in that interval. The whole 150-second recording including startup and shutdown had three frames skipped by the encoder. The optional texture pack is not included. Different routes and textures make these runs unsuitable for ranking the renderers.

A short run cannot predict every mission, city or system. The capture queue can repeat a frame even when the encoder skips none. Lower resolution or try `AC1_STEPS=4` in place of the default 8 for more headroom. Thin geometry, screen edges, moving fog, menus and the HUD may show artifacts. The experimental [1.3.0 RTX profile](docs/RTX.md#what-to-expect) averaged 57.9 and 56.6 FPS in 58-second tests with local textures and optional CPU placement. DLSS Ray Reconstruction scales 1280 × 720 to 4K. The moving section averaged 52.1–55.9 FPS.

## Recording on Linux

The [optional capture source and setup guide](https://github.com/sephirothteo/AC1-Modern-Graphics-Overhaul/tree/v1.3.0/recording) cover the 4K60 NVENC recording path for the Vulkan profile on CachyOS and compatible Arch installations. It is a separate GPL component and is not installed with the graphics mod.

## Development

Go 1.25 or newer, standard library only for the installer. Run `go test ./...`, `go vet ./...` and `go build -trimpath -o ac1-graphics .`. See [component builds, credits and upstream fixes](docs/Components.md). Please include the DX9 build, OS, profile, GPU and a short reproduction when reporting a problem. Keep personal paths and saved games out of public reports.

This is an unofficial community project. [MIT](LICENSE) covers the original installer, shader, preset and documentation. Third-party components retain their own licenses. The game, its art, trademark and screenshots are outside the MIT grant. No game files, saves or third-party texture packs are distributed. OpenAI Codex generated project code, configuration and text. The screenshots are from the game.
