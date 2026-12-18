#ifndef CAOLIS_MF_DECODER_H
#define CAOLIS_MF_DECODER_H

#include <stdint.h>

typedef struct caolis_mf_reader caolis_mf_reader;
int32_t caolis_mf_open(const uint16_t *path, caolis_mf_reader **reader,
                       uint32_t *rate, uint32_t *channels, int64_t *duration);
int32_t caolis_mf_read(caolis_mf_reader *reader, uint8_t *dst,
                       uint32_t capacity, uint32_t *written);
int32_t caolis_mf_seek(caolis_mf_reader *reader, int64_t ticks);
void caolis_mf_close(caolis_mf_reader *reader);

#endif
