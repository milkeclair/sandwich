//go:build darwin && !ios && cgo

package h264

/*
#cgo LDFLAGS: -framework VideoToolbox -framework CoreMedia -framework CoreVideo -framework CoreFoundation
#include <VideoToolbox/VideoToolbox.h>

static void appendNAL(CFMutableDataRef dest,const uint8_t *p,size_t size){
    const uint8_t prefix[]={0,0,0,1};
    CFDataAppendBytes(dest,prefix,4);
    CFDataAppendBytes(dest,p,size);
}

static void output(void *unused,void *ctx,OSStatus status,VTEncodeInfoFlags flags,CMSampleBufferRef sample){
    if (status || !sample || !CMSampleBufferDataIsReady(sample)) return;
    CMFormatDescriptionRef fmt=CMSampleBufferGetFormatDescription(sample);
    CFMutableDataRef dest=ctx;
    CFArrayRef attachments=CMSampleBufferGetSampleAttachmentsArray(sample,false);
    if(!attachments || !CFDictionaryContainsKey(CFArrayGetValueAtIndex(attachments,0),kCMSampleAttachmentKey_NotSync)){
        size_t count = 0, size;
        const uint8_t *p;
        int len;
        if(CMVideoFormatDescriptionGetH264ParameterSetAtIndex(fmt,0,&p,&size,&count,&len) || len!=4) return;
        for(size_t i=0;i<count;i++){
            if(CMVideoFormatDescriptionGetH264ParameterSetAtIndex(fmt,i,&p,&size,NULL,NULL))return;
            appendNAL(dest,p,size);
        }
    }
    CMBlockBufferRef buffer=CMSampleBufferGetDataBuffer(sample);
    char *raw;
    size_t total, contiguous;
    if(!buffer || CMBlockBufferGetDataPointer(buffer,0,&contiguous,&total,&raw) || contiguous!=total)return;
    const uint8_t *p=(const uint8_t*)raw;
    while(total>=4){
        size_t n=((size_t)p[0]<<24)|((size_t)p[1]<<16)|((size_t)p[2]<<8)|p[3];
        if(!n || n>total-4)return;
        appendNAL(dest,p+4,n);
        total-=4+n;
        p+=4+n;
    }
}

static VTCompressionSessionRef startEncoder(int w,int h,int fps){
    VTCompressionSessionRef s=NULL;
    const void *keys[]={kVTVideoEncoderSpecification_RequireHardwareAcceleratedVideoEncoder};
    const void *values[]={kCFBooleanTrue};
    CFDictionaryRef options=CFDictionaryCreate(NULL,keys,values,1,NULL,NULL);
    OSStatus err=VTCompressionSessionCreate(NULL,w,h,kCMVideoCodecType_H264,options,NULL,NULL,output,NULL,&s);
    CFRelease(options);
    if(err || !s)return NULL;
    int interval=fps, rate=6000000;
    CFNumberRef frameRate=CFNumberCreate(NULL,kCFNumberIntType,&interval);
    CFNumberRef bitrate=CFNumberCreate(NULL,kCFNumberIntType,&rate);
    err=VTSessionSetProperty(s,kVTCompressionPropertyKey_RealTime,kCFBooleanTrue)
      || VTSessionSetProperty(s,kVTCompressionPropertyKey_AllowFrameReordering,kCFBooleanFalse)
      || VTSessionSetProperty(s,kVTCompressionPropertyKey_ProfileLevel,kVTProfileLevel_H264_Baseline_AutoLevel)
      || VTSessionSetProperty(s,kVTCompressionPropertyKey_MaxKeyFrameInterval,frameRate)
      || VTSessionSetProperty(s,kVTCompressionPropertyKey_ExpectedFrameRate,frameRate)
      || VTSessionSetProperty(s,kVTCompressionPropertyKey_AverageBitRate,bitrate)
      || VTCompressionSessionPrepareToEncodeFrames(s);
    CFRelease(frameRate);
    CFRelease(bitrate);
    if(err){VTCompressionSessionInvalidate(s);CFRelease(s);return NULL;}
    return s;
}

static CFMutableDataRef submit(VTCompressionSessionRef s, uint8_t *pixels,int w,int h,int stride,int64_t index, int fps, bool force){
    CVPixelBufferRef image=NULL;
    if(CVPixelBufferCreate(NULL,w,h,kCVPixelFormatType_32BGRA,NULL,&image))return NULL;
    if(CVPixelBufferLockBaseAddress(image,0)){CVPixelBufferRelease(image);return NULL;}
    size_t row=CVPixelBufferGetBytesPerRow(image);
    for(int y=0;y<h;y++){
        uint8_t *src=pixels+(size_t)y*stride;
        uint8_t *dst=(uint8_t*)CVPixelBufferGetBaseAddress(image)+row*y;
        for(int x=0;x<w;x++,src+=4,dst+=4){
            dst[0]=src[2];dst[1]=src[1];dst[2]=src[0];dst[3]=255;
        }
    }
    CVPixelBufferUnlockBaseAddress(image,0);
    CFMutableDataRef data=CFDataCreateMutable(NULL,0);
    CFDictionaryRef options=NULL;
    if(force){
        const void *keys[]={kVTEncodeFrameOptionKey_ForceKeyFrame};
        const void *values[]={kCFBooleanTrue};
        options=CFDictionaryCreate(NULL,keys,values,1,NULL,NULL);
    }
    OSStatus err=VTCompressionSessionEncodeFrame(s,image,CMTimeMake(index,fps),CMTimeMake(1,fps),options,data,NULL);
    if(options)CFRelease(options);
    CVPixelBufferRelease(image);
    if(!err)err=VTCompressionSessionCompleteFrames(s,kCMTimeInvalid);
    if(err){VTCompressionSessionInvalidate(s);CFRelease(data);return NULL;}
    return data;
}
*/
import "C"

