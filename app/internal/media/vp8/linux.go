//go:build linux && !android && cgo

// Package vp8 はシステムのGStreamerで画面を圧縮する。
package vp8

/*
#cgo pkg-config: gstreamer-app-1.0
#include <gst/app/gstappsrc.h>
#include <gst/app/gstappsink.h>

static GstElement *encoder(int w, int h, int fps) {
    if (!gst_init_check(NULL, NULL, NULL)) return NULL;
    gchar *desc = g_strdup_printf(
        "appsrc name=raw format=time is-live=true ! "
        "video/x-raw,format=RGBA,width=%d,height=%d,framerate=%d/1 ! "
        "videoconvert ! video/x-raw,format=I420 ! "
        "vp8enc deadline=1 cpu-used=8 threads=2 lag-in-frames=0 keyframe-max-dist=%d target-bitrate=4000000 ! "
        "appsink name=encoded sync=false max-buffers=1", w, h, fps, fps);
    GError *err = NULL;
    GstElement *pipe = gst_parse_launch(desc, &err);
    g_free(desc);
    if (err || !pipe) {
        if (err) g_error_free(err);
        if (pipe) gst_object_unref(pipe);
        return NULL;
    }
    if (gst_element_set_state(pipe, GST_STATE_PLAYING) == GST_STATE_CHANGE_FAILURE) {
        gst_element_set_state(pipe, GST_STATE_NULL);
        gst_object_unref(pipe);
        return NULL;
    }
    return pipe;
}

static void stop(GstElement *pipe) {
    gst_element_set_state(pipe, GST_STATE_NULL);
    gst_object_unref(pipe);
}

static void *encode(GstElement *pipe, unsigned char *rgba, int stride, int w, int h, guint64 pts, int fps, gsize *size) {
    GstBuffer *in = gst_buffer_new_allocate(NULL, (gsize)w*h*4, NULL);
    if (!in) return NULL;
    for (int y = 0; y < h; y++) {
        if (gst_buffer_fill(in, y*w*4, rgba + (gsize)y*stride, w*4) != (gsize)w*4) {
            gst_buffer_unref(in);
            return NULL;
        }
    }
    GST_BUFFER_PTS(in) = pts;
    GST_BUFFER_DURATION(in) = GST_SECOND / fps;
    GstElement *src = gst_bin_get_by_name(GST_BIN(pipe), "raw");
    GstFlowReturn result = gst_app_src_push_buffer(GST_APP_SRC(src), in);
    gst_object_unref(src);
    if (result != GST_FLOW_OK) return NULL;
    GstElement *sink = gst_bin_get_by_name(GST_BIN(pipe), "encoded");
    GstSample *sample = gst_app_sink_try_pull_sample(GST_APP_SINK(sink), GST_SECOND);
    gst_object_unref(sink);
    if (!sample) return NULL;
    GstBuffer *out = gst_sample_get_buffer(sample);
    gpointer data = NULL;
    if (out && gst_buffer_get_size(out) <= (1 << 24))
        gst_buffer_extract_dup(out, 0, gst_buffer_get_size(out), &data, size);
    gst_sample_unref(sample);
    return data;
}
*/
import "C"

import (
	"image"
	"time"
	"unsafe"
)

type Encoder struct {
	fps  int
	pipe *C.GstElement
	size image.Point
	pts  C.guint64
}

func (e *Encoder) Close() {
	if e.pipe != nil {
		C.stop(e.pipe)
		*e = Encoder{}
	}
}

func (e *Encoder) Encode(frame *image.RGBA, fps int) []byte {
	if frame == nil || (fps != 30 && fps != 60) {
		return nil
	}
	size := frame.Bounds().Size()
	w, h := size.X, size.Y
	if w < 1 || h < 1 || w > 8192 || h > 8192 || frame.Stride < 4*w || frame.Stride > 1<<26 || int64(frame.Stride)*int64(h-1)+int64(4*w) > int64(len(frame.Pix)) {
		return nil
	}
	if fps != e.fps || size != e.size {
		e.Close()
		e.pipe = C.encoder(C.int(w), C.int(h), C.int(fps))
		if e.pipe == nil {
			return nil
		}
		e.fps = fps
		e.size = size
	}
	var length C.gsize
	data := C.encode(e.pipe, (*C.uchar)(unsafe.Pointer(&frame.Pix[0])), C.int(frame.Stride), C.int(w), C.int(h), e.pts, C.int(fps), &length)
	if data == nil {
		e.Close()
		return nil
	}
	defer C.g_free(C.gpointer(data))
	e.pts += C.guint64(time.Second / time.Duration(fps))
	return C.GoBytes(data, C.int(length))
}
