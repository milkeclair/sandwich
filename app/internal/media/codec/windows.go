//go:build windows && cgo

package codec

/*
#cgo LDFLAGS: -lole32 -lwindowscodecs
#define COBJMACROS
#include <windows.h>
#include <wincodec.h>
#include <stdlib.h>

static BYTE *compressFrame(BYTE *pixels, int w, int h, int stride, int *size) {
    HRESULT init = CoInitializeEx(NULL, COINIT_MULTITHREADED);
    if (FAILED(init) && init != RPC_E_CHANGED_MODE) return NULL;
    IWICImagingFactory *factory = NULL;
    IWICBitmapEncoder *encoder = NULL;
    IWICBitmapFrameEncode *frame = NULL;
    IPropertyBag2 *props = NULL;
    IStream *stream = NULL;
    BYTE *data = NULL, *row = NULL;
    GUID format = GUID_WICPixelFormat24bppBGR;
    PROPBAG2 opt = {0};
    VARIANT quality = {0};
    opt.pstrName = L"ImageQuality";
    quality.vt = VT_R4;
    quality.fltVal = 0.72f;
    LARGE_INTEGER start = {0};
    ULARGE_INTEGER length;
    ULONG read = 0;
    if (FAILED(CoCreateInstance(&CLSID_WICImagingFactory,NULL,CLSCTX_INPROC_SERVER,&IID_IWICImagingFactory,(void**)&factory)) ||
        FAILED(CreateStreamOnHGlobal(NULL,TRUE,&stream)) ||
        FAILED(IWICImagingFactory_CreateEncoder(factory,&GUID_ContainerFormatJpeg,NULL,&encoder)) ||
        FAILED(IWICBitmapEncoder_Initialize(encoder,stream,WICBitmapEncoderNoCache)) ||
        FAILED(IWICBitmapEncoder_CreateNewFrame(encoder,&frame,&props)) || !props ||
        FAILED(IPropertyBag2_Write(props,1,&opt,&quality)) ||
        FAILED(IWICBitmapFrameEncode_Initialize(frame,props)) ||
        FAILED(IWICBitmapFrameEncode_SetSize(frame,w,h)) ||
        FAILED(IWICBitmapFrameEncode_SetPixelFormat(frame,&format)) ||
        !IsEqualGUID(&format,&GUID_WICPixelFormat24bppBGR)) goto done;

    row = malloc(w*3);
    if (!row) goto done;
    for (int y=0;y<h;y++) {
        BYTE *src = pixels + (size_t)y*stride;
        for (int x=0;x<w;x++) {
            row[3*x]=src[4*x+2];
            row[3*x+1]=src[4*x+1];
            row[3*x+2]=src[4*x];
        }
        if (FAILED(IWICBitmapFrameEncode_WritePixels(frame,1,w*3,w*3,row))) goto done;
    }
    if (FAILED(IWICBitmapFrameEncode_Commit(frame)) ||
        FAILED(IWICBitmapEncoder_Commit(encoder)) ||
        FAILED(IStream_Seek(stream,start,STREAM_SEEK_END,&length)) ||
        !length.QuadPart || length.QuadPart>16777216 ||
        FAILED(IStream_Seek(stream,start,STREAM_SEEK_SET,NULL))) goto done;
    data = malloc(length.LowPart);
    if (!data) goto done;
    if (FAILED(IStream_Read(stream,data,length.LowPart,&read)) || read!=length.LowPart) {
        free(data);
        data = NULL;
    } else {
        *size = read;
    }
done:
    free(row);
    if (props) IPropertyBag2_Release(props);
    if (frame) IWICBitmapFrameEncode_Release(frame);
    if (encoder) IWICBitmapEncoder_Release(encoder);
    if (stream) IStream_Release(stream);
    if (factory) IWICImagingFactory_Release(factory);
    if (SUCCEEDED(init)) CoUninitialize();
    return data;
}
*/
import "C"

import (
	"image"
	"unsafe"
)

func encode(frame *image.RGBA, dims layout) []byte {
	var size C.int
	encoded := C.compressFrame((*C.BYTE)(unsafe.Pointer(&frame.Pix[0])), C.int(dims.width), C.int(dims.height), C.int(dims.stride), &size)
	if encoded == nil {
		return nil
	}
	defer C.free(unsafe.Pointer(encoded))
	return C.GoBytes(unsafe.Pointer(encoded), size)
}
