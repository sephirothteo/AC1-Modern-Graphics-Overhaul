# Optional RTX Remix experiment

**Use a separate game installation and a separate save profile.** This is an alternative renderer. It uses its own `d3d9.dll` and is incompatible with the ReShade DLL in the same folder. It does not use AltairFix. The normal Vulkan and ReShade profiles deliver steadier frame times on the reference PC.

## Setup

1. Start with a clean copy of the tested Steam DX9 edition, an NVIDIA RTX GPU and a working driver with Vulkan and DLSS Ray Reconstruction support. Run the clean copy once. Back up your game settings and saves. A second folder alone can still share your saves, so create a new profile in-game. On Linux, use a separate Wine or Proton prefix.
2. Obtain the [Remix Plus 32-bit game artifact](https://github.com/RemixPlus/remix-plus/actions/runs/52703847604/artifacts/18224540216) from the [upstream run](https://github.com/RemixPlus/remix-plus/actions/runs/52703847604). The tested artifact is `rtx-remix-for-x86-games-583-aedf244-release` from [commit aedf244](https://github.com/RemixPlus/remix-plus/tree/aedf244c83591584de6b690da08ad55373b1c732), API 1.26. GitHub may require sign-in. This is a time-limited development artifact. The expected ZIP SHA-256 is `f7d96635a5109b7259aaf2abbd2be497f25067e08fb10bf2609cff5d6443f724`. If this build expires, use one of the raster profiles until a compatible runtime is verified.
3. Check that hash before unpacking. Linux users can run `sha256sum archive.zip` with the actual file name. Windows users can run `Get-FileHash .\archive.zip`. Follow the artifact's instructions and place all its files in the separate game folder, including the hidden `.trex` folder. Preserve the licenses. Do not mix client and server builds.
4. Run `ac1-graphics -game "path/to/your/RTX/copy" -profile rtx -dry-run` and review the plan. Then run the same command without `-dry-run` or use option **4**. The installer checks the game build, both D3D9 libraries, the bridge and Ray Reconstruction. It installs the ASI loader, EaglePatch+, a build of AC1RTX for the Remix Plus API, and local configuration. The runtime itself is a separate download. If a configuration file differs, keep it safe and start from a clean test folder.
5. For the tested 4K output choose `DisplayWidth=3840`, `DisplayHeight=2160`, `RefreshRate=60`, `Multisampling=0`, `VSynch=0` and `ShadowDistance=0` in `[Graphics]` of the **test profile's** `Assassin.ini`. The game's own shadows are replaced by traced lighting. Leave the game closed while changing the file. The installer does not touch your profile. For 2560 × 1440 change both resolution values and use `rtx.qualityDLSS = 1` in `rtx.conf`.
6. Start the DX9 executable from this copy. On Linux, use the generated `AC1ModernGraphics/launch.sh` for this copy only. Check `scripts/AC1RTX.log` for `bridge_initRemixApi -> 0`. Check `rtx-remix/logs/remix-dxvk.log` for `DLSS-RR` and the actual render and output sizes. First startup can be slow. Allow the game to finish saving before leaving.
7. To remove, close the game, uninstall the RTX profile using option **6** and restore the old launch command. The separately acquired runtime, logs, caches and any modified files remain yours to manage. Keep the saves.

## What to expect

In one 4K test with an RTX 3080, i7-6700K and Proton, the runtime rendered at **1280 × 720** and reconstructed to **3840 × 2160**. NVENC recorded 60 frames per second, including repeated frames. Actual game input averaged **52.8 FPS** indoors over 18 seconds and **52.3 FPS** outdoors over 17 seconds. There were slower frames during movement. No frame generation was used. This particular test included a local texture pack, separate from the download.

Reflex is disabled in this profile. Repeated exits completed on the reference PC, although the runtime still logged a warning about live device objects during shutdown. Lighting, glass, transparency, the sky and transitions may differ from the original. Some materials have only approximate shading. The culling optimization is conservative but needs testing in more locations. Treat this as a preview.

## Optional local textures

The RTX plugin can read compatible DDS textures from your own **uncompressed TexMod archive** named `scripts/mods/AC1_Natural.zip`. Only use files you have permission to use. The project includes no textures or game data. With the game closed, run the following from the extracted installer or source directory.

```sh
python3 tools/index-textures.py "/path/to/your/RTX/copy/scripts/mods/AC1_Natural.zip"
```

On Windows you can use `py -3` in place of `python3`. The tool writes a small `AC1_Natural.idx` next to the ZIP. Keep the pair together, regenerate the index if the archive changes and remove the index to stop using this feature. Only compatible DDS entries are indexed. How many get loaded depends on the location. The plugin does not import the separate game archives from texture mods.

## Resumen en español

RTX es una opción experimental para una **copia separada del juego y de la partida**. Requiere el paquete x86 de Remix Plus enlazado arriba, una RTX y una versión de Proton o Windows compatible. Comprueba el SHA-256, extrae el paquete completo junto al ejecutable DX9 y usa la opción **4**. Desactiva el multimuestreo y las sombras originales en la configuración de prueba. En Linux aplica el lanzador solo a esa copia. Si el paquete de desarrollo ha caducado, usa el perfil Vulkan o ReShade.

A 4K se parte de 720p. Se midieron 52,8 FPS en la biblioteca y 52,3 FPS en el patio con una RTX 3080 y texturas opcionales. En movimiento puede bajar más. Seguimos viendo un aviso de recursos gráficos al cerrar aunque el juego termina. La opción **6** retira los archivos sin modificar añadidos por el instalador. Conserva tus partidas y gestiona por separado el paquete de Remix Plus.
