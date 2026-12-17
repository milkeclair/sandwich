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
import "unsafe"

func encode(p []byte, w, h, stride int) []byte {
	var size C.gsize
	data := C.compressFrame((*C.guchar)(unsafe.Pointer(&p[0])), C.int(w), C.int(h), C.int(stride), &size)
	if data == nil {
		return nil
	}
	defer C.g_free(C.gpointer(data))
	if size > 1<<24 {
		return nil
	}
	return C.GoBytes(unsafe.Pointer(data), C.int(size))
}
