#define COBJMACROS
#define INITGUID
#include <windows.h>
#include <mfapi.h>
#include <mferror.h>
#include <mftransform.h>
#include <wmcodecdsp.h>
#include <stdint.h>

typedef struct State {
    IMFTransform *encoder;
    int width, height;
    LONGLONG pts, duration;
    MFT_OUTPUT_STREAM_INFO info;
} State;

#define TRY(expr) do { if (FAILED(expr)) goto done; } while (0)

static HRESULT videoType(IMFMediaType *t, int w,int h,int fps,BOOL out) {
    TRY(IMFMediaType_SetGUID(t,&MF_MT_MAJOR_TYPE,&MFMediaType_Video));
    TRY(IMFMediaType_SetGUID(t,&MF_MT_SUBTYPE,out?&MFVideoFormat_H264:&MFVideoFormat_NV12));
    TRY(IMFMediaType_SetUINT64(t,&MF_MT_FRAME_SIZE,((UINT64)w<<32)|h));
    TRY(IMFMediaType_SetUINT64(t,&MF_MT_FRAME_RATE,((UINT64)fps<<32)|1));
    TRY(IMFMediaType_SetUINT64(t,&MF_MT_PIXEL_ASPECT_RATIO,(1ULL<<32)|1));
    TRY(IMFMediaType_SetUINT32(t,&MF_MT_INTERLACE_MODE,MFVideoInterlace_Progressive));
    if(out){
        TRY(IMFMediaType_SetUINT32(t,&MF_MT_AVG_BITRATE,6000000));
        TRY(IMFMediaType_SetUINT32(t,&MF_MT_MPEG2_PROFILE,66));
    } else {
        TRY(IMFMediaType_SetUINT32(t,&MF_MT_DEFAULT_STRIDE,w));
    }
    return S_OK;
done:
    return E_FAIL;
}
void closeVideo(State *s){
    if(s->encoder) IMFTransform_Release(s->encoder);
    MFShutdown();
    CoUninitialize();
    free(s);
}
State *openVideo(int w,int h,int fps){
    if(FAILED(CoInitializeEx(NULL,COINIT_MULTITHREADED))) return NULL;
    if(FAILED(MFStartup(MF_VERSION,MFSTARTUP_LITE))){CoUninitialize();return NULL;}
    State *s=calloc(1,sizeof(State));
    if(!s){MFShutdown();CoUninitialize();return NULL;}
    s->width=w; s->height=h; s->duration=10000000/fps;
    IMFMediaType *in=NULL,*out=NULL;
    IMFAttributes *attrs=NULL;
    BOOL ok=FALSE;
    TRY(CoCreateInstance(&CLSID_CMSH264EncoderMFT,NULL,CLSCTX_INPROC_SERVER,&IID_IMFTransform,(void**)&s->encoder));
    IMFTransform *m=s->encoder;
    TRY(IMFTransform_GetAttributes(m,&attrs));
    TRY(IMFAttributes_SetUINT32(attrs,&MF_LOW_LATENCY,TRUE));
    TRY(MFCreateMediaType(&out));
    TRY(videoType(out,w,h,fps,TRUE));
    TRY(IMFTransform_SetOutputType(m,0,out,0));
    TRY(MFCreateMediaType(&in));
    TRY(videoType(in,w,h,fps,FALSE));
    TRY(IMFTransform_SetInputType(m,0,in,0));
    TRY(IMFTransform_GetOutputStreamInfo(m,0,&s->info));
    TRY(IMFTransform_ProcessMessage(m,MFT_MESSAGE_NOTIFY_BEGIN_STREAMING,0));
    TRY(IMFTransform_ProcessMessage(m,MFT_MESSAGE_NOTIFY_START_OF_STREAM,0));
    ok=TRUE;
done:
    if(attrs) IMFAttributes_Release(attrs);
    if(in) IMFMediaType_Release(in);
    if(out) IMFMediaType_Release(out);
    if(!ok){closeVideo(s);return NULL;}
    return s;
}

static void nv12(State *s,BYTE *src,int stride,BYTE *dst){
    int w=s->width,h=s->height;
    BYTE *uv=dst+w*h;
    for(int y=0;y<h;y++){
        BYTE *p=src+(size_t)y*stride;
        for(int x=0;x<w;x++,p+=4){
            int r=p[0],g=p[1],b=p[2];
            *dst++=((66*r+129*g+25*b+128)>>8)+16;
            if(!(x&1)&&!(y&1)){
                *uv++=((-38*r-74*g+112*b+128)>>8)+128;
                *uv++=((112*r-94*g-18*b+128)>>8)+128;
            }
        }
    }
}
int submitFrame(State *s,uint8_t *pixels,int stride,uint8_t *data,int capacity){
    IMFSample *in=NULL;
    IMFMediaBuffer *buf=NULL,*output=NULL,*flat=NULL;
    MFT_OUTPUT_DATA_BUFFER result={0};
    DWORD flags=0, size=s->width*s->height*3/2, written=0;
    BYTE *p;
    int n=-1;
    TRY(MFCreateSample(&in));
    TRY(MFCreateMemoryBuffer(size,&buf));
    TRY(IMFMediaBuffer_Lock(buf,&p,NULL,NULL));
    nv12(s,pixels,stride,p);
    IMFMediaBuffer_Unlock(buf);
    TRY(IMFMediaBuffer_SetCurrentLength(buf,size));
    TRY(IMFSample_AddBuffer(in,buf));
    TRY(IMFSample_SetSampleTime(in,s->pts));
    TRY(IMFSample_SetSampleDuration(in,s->duration));
    s->pts+=s->duration;
    TRY(IMFTransform_ProcessInput(s->encoder,0,in,0));
    if(!(s->info.dwFlags&MFT_OUTPUT_STREAM_PROVIDES_SAMPLES)){
        TRY(MFCreateSample(&result.pSample));
        TRY(MFCreateMemoryBuffer(max(s->info.cbSize,(DWORD)capacity),&output));
        TRY(IMFSample_AddBuffer(result.pSample,output));
    }
    HRESULT hr=IMFTransform_ProcessOutput(s->encoder,0,1,&result,&flags);
    if(hr==MF_E_TRANSFORM_NEED_MORE_INPUT){n=0;goto done;}
    if(FAILED(hr)||!result.pSample)goto done;
    TRY(IMFSample_ConvertToContiguousBuffer(result.pSample,&flat));
    TRY(IMFMediaBuffer_Lock(flat,&p,NULL,&written));
    if(written<=(DWORD)capacity){memcpy(data,p,written);n=written;}
    IMFMediaBuffer_Unlock(flat);
done:
    if(flat) IMFMediaBuffer_Release(flat);
    if(result.pEvents) IMFCollection_Release(result.pEvents);
    if(result.pSample) IMFSample_Release(result.pSample);
    if(output) IMFMediaBuffer_Release(output);
    if(buf) IMFMediaBuffer_Release(buf);
    if(in) IMFSample_Release(in);
    return n;
}
