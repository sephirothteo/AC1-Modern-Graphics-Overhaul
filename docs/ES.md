# Assassin's Creed 1 – Modern Graphics Overhaul

**[Descargar la versión 1.3.0](https://github.com/sephirothteo/AC1-Modern-Graphics-Overhaul/releases/tag/v1.3.0)** · [Nexus Mods · Edición ReShade](https://www.nexusmods.com/assassinscreed/mods/242) · [Comparativa y mediciones](../README.md) · [Guía manual](Manual.txt)

El mod mejora la iluminación de *Assassin's Creed Director's Cut* para PC. En los escalones y las juntas de la piedra verás sombras de contacto. Cerca de una pared, la ropa recoge parte del color de la superficie. La curva de luz recupera detalle en las sombras, mantiene los blancos y separa el fondo con una ligera neblina. Todo se calcula a partir de la imagen y la profundidad visibles. Funciona con las texturas originales.

## Novedades de la versión 1.3

El [perfil RTX experimental](RTX.md) activa el filtrado anisotrópico 16× y conserva más detalle en los edificios cercanos. El nuevo ajuste de luz da un tono algo más cálido a la piedra al sol. Reduce el resplandor, quita el viñeteado y la aberración cromática y aplica un enfoque suave tras la reconstrucción con DLSS. Mantén `AdvancedDynamicLighting=1` y `PostFX=0` en la copia de RTX. [Consulta las pruebas y los ajustes](RTX.md#what-to-expect).

Compara la biblioteca en 4K con [RTX 1.2](https://github.com/sephirothteo/AC1-Modern-Graphics-Overhaul/releases/download/v1.3.0/RTX-1.2-Library.jpg) y [RTX 1.3](https://github.com/sephirothteo/AC1-Modern-Graphics-Overhaul/releases/download/v1.3.0/RTX-1.3-Library.jpg). Las dos capturas usan las mismas texturas locales opcionales.

**Para actualizar RTX desde 1.2.0 o 1.1.0**, guarda tus ajustes. Usa la opción **6** del instalador que usaste antes ([1.2.0](https://github.com/sephirothteo/AC1-Modern-Graphics-Overhaul/releases/tag/v1.2.0) o [1.1.0](https://github.com/sephirothteo/AC1-Modern-Graphics-Overhaul/releases/tag/v1.1.0)). Revisa los archivos conservados y aparta los que entren en conflicto. Elige la opción **4** en 1.3.0. La instalación sin conexión usa el archivo de AC1RTX de la versión 1.2.0. Los demás perfiles siguen iguales. El ZIP manual de ReShade en GitHub y Nexus Mods sigue en 1.1.0.

## Cambios del shader en la versión 1.1

La orientación de la superficie influye en la luz ambiental. Fíjate en la diferencia entre el suelo y la parte inferior de un arco. El efecto calcula el contraste a dos escalas según la profundidad y limita el realce de detalle en los tonos muy oscuros y muy claros. En Linux, si las líneas finas parpadean en movimiento, prueba `d3d9.samplerLodBias = 0` en `dxvk.conf` con el juego cerrado. Al desinstalar se conservará el archivo editado.

**Para actualizar desde 1.0.0**, guarda tus ajustes. En la edición manual basta con sustituir `AC1ModernGraphics.fx` y recargar los efectos. Si usaste el instalador, abre [la versión anterior](https://github.com/sephirothteo/AC1-Modern-Graphics-Overhaul/releases/tag/v1.0.0), selecciona **6**, revisa los archivos que se hayan conservado e instala 1.3.0. Respeta las configuraciones de otros mods.

## Qué archivo descargar

Usa el final del nombre para elegir entre los archivos de la versión.

| Tu equipo | Archivo | Opción |
| --- | --- | --- |
| PC Windows de 64 bits, juego limpio de Steam | `windows-amd64.zip` | **1** para ReShade y DX9 |
| Linux x86-64, Vulkan 1.3, X11 o XWayland y Proton WoW64 | `linux-amd64.zip` | **2** para Vulkan, SMAA y MSAA 4× |
| ReShade instalado, ejecutable DX9 distinto o un entorno Wine compatible | `ReShade.zip` | [Instalación manual](Manual.txt) con dos archivos |
| Copia de pruebas en un PC con RTX | Instalador de Windows o Linux | **4** después de [preparar RTX Remix](RTX.md) |

También hay instaladores de archivos para Windows de 32 bits (`386`), Windows y Linux ARM64 y macOS Intel y Apple Silicon (`darwin`). Necesitas poder arrancar el juego de PC en DX9 por tu cuenta. En macOS, ARM y versiones del juego sin probar, empieza con la edición manual. Las pruebas de juego se realizaron bajo Proton. El instalador Windows x64 se probó bajo Proton y los demás sistemas requieren validación en equipos reales.

## Cómo instalar

1. Arranca el juego sin modificaciones al menos una vez, configura tu resolución y ciérralo. Guarda una copia de tu partida y de tus ajustes personalizados. En Steam abre **Administrar → Ver archivos locales** para localizar la carpeta de `AssassinsCreed_Dx9.exe`.
2. Descomprime el ZIP en una carpeta aparte y abre `ac1-graphics.exe` en Windows o `./ac1-graphics` desde un terminal en Linux. Revisa la ruta detectada, elige el perfil y comprueba la lista antes de confirmar. Las descargas de los perfiles completos se verifican con SHA-256. El instalador conserva archivos previos y se detiene si encuentra uno distinto en la misma ruta.
3. En Linux copia en las opciones de lanzamiento de este juego la línea exacta que muestra la herramienta. El perfil ReShade en Wine o Proton necesita el compilador nativo `d3dcompiler_47` de 32 bits instalado en el prefijo del juego.
4. Abre **AssassinsCreed_Dx9.exe**. Elige la frecuencia de 60 Hz cuando esté disponible. Desactiva la sincronización vertical si usas el limitador de 60 FPS.
5. Con **ReShade**, desactiva el multimuestreo y reinicia. Pulsa **Bloq Despl** para comparar y **Inicio** para abrir los ajustes. En [Manual.txt](Manual.txt) puedes comprobar que la profundidad corresponde a la escena.
6. Con **Vulkan**, activa MSAA 4×. Si el menú oculta la opción, cierra el juego y usa `Multisampling=2` en la sección `[Graphics]` de tu `Assassin.ini` tras hacer una copia. Revisa el valor si cambias la resolución. **Inicio** activa y desactiva los efectos. Para comprobar la profundidad, antepón `VKBASALT_LOG_LEVEL=debug` a la orden de lanzamiento y busca `AC1 scene depth` con tu resolución y `samples=4` en la salida.

Los dos perfiles completos de renderizado clásico amplían la distancia de detalle y el tamaño de las sombras a 4096. Se omiten los vídeos de arranque. Puedes recuperarlos con `SkipIntroVideos=0` en `scripts/EaglePatchAC1.ini`. Si tienes otro mod que usa `d3d9.dll`, mantenlo en una instalación separada.

## Verificar, instalar sin conexión y retirar

```bash
./ac1-graphics -game "/ruta/Assassins Creed" -profile vulkan -dry-run
./ac1-graphics -game "/ruta/Assassins Creed" -profile vulkan -offline "/ruta/descargas"
./ac1-graphics -game "/ruta/Assassins Creed" -verify
./ac1-graphics -game "/ruta/Assassins Creed" -uninstall
```

En Windows sustituye `./ac1-graphics` por `.\ac1-graphics.exe` y utiliza `-profile reshade`. Con `-dry-run` puedes comprobar nombres, enlaces y sumas sin descargar ni escribir. El [inventario de componentes](Components.md) detalla los archivos. La opción **3** o `-profile shader` instala solo el efecto, el preset y la licencia para una copia existente de ReShade.

Para desinstalar, cierra el juego y usa la opción **6** de la misma versión. Restaura las opciones de Steam en Linux. Solo se retiran los archivos añadidos por el programa que conserven el contenido original. Revisa los archivos compartidos o modificados que indique la herramienta. Conserva `AC1ModernGraphics/install.json` hasta desinstalar. Si instalaste el ZIP manual, sigue los pasos de retirada de [Manual.txt](Manual.txt).

## Rendimiento y límites

En un i7-6700K y una RTX 3080 con Proton se grabó la salida de 3840 × 2160 con NVENC. En ReShade con las texturas originales se midieron 60,00 FPS durante 58 segundos entre la biblioteca y el patio. En Vulkan con un paquete de texturas local se midieron 60,00 FPS en 100 segundos de juego, con movimiento entre la biblioteca y el jardín. La [tabla de resultados](../README.md#what-was-measured) detalla las condiciones. No se usó generación de fotogramas. El resultado depende del equipo, la zona y las tareas en segundo plano. Los menús, las zonas con niebla y los bordes de la pantalla pueden mostrar artefactos. Prueba `AC1_STEPS=4` para reducir el coste del efecto. El valor predeterminado es 8.

La [opción RTX 1.3.0](RTX.md#what-to-expect) usa DLSS para reconstruir 4K desde 1280 × 720. En recorridos de 58 segundos con grabación, texturas locales y el ajuste opcional de CPU dio 57,9 y 56,6 FPS de media. El tramo en movimiento quedó en 52,1–55,9 FPS. La captura a 60 FPS incluye imágenes repetidas.

## Grabación en Linux

El [grabador opcional para Linux](https://github.com/sephirothteo/AC1-Modern-Graphics-Overhaul/tree/v1.3.0/recording) usa libobs y NVENC en el perfil Vulkan. Requiere Wayland, el juego a 3840 × 2160 y el entorno de OBS indicado en la guía. Se distribuye por separado con licencia GPL. La ruta de salida se elige con la variable `AC1_RECORDINGS_DIR`.

Proyecto independiente de la comunidad. El código y los textos se han generado con OpenAI Codex. [Licencia MIT](../LICENSE) para las aportaciones originales. El juego, las capturas, los recursos de terceros y sus licencias son independientes.
