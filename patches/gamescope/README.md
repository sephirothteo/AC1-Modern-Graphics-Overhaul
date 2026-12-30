# Gamescope · Guía de comprobación local

Esta prueba opcional en Linux funciona con `vkcube`. No requiere una copia del juego, Steam ni RTX Remix. No instala Gamescope en el sistema. El parche se distribuye con la [licencia del proyecto](LICENSE). Los scripts de comprobación usan la [licencia de AC1 Modern Graphics Overhaul](../../LICENSE).

## 1. Comprobar el resultado por tu cuenta

Desde la raíz del repositorio AC1 Modern Graphics Overhaul, con las [dependencias de compilación de Gamescope](https://github.com/ValveSoftware/gamescope#building), Python 3, Git, Ninja y un `vkcube` que admita `--wsi xcb`, `--wsi wayland` y `--c`. En Arch y derivados, el script puede extraer temporalmente cabeceras y Catch2 usando las sumas del catálogo local de pacman. Si falta Meson se instala en un entorno temporal de Python. Necesitas conexión, una sesión gráfica con Vulkan y espacio para compilar.

```bash
registros="$HOME/gamescope-$(date +%Y%m%d-%H%M%S)"
JOBS=2 bash patches/gamescope/check.sh "$registros"
cat "$registros/environment.txt"
cat "$registros/"*-version.log
cat "$registros/results.tsv"
```

El directorio de registros debe ser nuevo. El script compila la [revisión base](https://github.com/ValveSoftware/gamescope/commit/7b1e43e0d713808195b561b1544a9c37ad6ad2a0), ejecuta sus pruebas, aplica [el cambio](exit.patch) y repite la compilación y las pruebas. Luego compara ambos binarios. Al salir elimina el árbol temporal. Los comandos completos están en la primera línea de cada registro de ejecución.

### Cómo interpretar los datos

| Campo | Qué mirar |
| --- | --- |
| `build` | `original` es la revisión limpia y `candidate` incorpora el parche |
| `wsi` | Interfaz que usa el cliente vkcube. El backend de Gamescope es `headless` en los dos casos |
| `cube`, `child_shutdown` | El cliente detectó la GPU o el modo de presentación y Gamescope registró la salida de su proceso hijo |
| `exit` | Código del proceso de Gamescope visto desde Python. `0` indica salida normal y `-11` indica SIGSEGV en Linux |

Medición de referencia en una GeForce RTX 3080 con el controlador 620.85.02 y GCC 16.2.1. Ambos binarios pasaron 860 comprobaciones en 114 casos.

| Versión | Cliente | Fotogramas solicitados | Salidas observadas |
| --- | --- | --- | --- |
| Original | XCB | 12, 74, 175 | 3 × `-11` |
| Con cambio | XCB | 12, 74, 175, dos rondas | 6 × `0` |
| Con cambio | Wayland | 23, 271 | 2 × `0` |
| Con cambio | XCB | 840 | 1 × `0` |

La comparación directa corresponde a las tres duraciones comunes en XCB. Otras GPU, versiones del controlador o backends pueden dar resultados distintos. El script puede terminar con éxito aunque la versión original ya funcione en tu equipo. Contrasta los datos de las dos versiones.

## 2. Revisar el cambio

- En `src/rendervulkan.cpp`, sigue el hilo que compila las tuberías gráficas. Comprueba en qué momento atiende la petición de parada y cuándo ha terminado realmente el hilo.
- En el mismo archivo, revisa el orden de la espera de la GPU, la liberación de los búferes de comandos reutilizables y la salida gráfica.
- En `src/rendervulkan.hpp` está la declaración del método de cierre. En `src/steamcompmgr.cpp` comprueba en qué momento se llama respecto a la retirada del backend.
