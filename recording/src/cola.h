/* SPDX-License-Identifier: GPL-2.0-or-later */
/* Adaptación de obs-vkcapture para el grabador dedicado. GPL-2.0-or-later.
 * Guarda seis superficies en la misma textura compartida de la GPU.
 * El productor publica un número de imagen tras enviar la copia. */
#pragma once
#include <stdlib.h>
#include <stdint.h>
#include <sys/mman.h>
#include <sys/stat.h>
#include <fcntl.h>
#include <stdatomic.h>
#include <unistd.h>
#include <time.h>
#define AC1_N 6
typedef struct {
    _Atomic uint64_t capturados, leidos, duplicados, saltos, inicio, ultimo, max_pausa;
} datos_ac1;
static datos_ac1 *ac1;
static inline uint64_t ns_ac1(void) {
    struct timespec t;
    clock_gettime(CLOCK_MONOTONIC, &t);
    return t.tv_sec*1000000000ull+t.tv_nsec;
}
static inline int iniciar_ac1(void) {
    if(ac1) return 1;
    const char *path=getenv("AC1_COLA");
    if(!path || !*path) return 0;
    int fd=open(path, O_RDWR|O_CLOEXEC|O_NOFOLLOW);
    if(fd<0) return 0;
    struct stat s;
    if(fstat(fd,&s) || !S_ISREG(s.st_mode) || s.st_uid!=getuid() || s.st_size<sizeof(datos_ac1)) {
        close(fd); return 0;
    }
    void *p=mmap(NULL,sizeof(datos_ac1),PROT_READ|PROT_WRITE,MAP_SHARED,fd,0);
    close(fd);
    if(p==MAP_FAILED) return 0;
    ac1=p; return 1;
}
static inline void publicar_ac1(void) {
    uint64_t t=ns_ac1(),last=ac1->ultimo;
    if(!last) ac1->inicio=t;
    else if(t>last && t-last>ac1->max_pausa) ac1->max_pausa=t-last;
    ac1->ultimo=t;
    ++ac1->capturados;
}
static inline unsigned leer_ac1(void) {
    static uint64_t ant=0;
    uint64_t n=ac1->capturados;
    if(!n) return 0;
    /* Reserva dos imágenes para absorber variaciones breves entre relojes. */
    uint64_t sig=ant+1;
    if(!ant || sig>n+1 || n>sig+AC1_N-2){
        sig=n>2?n-2:1;
        if(ant && sig>ant+1) ac1->saltos+=sig-ant-1;
    } else if(sig>=n) {
        sig=ant;
        ++ac1->duplicados;
    }
    ant=sig;
    ++ac1->leidos;
    return (sig-1)%AC1_N;
}
