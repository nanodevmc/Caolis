#define COBJMACROS
#include <windows.h>
#include <mfapi.h>
#include <mferror.h>
#include <mfidl.h>
#include <mfobjects.h>
#include <mfreadwrite.h>
#include <propidl.h>
#include <stdlib.h>
#include <string.h>
#include "mf_decoder_windows.h"

// All calls for a reader run on the same COM-initialized OS thread.
struct caolis_mf_reader {
    IMFSourceReader *source;
    IMFMediaBuffer *buffer;
    BYTE *data;
    DWORD length, offset;
    UINT32 rate, channels;
    LONGLONG seek_ticks;
    int seeking, ended;
};

static void release_buffer(caolis_mf_reader *r) {
    if (r->buffer) {
        IMFMediaBuffer_Unlock(r->buffer);
        IMFMediaBuffer_Release(r->buffer);
    }
    r->buffer = NULL;
    r->data = NULL;
    r->length = r->offset = 0;
}

static HRESULT set_pcm(IMFSourceReader *source, int stereo) {
    IMFMediaType *type = NULL;
    HRESULT hr = MFCreateMediaType(&type);
    if (SUCCEEDED(hr)) hr = IMFMediaType_SetGUID(type, &MF_MT_MAJOR_TYPE, &MFMediaType_Audio);
    if (SUCCEEDED(hr)) hr = IMFMediaType_SetGUID(type, &MF_MT_SUBTYPE, &MFAudioFormat_PCM);
    if (SUCCEEDED(hr)) hr = IMFMediaType_SetUINT32(type, &MF_MT_AUDIO_BITS_PER_SAMPLE, 16);
    if (SUCCEEDED(hr) && stereo) hr = IMFMediaType_SetUINT32(type, &MF_MT_AUDIO_NUM_CHANNELS, 2);
    if (SUCCEEDED(hr)) hr = IMFSourceReader_SetCurrentMediaType(
        source, MF_SOURCE_READER_FIRST_AUDIO_STREAM, NULL, type);
    if (type) IMFMediaType_Release(type);
    return hr;
}

int32_t caolis_mf_open(const uint16_t *path, caolis_mf_reader **out,
                       uint32_t *rate, uint32_t *channels, int64_t *duration) {
    HRESULT hr = CoInitializeEx(NULL, COINIT_MULTITHREADED);
    if (FAILED(hr)) return hr;
    hr = MFStartup(MF_VERSION, MFSTARTUP_FULL);
    if (FAILED(hr)) { CoUninitialize(); return hr; }
    caolis_mf_reader *r = calloc(1, sizeof(*r));
    if (!r) { MFShutdown(); CoUninitialize(); return E_OUTOFMEMORY; }
    IMFMediaType *type = NULL;
    hr = MFCreateSourceReaderFromURL((const WCHAR *)path, NULL, &r->source);
    if (SUCCEEDED(hr)) hr = IMFSourceReader_SetStreamSelection(r->source, MF_SOURCE_READER_ALL_STREAMS, FALSE);
    if (SUCCEEDED(hr)) hr = IMFSourceReader_SetStreamSelection(r->source, MF_SOURCE_READER_FIRST_AUDIO_STREAM, TRUE);
    if (SUCCEEDED(hr)) {
        hr = set_pcm(r->source, 1);
        if (FAILED(hr)) hr = set_pcm(r->source, 0);
    }
    UINT32 bits = 0;
    if (SUCCEEDED(hr)) hr = IMFSourceReader_GetCurrentMediaType(r->source, MF_SOURCE_READER_FIRST_AUDIO_STREAM, &type);
    if (SUCCEEDED(hr)) hr = IMFMediaType_GetUINT32(type, &MF_MT_AUDIO_SAMPLES_PER_SECOND, &r->rate);
    if (SUCCEEDED(hr)) hr = IMFMediaType_GetUINT32(type, &MF_MT_AUDIO_NUM_CHANNELS, &r->channels);
    if (SUCCEEDED(hr)) hr = IMFMediaType_GetUINT32(type, &MF_MT_AUDIO_BITS_PER_SAMPLE, &bits);
    if (type) IMFMediaType_Release(type);
    if (SUCCEEDED(hr) && (bits != 16 || r->rate < 8000 || r->rate > 384000 ||
                           r->channels < 1 || r->channels > 8)) hr = MF_E_INVALIDMEDIATYPE;
    PROPVARIANT value;
    PropVariantInit(&value);
    if (SUCCEEDED(hr)) {
        hr = IMFSourceReader_GetPresentationAttribute(r->source, MF_SOURCE_READER_MEDIASOURCE,
                                                       &MF_PD_DURATION, &value);
        if (SUCCEEDED(hr)) {
            if (value.vt == VT_UI8) *duration = (int64_t)value.uhVal.QuadPart;
            else if (value.vt == VT_I8) *duration = value.hVal.QuadPart;
            else hr = MF_E_INVALIDMEDIATYPE;
            if (*duration <= 0) hr = MF_E_INVALIDMEDIATYPE;
        }
    }
    PropVariantClear(&value);
    if (FAILED(hr)) {
        if (r->source) IMFSourceReader_Release(r->source);
        free(r); MFShutdown(); CoUninitialize();
        return hr;
    }
    *rate = r->rate; *channels = r->channels; *out = r;
    return S_OK;
}

