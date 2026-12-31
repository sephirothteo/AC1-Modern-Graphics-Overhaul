# Optional RTX Remix experiment

**Use a separate game installation and a separate save profile.** This is an alternative renderer. It uses its own `d3d9.dll` and is incompatible with the ReShade DLL in the same folder. It does not use AltairFix. The normal Vulkan and ReShade profiles deliver steadier frame times on the reference PC.

## Setup

1. Start with a clean copy of the tested Steam DX9 edition, an NVIDIA RTX GPU and a working driver with Vulkan and DLSS Ray Reconstruction support. Run the clean copy once. Back up your game settings and saves. A second folder alone can still share your saves, so create a new profile in-game. On Linux, use a separate Wine or Proton prefix.
2. Obtain the [Remix Plus 32-bit game artifact](https://github.com/RemixPlus/remix-plus/actions/runs/52703847604/artifacts/18224540216) from the [upstream run](https://github.com/RemixPlus/remix-plus/actions/runs/52703847604). The tested artifact is `rtx-remix-for-x86-games-583-aedf244-release` from [commit aedf244](https://github.com/RemixPlus/remix-plus/tree/aedf244c83591584de6b690da08ad55373b1c732), API 1.26. GitHub may require sign-in. This is a time-limited development artifact. The expected ZIP SHA-256 is `f7d96635a5109b7259aaf2abbd2be497f25067e08fb10bf2609cff5d6443f724`. If this build expires, use one of the raster profiles until a compatible runtime is verified.
3. Check that hash before unpacking. Linux users can run `sha256sum archive.zip` with the actual file name. Windows users can run `Get-FileHash .\archive.zip`. Follow the artifact's instructions and place all its files in the separate game folder, including the hidden `.trex` folder. Preserve the licenses. Do not mix client and server builds.
4. Run `ac1-graphics -game "path/to/your/RTX/copy" -profile rtx -dry-run` and review the plan. Then run the same command without `-dry-run` or use option **4**. The installer checks the game build, both D3D9 libraries, the bridge and Ray Reconstruction. It installs the ASI loader, EaglePatch+, a build of AC1RTX for the Remix Plus API, and local configuration. The runtime itself is a separate download. If a configuration file differs, keep it safe and start from a clean test folder.
5. For the tested 4K output choose `DisplayWidth=3840`, `DisplayHeight=2160`, `RefreshRate=60`, `Multisampling=0`, `VSynch=0`, `ShadowDistance=0`, `PostFX=0` and `AdvancedDynamicLighting=1` in `[Graphics]` of the **test profile's** `Assassin.ini`. The game's own shadows are replaced by traced lighting. Leave the game closed while changing the file. The installer does not touch your profile. For 2560 × 1440 change both resolution values and use `rtx.qualityDLSS = 1` in `rtx.conf`.
6. Start the DX9 executable from this copy. On Linux, use the generated `AC1ModernGraphics/launch.sh` for this copy only. Check `scripts/AC1RTX.log` for `bridge_initRemixApi -> 0`. Check `rtx-remix/logs/remix-dxvk.log` for `DLSS-RR` and the actual render and output sizes. First startup can be slow. Allow the game to finish saving before leaving.
7. To remove, close the game, uninstall the RTX profile using option **6** and restore the old launch command. The separately acquired runtime, logs, caches and any modified files remain yours to manage. Keep the saves.

## What to expect

Remix reconstructs **3840 × 2160 from 1280 × 720** with DLSS Ray Reconstruction on this preset. Frame generation is off. The following measurements count new frames delivered by the game to an NVENC recorder on an i7-6700K and RTX 3080 10 GB under Proton. A 60 FPS file can contain repeats.

One route in Masyaf covers 18 seconds looking into the library, 22 seconds jumping down, moving through the hall and descending the stairs, then 18 seconds looking across the courtyard. The same saved position, controller sequence, local texture pack and 60 FPS limit were used for the rows below. Small differences in NPC positions and the final camera angle are normal.

| 4K output while recording | Library | Moving | Courtyard | 58 s mean | Repeated frames |
| --- | ---: | ---: | ---: | ---: | ---: |
| 1.1.0 | 52.5 | 45.4 | 49.7 | 48.9 FPS | 18.5% |
| 1.2.0 with other CPU work | 55.4 | 52.6 | 59.5 | 55.6 FPS | 7.3% |
| 1.2.0 | 59.9 | 56.0 | 60.0 | 58.4 FPS | 2.6% |
| 1.2.0, fresh game copy | 59.7 | 58.1 | 59.8 | 59.1 FPS | 1.5% |
| 1.3.0, pass 1 | 59.1 | 55.9 | 59.0 | 57.9 FPS | 3.6% |
| 1.3.0, pass 2 | 59.6 | 52.1 | 59.2 | 56.6 FPS | 5.7% |

All recordings in this table used NVENC HEVC Main 10 at 60 FPS and had zero encoder skips. The first 1.2.0 run coincided with background compilation. On the next run the lab's CPU temperature guard stopped the test during the exit sequence, after capture had finished. The last 1.2.0 run completed the exit sequence normally. The timings cover short game segments with a warm Remix pipeline cache. Busy cities, camera turns and the first launch can be slower.

The 1.2.0 and 1.3.0 rows include the optional Linux CPU adjustment below. A development build of the 1.2.0 preset averaged 57.8 FPS without it and 58.8 with it. An independent test of the [upstream patch](https://github.com/manusabba97/Assassin-s-creed1_RTX/pull/1) using the game's own textures and CPU adjustment averaged 59.0 FPS. Those runs use different builds. They do not measure texture cost.

### Compare the two RTX profiles

| RTX 1.2.0 | RTX 1.3.0 |
| --- | --- |
| [![Library with RTX 1.2](https://github.com/sephirothteo/AC1-Modern-Graphics-Overhaul/releases/download/v1.3.0/RTX-1.2-Library.jpg)](https://github.com/sephirothteo/AC1-Modern-Graphics-Overhaul/releases/download/v1.3.0/RTX-1.2-Library.jpg) | [![Library with RTX 1.3](https://github.com/sephirothteo/AC1-Modern-Graphics-Overhaul/releases/download/v1.3.0/RTX-1.3-Library.jpg)](https://github.com/sephirothteo/AC1-Modern-Graphics-Overhaul/releases/download/v1.3.0/RTX-1.3-Library.jpg) |

Open each 4K screenshot at full size and compare the books to the left of the window, the masonry around the arch and the railing. Separate runs use the same starting view, local AC1 Natural textures and 720p input to DLSS Ray Reconstruction. Subtle movement, light sampling and exposure can differ between frames. The texture archive is separate from the download.

### Adjust the 1.3.0 picture

Close the game before editing the RTX copy. The installer preserves modified files on removal. Save your changes separately before reinstalling.

- The new `rtx-remix/colorgrade/AC1Daylight.conf` preset applies a small warmth and contrast adjustment in linear light before tone mapping. To use the default color response, set `rtx.tonemap.gradePreset = None` and `rtx.tonemap.exposureBias = -0.57` in `rtx.conf`.
- Texture filtering uses up to 16× anisotropy and a small negative mip bias. If edges shimmer during a pan, try `rtx.upscalingMipBias = 0`. If sharpening brings out noise, change `rtx.sharpening.sharpness` from `0.27` to `0`. This also skips the sharpening pass.
- The profile slightly reduces bloom and turns off simulated chromatic aberration and vignetting. Surface roughness now affects diffuse light. Existing normal maps still supply the surface detail. No extra texture pack is required for these changes.
- The plugin requests the most detailed available model for eligible scenery within 28 m. Farther away, its distance for model selection is multiplied by 0.66. Characters keep their own detail rules. In `scripts/AC1RTX.ini` set `ForceMaxLod=0` to restore the earlier distance behaviour.

The second 1.3.0 pass used a fresh game copy with the same warm pipeline cache. The GPU also ran the recorder. These figures describe a short route and include normal run-to-run variation. Compare moving and stationary sections separately. The test does not establish a locked frame rate or a speed increase over 1.2.0.

### Renderer changes in 1.2.0

- Stable opaque objects can stay in Remix across frames. The plugin reuses material lookups and buffers and groups compatible animated surfaces by character. This reduces both CPU work and calls across the bridge.
- The profile uses LightBVH, fewer lighting samples, lower-cost volumetrics and a slower radiance cache update. The goal is to leave time for geometry updates and Ray Reconstruction in a 16.7 ms frame. Thin edges can shimmer, shadows can change and lighting may take longer to settle after a turn.
- The in-game NPC limit stayed at 105 and `MaxNPCLODLevel` at 5. Keep `AdvancedDynamicLighting=1`. Switching it off also removes normal maps and layered materials from many surfaces. The original Animus loading effect and HUD stay enabled.
- To troubleshoot, close the game and edit `scripts/AC1RTX.ini` in the RTX copy. Try `ReuseDistantPoses=0` for uneven motion beyond 16 metres. Try `CullHiddenSkinned=0` for missing character reflections or shadows. To isolate submission issues try `BatchSkinned=0` and `RetainedPlacements=0`. These changes can lower performance. The installer preserves edited files on removal.

### Optional CPU placement on Linux x86-64

Run this once from the unpacked Linux amd64 release directory **after entering a playable scene**. Use your regular desktop account. It requires Python 3 and `pgrep`. Skip it on other layouts or operating systems.

```sh
python3 tools/rtx-affinity.py "/path/to/your/RTX/copy"
```

The [helper](https://github.com/sephirothteo/AC1-Modern-Graphics-Overhaul/blob/v1.3.0/tools/rtx-affinity.py) targets only the current user's game and Remix processes with that working directory and four physical cores with sibling pairs 0/4, 1/5, 2/6 and 3/7. It samples active threads for 2.4 seconds, separates the busiest game worker, bridge and command stream, and requests higher priority where already permitted. A restart clears the changes. The installer leaves this step optional.

Reflex stays off. A normal exit can still log a message about device objects remaining at shutdown. Glass, transparency, the sky and transitions may differ from the original. Treat this as a preview. Use a separate save profile.

## Optional local textures

The RTX plugin can read compatible DDS textures from your own **uncompressed TexMod archive** named `scripts/mods/AC1_Natural.zip`. Only use files you have permission to use. The project includes no textures or game data. With the game closed, run the following from the extracted installer or source directory.

```sh
python3 tools/index-textures.py "/path/to/your/RTX/copy/scripts/mods/AC1_Natural.zip"
```

On Windows you can use `py -3` in place of `python3`. The tool writes a small `AC1_Natural.idx` next to the ZIP. Keep the pair together, regenerate the index if the archive changes and remove the index to stop using this feature. Only compatible DDS entries are indexed. How many get loaded depends on the location. The plugin does not import the separate game archives from texture mods.

## Resumen en español

RTX es una opción experimental para una **copia separada del juego y de la partida**. Requiere el paquete x86 de Remix Plus enlazado arriba, una RTX y una versión de Proton o Windows compatible. Comprueba el SHA-256, extrae el paquete completo junto al ejecutable DX9 y usa la opción **4**. Si la descarga de desarrollo ha caducado, usa el perfil Vulkan o ReShade.

Con el juego cerrado, configura la sección `[Graphics]` de `Assassin.ini` en el perfil de prueba como indica el paso 5. Deja `AdvancedDynamicLighting=1` para conservar el relieve y las capas de los materiales. Usa `PostFX=0`, `ShadowDistance=0` y `Multisampling=0`. En Linux aplica el lanzador solo a esa copia. El ajuste opcional de CPU del apartado anterior se ejecuta una vez dentro del juego y dura hasta que salgas. Solo se ha probado en un i7-6700K con la distribución de núcleos indicada.

En Masyaf, con las texturas locales, la RTX 3080 y el grabador activo, una pasada con la versión 1.1.0 dio 48,9 FPS. La versión 1.2.0 dio 58,4 y 59,1 FPS en la misma ruta de 58 segundos. Con otras tareas de CPU dio 55,6. La versión 1.3.0 dio 57,9 y 56,6 FPS en esta ruta y 52,1–55,9 FPS durante el movimiento. DLSS reconstruye 4K desde 720p. Se mide lo que entrega el juego al grabador, sin generación de cuadros. La captura a 60 FPS incluye imágenes repetidas. La tabla recoge todas las pruebas del paquete final en esa ruta.

La versión 1.3.0 añade `rtx-remix/colorgrade/AC1Daylight.conf`. Con el juego cerrado, puedes editar `rtx.conf`. Usa `rtx.tonemap.gradePreset = None` para quitar el ajuste de color, `rtx.upscalingMipBias = 0` si ves parpadeos en las texturas y `rtx.sharpening.sharpness = 0` para quitar el enfoque. En los objetos compatibles del escenario se solicita el modelo de mayor detalle hasta 28 m. Para volver a las distancias anteriores, cambia `ForceMaxLod=0` en `scripts/AC1RTX.ini`.

El muestreo reducido puede producir parpadeos y pérdida de detalle al girar. Si los personajes lejanos se mueven a saltos, prueba `ReuseDistantPoses=0`. Si faltan sombras o reflejos de personajes, prueba `CullHiddenSkinned=0`. Ambos ajustes están en `scripts/AC1RTX.ini` y pueden reducir los FPS. Sigue apareciendo un aviso de recursos gráficos al cerrar. La opción **6** retira los archivos sin modificar añadidos por el instalador. Conserva tus partidas y gestiona por separado el paquete de Remix Plus.
