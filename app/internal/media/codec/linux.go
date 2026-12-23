//go:build linux && cgo && !android

package codec

/*
#cgo pkg-config: gdk-pixbuf-2.0
#include <gdk-pixbuf/gdk-pixbuf.h>

static char *compressFrame(guchar *pixels,int width,int height,int stride,gsize *size) {
    GdkPixbuf *img = gdk_pixbuf_new_from_data(pixels,GDK_COLORSPACE_RGB,TRUE,8,width,height,stride,NULL,NULL);
    if (!img) return NULL;
    char *data = NULL;
    gboolean ok = gdk_pixbuf_save_to_buffer(img,&data,size,"jpeg",NULL,"quality","72",NULL);
    g_object_unref(img);
    return ok ? data : NULL;
}
*/
import "C"

import (
	"image"
	"unsafe"
)

func encode(frame *image.RGBA, dims layout) []byte {
	var size C.gsize
	encoded := C.compressFrame((*C.guchar)(unsafe.Pointer(&frame.Pix[0])), C.int(dims.width), C.int(dims.height), C.int(dims.stride), &size)
	if encoded == nil {
		return nil
	}
	defer C.g_free(C.gpointer(encoded))
	if size == 0 || size > 1<<24 {
		return nil
	}
	length := C.int(size)
	return C.GoBytes(unsafe.Pointer(encoded), length)
}
