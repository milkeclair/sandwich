//go:build darwin && cgo && !ios

package codec

/*
#cgo LDFLAGS: -framework CoreFoundation -framework CoreGraphics -framework ImageIO
#include <CoreFoundation/CoreFoundation.h>
#include <CoreGraphics/CoreGraphics.h>
#include <ImageIO/ImageIO.h>

static CFMutableDataRef compressFrame(void *pixels, int w, int h, int stride) {
 CGColorSpaceRef space = CGColorSpaceCreateDeviceRGB();
 if (!space) return NULL;
 CGContextRef ctx = CGBitmapContextCreate(pixels,w,h,8,stride,space,
   kCGImageAlphaNoneSkipLast | kCGBitmapByteOrder32Big);
 CGColorSpaceRelease(space);
 if (!ctx) return NULL;
 CGImageRef image = CGBitmapContextCreateImage(ctx);
 CGContextRelease(ctx);
 if (!image) return NULL;
 CFMutableDataRef bytes = CFDataCreateMutable(NULL,0);
 CGImageDestinationRef dest = bytes ? CGImageDestinationCreateWithData(bytes,CFSTR("public.jpeg"),1,NULL) : NULL;
 bool ok = false;
 if (dest) {
   double quality = 0.72;
   CFNumberRef value = CFNumberCreate(NULL,kCFNumberDoubleType,&quality);
   const void *keys[] = {kCGImageDestinationLossyCompressionQuality};
   const void *values[] = {value};
   CFDictionaryRef opts = CFDictionaryCreate(NULL,keys,values,1,&kCFTypeDictionaryKeyCallBacks,&kCFTypeDictionaryValueCallBacks);
   CGImageDestinationAddImage(dest,image,opts);
   ok = CGImageDestinationFinalize(dest);
   CFRelease(opts);
   CFRelease(value);
   CFRelease(dest);
 }
 CGImageRelease(image);
 if (!ok && bytes) {CFRelease(bytes);return NULL;}
 return bytes;
}
*/
import "C"

import (
	"image"
	"unsafe"
)

func encode(frame *image.RGBA, dims layout) []byte {
	encoded := C.compressFrame(unsafe.Pointer(&frame.Pix[0]), C.int(dims.width), C.int(dims.height), C.int(dims.stride))
	if encoded == 0 {
		return nil
	}
	defer C.CFRelease(C.CFTypeRef(encoded))
	length := C.CFDataGetLength(C.CFDataRef(encoded))
	if length <= 0 || length > 1<<24 {
		return nil
	}
	size := C.int(length)
	return C.GoBytes(unsafe.Pointer(C.CFDataGetBytePtr(C.CFDataRef(encoded))), size)
}
