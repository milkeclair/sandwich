#define COBJMACROS
#include <windows.h>
#include <mmdeviceapi.h>
#include <audioclient.h>

typedef struct {
    IAudioClient *client;
    IAudioCaptureClient *capture;
    BYTE pcm[9600];
    size_t count;
} Output;

void outputClose(void *device) {
    Output *o = device;
    if (o->capture) IAudioCaptureClient_Release(o->capture);
    if (o->client) {
        IAudioClient_Stop(o->client);
        IAudioClient_Release(o->client);
    }
    free(o);
    CoUninitialize();
}

void *outputOpen(void) {
    const GUID enumerator = {0xbcde0395,0xe52f,0x467c,{0x8e,0x3d,0xc4,0x57,0x92,0x91,0x69,0x2e}};
    const GUID devices = {0xa95664d2,0x9614,0x4f35,{0xa7,0x46,0xde,0x8d,0xb6,0x36,0x17,0xe6}};
    const GUID client = {0x1cb9ad4c,0xdbfa,0x4c32,{0xb1,0x78,0xc2,0xf5,0x68,0xa7,0x03,0xb2}};
    const GUID capture = {0xc8adbd64,0xe71e,0x48a0,{0xa4,0xde,0x18,0x5c,0x39,0x5c,0xd3,0x17}};
    if (FAILED(CoInitializeEx(NULL, COINIT_MULTITHREADED))) return NULL;
    Output *o = calloc(1,sizeof(Output));
    if (!o) { CoUninitialize(); return NULL; }
    IMMDeviceEnumerator *list = NULL;
    IMMDevice *device = NULL;
    WAVEFORMATEX format = {WAVE_FORMAT_PCM,1,48000,96000,2,16,0};
    DWORD flags = AUDCLNT_STREAMFLAGS_LOOPBACK | AUDCLNT_STREAMFLAGS_AUTOCONVERTPCM | AUDCLNT_STREAMFLAGS_SRC_DEFAULT_QUALITY;
    HRESULT result = CoCreateInstance(&enumerator,NULL,CLSCTX_ALL,&devices,(void**)&list);
    if (SUCCEEDED(result)) result = IMMDeviceEnumerator_GetDefaultAudioEndpoint(list,eRender,eConsole,&device);
    if (SUCCEEDED(result)) result = IMMDevice_Activate(device,&client,CLSCTX_ALL,NULL,(void**)&o->client);
    if (device) IMMDevice_Release(device);
    if (list) IMMDeviceEnumerator_Release(list);
    if (SUCCEEDED(result)) result = IAudioClient_Initialize(o->client,AUDCLNT_SHAREMODE_SHARED,flags,500000,0,&format,NULL);
    if (SUCCEEDED(result)) result = IAudioClient_GetService(o->client,&capture,(void**)&o->capture);
    if (SUCCEEDED(result)) result = IAudioClient_Start(o->client);
    if (FAILED(result)) { outputClose(o); return NULL; }
    return o;
}

int outputRead(void *device, void *out) {
    Output *o = device;
    while (o->count < 960) {
        BYTE *data;
        UINT32 frames;
        DWORD flags;
        HRESULT result = IAudioCaptureClient_GetBuffer(o->capture,&data,&frames,&flags,NULL,NULL);
        if (result == AUDCLNT_S_BUFFER_EMPTY) return 0;
        if (FAILED(result)) return -1;
        if (flags & AUDCLNT_BUFFERFLAGS_DATA_DISCONTINUITY) o->count=0;
        if (frames && frames <= (sizeof(o->pcm)-o->count)/2) {
            if (flags & AUDCLNT_BUFFERFLAGS_SILENT) memset(o->pcm+o->count,0,frames*2);
            else memcpy(o->pcm+o->count,data,frames*2);
            o->count+=frames*2;
        }
        if (FAILED(IAudioCaptureClient_ReleaseBuffer(o->capture,frames)) || !frames) return -1;
    }
    memcpy(out,o->pcm,960);
    o->count-=960;
    memmove(o->pcm,o->pcm+960,o->count);
    return 1;
}
