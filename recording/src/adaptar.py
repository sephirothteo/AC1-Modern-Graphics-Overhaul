# SPDX-License-Identifier: GPL-2.0-only
"""Añade la cola de fotogramas a obs-vkcapture v1.5.6 para este equipo."""
from pathlib import Path
import sys,shutil
base=Path(sys.argv[1])/'src'
shutil.copyfile(Path(__file__).with_name('cola.h'),base/'cola.h')
def editar(f,pares):
 p=base/f; t=p.read_text()
 for a,b in pares:
  assert t.count(a)==1,(f,a)
  t=t.replace(a,b)
 p.write_text(t)
socket=('/com/obsproject/vkcapture','/com/obsproject/ac1-2160p60-v1')
incl=('#include "capture.h"','#include "capture.h"\n#include "cola.h"')
editar('capture.c',[socket])
editar('vklayer.c',[incl,
 ('img_info.extent.height = swap->image_extent.height;', 'img_info.extent.height = swap->image_extent.height * AC1_N;'),
 ('capture_init_shtex(swap->image_extent.width, swap->image_extent.height,','capture_init_shtex(swap->image_extent.width, swap->image_extent.height * AC1_N,'),
 ('if (!vk_shtex_init_vulkan_tex(data, swap)) {','if (swap->image_extent.width!=3840 || swap->image_extent.height!=2160 || !iniciar_ac1()) return false;\n    if (!vk_shtex_init_vulkan_tex(data, swap)) {'),
 ('if (swap->format != swap->export_format) {','const uint32_t base_y=(ac1->capturados % AC1_N) * swap->image_extent.height;\n    if (swap->format != swap->export_format) {'),
 ('blt.dstOffsets[0].y = 0;', 'blt.dstOffsets[0].y = base_y;'),
 ('blt.dstOffsets[1].y = swap->image_extent.height;', 'blt.dstOffsets[1].y = base_y + swap->image_extent.height;'),
 ('cpy.dstOffset.y = 0;', 'cpy.dstOffset.y = base_y;'),
 ('if (res == VK_SUCCESS)\n        frame_data->cmd_buffer_busy = true;', 'if (res == VK_SUCCESS) {\n        frame_data->cmd_buffer_busy = true; publicar_ac1();\n    }')])
editar('vkcapture.c',[socket,incl,
 ('return ctx->tdata.height;', 'return ctx->tdata.height / AC1_N;'),
 ('gs_draw_sprite(ctx->texture, ctx->tdata.flip ? GS_FLIP_V : 0, 0, 0);', '''if (iniciar_ac1() && ctx->tdata.height == AC1_N * 2160 && ac1->capturados > 0) {
            unsigned off=leer_ac1()*2160;
            gs_draw_sprite_subregion(ctx->texture, 0, 0, off, 3840, 2160);
        }''')])

# Vulkan B8G8R8A8_UNORM de AC1 contiene RGB ya codificado. El muestreo sRGB
# de esta textura DMA-BUF no invierte la curva en la ruta NVIDIA/EGL.
# Mantener los valores SDR al pasar la imagen opaca al lienzo sRGB de OBS.
editar('vkcapture.c', [
 ('bool linear_sample = !gs_get_linear_srgb();', '''bool linear_sample = !gs_get_linear_srgb();
    if (source_space == GS_CS_SRGB && !ctx->allow_transparency) {
        linear_sample = false;
    }''')])
