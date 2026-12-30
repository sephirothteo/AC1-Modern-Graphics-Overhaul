/* SPDX-License-Identifier: GPL-2.0-only */
/*
 * Grabador dedicado 4K. Solo abre la textura Vulkan del juego y el monitor de
 * su bus de audio. No crea una fuente de escritorio, de cámara ni de micrófono.
 * libobs y obs-vkcapture. Compilar con bin/compilar.
 */
#include <obs.h>
#include <obs-nix-platform.h>
#include <wayland-client.h>
#include <signal.h>
#include <unistd.h>
#include <string.h>
#include <stdio.h>
#include <stdlib.h>
#include <limits.h>
#include <time.h>
#include <errno.h>
#include <sys/statvfs.h>
#include <stdatomic.h>

static volatile sig_atomic_t saliendo;
static atomic_int terminado = 0, resultado = 0;
static void parar(int s) { (void)s; saliendo = 1; }
static void fin(void *unused, calldata_t *cd) {
    (void)unused;
    atomic_store(&resultado, (int)calldata_int(cd, "code"));
    atomic_store(&terminado, 1);
}
static double reloj(void) {
    struct timespec t;
    clock_gettime(CLOCK_MONOTONIC, &t);
    return t.tv_sec + t.tv_nsec / 1e9;
}
static void modulo(const char *nombre, const char *raiz) {
    char ruta[PATH_MAX], datos[PATH_MAX];
    if (raiz) {
        snprintf(ruta,sizeof ruta,"%s/usr/lib/obs-plugins/%s.so",raiz,nombre);
        snprintf(datos,sizeof datos,"%s/usr/share/obs/obs-plugins/%s",raiz,nombre);
    } else {
        snprintf(ruta,sizeof ruta,"/usr/lib/obs-modules/core/%s.so",nombre);
        snprintf(datos,sizeof datos,"/usr/share/obs/obs-modules/core/%s",nombre);
    }
    obs_module_t *m=NULL;
    if (obs_open_module(&m,ruta,datos)!=MODULE_SUCCESS || !obs_init_module(m)) {
        fprintf(stderr,"No se pudo iniciar %s\n",nombre); exit(3);
    }
}
static const char *opcion(const char *k, const char *def) {
    const char *v=getenv(k); return v && *v ? v:def;
}
static bool con_juego(obs_source_t *src, const char *exe) {
    calldata_t q={0};
    proc_handler_call(obs_source_get_proc_handler(src),"get_hooked",&q);
    const char *name=calldata_string(&q,"executable");
    bool ok=calldata_bool(&q,"hooked") && name && !strcmp(exe,name);
    calldata_free(&q);
    return ok && obs_source_get_width(src)==3840 && obs_source_get_height(src)==2160;
}
int main(int argc, char **argv) {
    if(argc!=5){fprintf(stderr,"Uso: grabar <carpeta plugin> <bus> <ruta.mkv> <ejecutable>\n");return 2;}
    setvbuf(stdout,NULL,_IOLBF,0);
    signal(SIGINT,parar); signal(SIGTERM,parar); signal(SIGPIPE,SIG_IGN);
    if(access(argv[3],F_OK)==0){fprintf(stderr,"Ya existe la toma\n");return 2;}
    struct wl_display *d=wl_display_connect(NULL);
    if (!d) {fprintf(stderr,"Falta la sesión Wayland\n");return 2;}
    obs_set_nix_platform(OBS_NIX_PLATFORM_WAYLAND);
    obs_set_nix_platform_display(d);
    if(!obs_startup("en-US",NULL,NULL))return 3;
    int ten=atoi(opcion("AC1_10BIT","1"));
    struct obs_audio_info ai={.samples_per_sec=48000,.speakers=SPEAKERS_STEREO};
    struct obs_video_info vi={.graphics_module="libobs-opengl",.fps_num=60,.fps_den=1,
        .base_width=3840,.base_height=2160,.output_width=3840,.output_height=2160,
        .output_format=ten?VIDEO_FORMAT_P010:VIDEO_FORMAT_NV12,.gpu_conversion=true,
        .colorspace=VIDEO_CS_709,.range=VIDEO_RANGE_PARTIAL,.scale_type=OBS_SCALE_DISABLE};
    if(!obs_reset_audio(&ai) || obs_reset_video(&vi)!=OBS_VIDEO_SUCCESS)return 4;
    modulo("obs-outputs",NULL);modulo("obs-ffmpeg",NULL);modulo("obs-libfdk",NULL);
    modulo("obs-nvenc",NULL);modulo("linux-pulseaudio",NULL);modulo("linux-vkcapture",argv[1]);
    obs_post_load_modules();
    obs_data_t *opt=obs_data_create();
    obs_data_set_bool(opt,"show_cursor",false);
    obs_data_set_string(opt,"window",argv[4]);
    obs_source_t *src=obs_source_create("vkcapture-source","AC1",opt,NULL);
    obs_data_release(opt);
    if(!src || !obs_source_get_output_flags(src))return 5;
    opt=obs_data_create();
    char bus[256];snprintf(bus,sizeof bus,"%s.monitor",argv[2]);
    obs_data_set_string(opt,"device_id",bus);
    obs_source_t *sound=obs_source_create("pulse_output_capture","Audio AC1",opt,NULL);
    obs_data_release(opt);
    if(!sound || !obs_source_get_output_flags(sound))return 6;
    /* La textura publicada llega al mezclador dos fotogramas más tarde. */
    obs_source_set_sync_offset(sound,33333333);
    obs_set_output_source(0,src);obs_set_output_source(1,sound);
    opt=obs_data_create();
    obs_data_set_string(opt,"rate_control","CQP");
    obs_data_set_int(opt,"cqp",atoi(opcion("AC1_QP","22")));
    obs_data_set_string(opt,"preset",opcion("AC1_PRESET","p4"));
    obs_data_set_string(opt,"tune","hq");
    obs_data_set_string(opt,"profile",ten?"main10":"main");
    obs_data_set_string(opt,"multipass","disabled");
    obs_data_set_bool(opt,"lookahead",false);
    obs_data_set_bool(opt,"adaptive_quantization",true);
    obs_data_set_int(opt,"keyint_sec",2);
    obs_data_set_int(opt,"bf",2);
    obs_encoder_t *video=obs_video_encoder_create("obs_nvenc_hevc_tex","AC1 NVENC",opt,NULL);
    obs_data_release(opt);
    opt=obs_data_create();obs_data_set_int(opt,"bitrate",320);
    obs_encoder_t *audio=obs_audio_encoder_create("libfdk_aac","AC1 AAC",opt,0,NULL);
    obs_data_release(opt);
    if(!video||!audio)return 7;
    obs_encoder_set_video(video,obs_get_video());obs_encoder_set_audio(audio,obs_get_audio());
    opt=obs_data_create();obs_data_set_string(opt,"path",argv[3]);
    obs_output_t *out=obs_output_create("ffmpeg_muxer","AC1 MKV",opt,NULL);
    obs_data_release(opt);
    if(!out)return 8;
    obs_output_set_video_encoder(out,video);obs_output_set_audio_encoder(out,audio,0);
    signal_handler_connect(obs_output_get_signal_handler(out),"stop",fin,NULL);
    puts("AC1_LISTO");
    double t0=reloj(),espera=atof(opcion("AC1_ESPERA","180"));
    int rc=0;uint32_t prev=0;
    while(!saliendo && reloj()-t0<espera){
        unsigned w=obs_source_get_width(src),h=obs_source_get_height(src);
        if(w!=prev){
            prev=w; calldata_t q={0};
            proc_handler_call(obs_source_get_proc_handler(src),"get_hooked",&q);
            printf("AC1_FUENTE %s %ux%u\n",calldata_string(&q,"executable"),w,h);
            calldata_free(&q);
        }
        if(con_juego(src,argv[4]))break;
        usleep(100000);
    }
    if(saliendo || !con_juego(src,argv[4])){
        fprintf(stderr,"Sin señal 3840 × 2160 del juego. No se grabó el escritorio.\n");rc=9;goto cerrar;
    }
    if(!obs_output_start(out)){
        fprintf(stderr,"No se pudo grabar: %s\n",obs_output_get_last_error(out));rc=10;goto cerrar;
    }
    uint32_t total=obs_get_total_frames(),lag=obs_get_lagged_frames();
    t0=reloj();double sig=t0+5,ultimo=t0,limite=atof(opcion("AC1_DURACION","0"));
    printf("AC1_GRABANDO %s\n",argv[3]);
    while(!saliendo && !atomic_load(&terminado)){
        double t=reloj();
        if(limite>0 && t-t0>=limite)break;
        if(con_juego(src,argv[4]))ultimo=t;
        if(t-ultimo>2.0){puts("AC1_SIN_SENAL");break;}
        if(t>=sig){
            sig=t+5;struct statvfs fs;
            printf("AC1_STATS %.2f fps=%.3f frames=%d lag=%u omitidos=%u\n",t-t0,obs_get_active_fps(),
                   obs_output_get_total_frames(out), obs_get_lagged_frames()-lag, video_output_get_skipped_frames(obs_get_video()));
            if(!statvfs(argv[3],&fs) && (double)fs.f_bavail*fs.f_frsize<5e9){
                fprintf(stderr,"Menos de 5 GB libres. Cerrando archivo.\n");rc=11;break;
            }
        }
        usleep(100000);
    }
    if(!atomic_load(&terminado))obs_output_stop(out);
    for(int i=0;i<200 && !atomic_load(&terminado);i++)usleep(50000);
    if(!atomic_load(&terminado)){obs_output_force_stop(out);rc=12;}
    if(atomic_load(&resultado)!=0)rc=13;
    printf("AC1_FIN segundos=%.3f render=%u retrasos=%u video=%d omitidos=%u resultado=%d\n",
           reloj()-t0,obs_get_total_frames()-total,obs_get_lagged_frames()-lag,
           obs_output_get_total_frames(out),video_output_get_skipped_frames(obs_get_video()),rc);
cerrar:
    obs_output_release(out);obs_encoder_release(audio);obs_encoder_release(video);
    obs_set_output_source(0,NULL);obs_set_output_source(1,NULL);
    obs_source_release(src);obs_source_release(sound);obs_shutdown();wl_display_disconnect(d);
    return rc;
}
