// Build with MinGW and run with an output path to regenerate the test fixture.
// The samples are synthetic and are never sent to an audio device.
#define COBJMACROS
#include <windows.h>
#include <mfapi.h>
#include <mfidl.h>
#include <mfreadwrite.h>
#include <mfobjects.h>
#include <stdio.h>

int wmain(int argc, wchar_t **argv) {
    if (argc != 2) return 2;
    HRESULT hr = CoInitializeEx(NULL, COINIT_MULTITHREADED);
    if (FAILED(hr)) return 3;
    hr = MFStartup(MF_VERSION, MFSTARTUP_FULL);
    if (FAILED(hr)) { CoUninitialize(); return 4; }
    IMFSinkWriter *writer = NULL;
    IMFMediaType *output = NULL, *input = NULL;
    DWORD stream = 0;
    hr = MFCreateSinkWriterFromURL(argv[1], NULL, NULL, &writer);
    if (SUCCEEDED(hr)) hr = MFCreateMediaType(&output);
    if (SUCCEEDED(hr)) hr = IMFMediaType_SetGUID(output, &MF_MT_MAJOR_TYPE, &MFMediaType_Audio);
    if (SUCCEEDED(hr)) hr = IMFMediaType_SetGUID(output, &MF_MT_SUBTYPE, &MFAudioFormat_AAC);
    if (SUCCEEDED(hr)) hr = IMFMediaType_SetUINT32(output, &MF_MT_AUDIO_NUM_CHANNELS, 2);
    if (SUCCEEDED(hr)) hr = IMFMediaType_SetUINT32(output, &MF_MT_AUDIO_SAMPLES_PER_SECOND, 44100);
    if (SUCCEEDED(hr)) hr = IMFMediaType_SetUINT32(output, &MF_MT_AUDIO_BITS_PER_SAMPLE, 16);
    if (SUCCEEDED(hr)) hr = IMFMediaType_SetUINT32(output, &MF_MT_AUDIO_AVG_BYTES_PER_SECOND, 16000);
    if (SUCCEEDED(hr)) hr = IMFSinkWriter_AddStream(writer, output, &stream);
    if (SUCCEEDED(hr)) hr = MFCreateMediaType(&input);
    if (SUCCEEDED(hr)) hr = IMFMediaType_SetGUID(input, &MF_MT_MAJOR_TYPE, &MFMediaType_Audio);
    if (SUCCEEDED(hr)) hr = IMFMediaType_SetGUID(input, &MF_MT_SUBTYPE, &MFAudioFormat_PCM);
    if (SUCCEEDED(hr)) hr = IMFMediaType_SetUINT32(input, &MF_MT_AUDIO_NUM_CHANNELS, 2);
    if (SUCCEEDED(hr)) hr = IMFMediaType_SetUINT32(input, &MF_MT_AUDIO_SAMPLES_PER_SECOND, 44100);
    if (SUCCEEDED(hr)) hr = IMFMediaType_SetUINT32(input, &MF_MT_AUDIO_BITS_PER_SAMPLE, 16);
    if (SUCCEEDED(hr)) hr = IMFMediaType_SetUINT32(input, &MF_MT_AUDIO_BLOCK_ALIGNMENT, 4);
    if (SUCCEEDED(hr)) hr = IMFMediaType_SetUINT32(input, &MF_MT_AUDIO_AVG_BYTES_PER_SECOND, 176400);
    if (SUCCEEDED(hr)) hr = IMFSinkWriter_SetInputMediaType(writer, stream, input, NULL);
    if (SUCCEEDED(hr)) hr = IMFSinkWriter_BeginWriting(writer);
    for (int frame = 0; SUCCEEDED(hr) && frame < 44100; ) {
        int count = 44100 - frame;
        if (count > 1024) count = 1024;
        IMFMediaBuffer *buffer = NULL;
        IMFSample *sample = NULL;
        BYTE *data = NULL;
        hr = MFCreateMemoryBuffer(count * 4, &buffer);
        if (SUCCEEDED(hr)) hr = IMFMediaBuffer_Lock(buffer, &data, NULL, NULL);
        if (SUCCEEDED(hr)) {
            short *pcm = (short *)data;
            for (int i = 0; i < count; ++i) {
                int period = frame + i < 22050 ? 100 : 40;
                short value = ((frame + i) % period < period/2) ? 2500 : -2500;
                pcm[2*i] = pcm[2*i+1] = value;
            }
            IMFMediaBuffer_Unlock(buffer);
            hr = IMFMediaBuffer_SetCurrentLength(buffer, count * 4);
        }
        if (SUCCEEDED(hr)) hr = MFCreateSample(&sample);
        if (SUCCEEDED(hr)) hr = IMFSample_AddBuffer(sample, buffer);
        if (SUCCEEDED(hr)) hr = IMFSample_SetSampleTime(sample, (LONGLONG)frame * 10000000 / 44100);
        if (SUCCEEDED(hr)) hr = IMFSample_SetSampleDuration(sample,
            (LONGLONG)(frame + count) * 10000000 / 44100 - (LONGLONG)frame * 10000000 / 44100);
        if (SUCCEEDED(hr)) hr = IMFSinkWriter_WriteSample(writer, stream, sample);
        if (sample) IMFSample_Release(sample);
        if (buffer) IMFMediaBuffer_Release(buffer);
        frame += count;
    }
    if (SUCCEEDED(hr)) hr = IMFSinkWriter_Finalize(writer);
    if (input) IMFMediaType_Release(input);
    if (output) IMFMediaType_Release(output);
    if (writer) IMFSinkWriter_Release(writer);
    MFShutdown(); CoUninitialize();
    if (FAILED(hr)) fprintf(stderr, "AAC fixture generation failed: %08lx\n", (unsigned long)hr);
    return FAILED(hr) ? 1 : 0;
}