import (
	"image"
	"unsafe"
)

// Encoder は同じ画面のフレーム間で圧縮状態を保持します。
type Encoder struct {
	fps     int
	session C.VTCompressionSessionRef
	size    image.Point
	index   int64
	force   bool
}

const (
	pixelSize = 4
)

// RequestKeyframe は次の画像だけを独立して復号できるようにします。
func (e *Encoder) RequestKeyframe() { e.force = true }

// Close は画面切り替え時に以前の参照フレームを破棄します。
func (e *Encoder) Close() {
	e.force = false
	if e.session != 0 {
		C.VTCompressionSessionInvalidate(e.session)
		C.CFRelease(C.CFTypeRef(e.session))
		e.session = 0
	}
}

// Encode は画面端を偶数ピクセルに揃えて符号化します。
func (e *Encoder) Encode(frame *image.RGBA, fps int) []byte {
	if frame == nil || (fps != 30 && fps != 60) {
		return nil
	}
	width, height := frame.Rect.Dx()&^1, frame.Rect.Dy()&^1
	if width < 2 || height < 2 || width > 8192 || height > 8192 || frame.Stride < 4*width || frame.Stride > 1<<26 || int64(frame.Stride)*int64(height-1)+int64(width*pixelSize) > int64(len(frame.Pix)) {
		return nil
	}
	if e.session == 0 || fps != e.fps || e.size != image.Pt(width, height) {
		e.Close()
		e.session = C.startEncoder(C.int(width), C.int(height), C.int(fps))
		if e.session == 0 {
			return nil
		}
		e.fps = fps
		e.size = image.Pt(width, height)
		e.index = 0
	}
	data := C.submit(e.session, (*C.uint8_t)(unsafe.Pointer(&frame.Pix[0])), C.int(width), C.int(height), C.int(frame.Stride), C.int64_t(e.index), C.int(fps), C.bool(e.force))
	e.force = false
	e.index++
	if data == 0 {
		return nil
	}
	defer C.CFRelease(C.CFTypeRef(data))
	ref := C.CFDataRef(data)
	return C.GoBytes(unsafe.Pointer(C.CFDataGetBytePtr(ref)), C.int(C.CFDataGetLength(ref)))
}