int32_t caolis_mf_read(caolis_mf_reader *r, uint8_t *dst,
                       uint32_t capacity, uint32_t *written) {
    *written = 0;
    DWORD block = r->channels * 2;
    capacity -= capacity % block;
    unsigned empty_samples = 0;
    while (!r->buffer && !r->ended) {
        DWORD flags = 0, stream = 0;
        LONGLONG timestamp = 0;
        IMFSample *sample = NULL;
        HRESULT hr = IMFSourceReader_ReadSample(r->source, MF_SOURCE_READER_FIRST_AUDIO_STREAM,
                                                 0, &stream, &flags, &timestamp, &sample);
        if (FAILED(hr)) return hr;
        if (flags & (MF_SOURCE_READERF_ERROR | MF_SOURCE_READERF_CURRENTMEDIATYPECHANGED)) {
            if (sample) IMFSample_Release(sample);
            return MF_E_INVALIDMEDIATYPE;
        }
        if (flags & MF_SOURCE_READERF_ENDOFSTREAM) r->ended = 1;
        if (!sample) {
            if (++empty_samples > 128) return E_UNEXPECTED;
            continue;
        }
        hr = IMFSample_ConvertToContiguousBuffer(sample, &r->buffer);
        IMFSample_Release(sample);
        if (FAILED(hr)) return hr;
        hr = IMFMediaBuffer_Lock(r->buffer, &r->data, NULL, &r->length);
        if (FAILED(hr)) { IMFMediaBuffer_Release(r->buffer); r->buffer = NULL; return hr; }
        if (r->length % block) { release_buffer(r); return MF_E_INVALIDMEDIATYPE; }
        if (!r->length) {
            release_buffer(r);
            if (++empty_samples > 128) return E_UNEXPECTED;
            continue;
        }
        if (r->seeking) {
            LONGLONG delta = r->seek_ticks - timestamp;
            if (delta > 0) {
                uint64_t frames = (uint64_t)delta * r->rate / 10000000;
                uint64_t bytes = frames * block;
                if (bytes >= r->length) { release_buffer(r); continue; }
                r->offset = (DWORD)bytes;
            }
            r->seeking = 0;
        }
        if (r->offset == r->length) release_buffer(r);
    }
    if (!r->buffer) return S_OK;
    DWORD n = r->length - r->offset;
    if (n > capacity) n = capacity;
    memcpy(dst, r->data + r->offset, n);
    r->offset += n; *written = n;
    if (r->offset == r->length) release_buffer(r);
    return S_OK;
}

int32_t caolis_mf_seek(caolis_mf_reader *r, int64_t ticks) {
    PROPVARIANT position;
    PropVariantInit(&position);
    position.vt = VT_I8;
    position.hVal.QuadPart = ticks;
    HRESULT hr = IMFSourceReader_SetCurrentPosition(r->source, &GUID_NULL, &position);
    if (SUCCEEDED(hr)) {
        release_buffer(r);
        r->ended = 0; r->seeking = 1; r->seek_ticks = ticks;
    }
    return hr;
}

void caolis_mf_close(caolis_mf_reader *r) {
    if (!r) return;
    release_buffer(r);
    if (r->source) IMFSourceReader_Release(r->source);
    free(r);
    MFShutdown();
    CoUninitialize();
}
