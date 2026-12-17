//go:build linux && !android && cgo

package portal

/*
#cgo pkg-config: gstreamer-app-1.0 gstreamer-video-1.0
#include <gst/app/gstappsink.h>
#include <gst/video/video.h>
#include <unistd.h>
static GstElement *start(int fd,unsigned int id,int w,int h){
 if(!gst_init_check(NULL,NULL,NULL))return NULL;
 GError *err=NULL;
 gchar *desc=g_strdup_printf("pipewiresrc name=source path=%u ! videoconvert ! videoscale ! video/x-raw,format=RGBA,width=%d,height=%d ! appsink name=frames drop=true max-buffers=1 sync=false",id,w,h);
 GstElement *pipeline=gst_parse_launch(desc,&err);
 g_free(desc);
 if(err){g_error_free(err);if(pipeline)gst_object_unref(pipeline);return NULL;}
 if(!pipeline)return NULL;
 GstElement *src=gst_bin_get_by_name(GST_BIN(pipeline),"source");
 if(!src){gst_object_unref(pipeline);return NULL;}
 g_object_set(src,"fd",fd,NULL);
 gst_object_unref(src);
 if(gst_element_set_state(pipeline,GST_STATE_PLAYING)==GST_STATE_CHANGE_FAILURE){
 gst_element_set_state(pipeline,GST_STATE_NULL);gst_object_unref(pipeline);return NULL;}
 return pipeline;
}
static void stop(GstElement *pipe){
 gst_element_set_state(pipe,GST_STATE_NULL);
 gst_object_unref(pipe);
}
static int readFrame(GstElement *pipe,unsigned char *pixels,int w,int h,int wait){
 GstElement *sink=gst_bin_get_by_name(GST_BIN(pipe),"frames");
 if(!sink)return -1;
 GstSample *sample=gst_app_sink_try_pull_sample(GST_APP_SINK(sink),wait*GST_MSECOND);
 int result=gst_app_sink_is_eos(GST_APP_SINK(sink))?-1:0;
 gst_object_unref(sink);
 if(!sample)return result;
 GstVideoInfo info;
 GstVideoFrame frame;
 result=-1;
 if(gst_video_info_from_caps(&info,gst_sample_get_caps(sample)) && info.width==w && info.height==h &&
 gst_video_frame_map(&frame,&info,gst_sample_get_buffer(sample),GST_MAP_READ)){
 int stride=GST_VIDEO_FRAME_PLANE_STRIDE(&frame,0);
 if(stride>=4*w){
 for(int y=0;y<h;y++)memcpy(pixels+4*w*y,(unsigned char*)GST_VIDEO_FRAME_PLANE_DATA(&frame,0)+stride*y,4*w);
 result=1;}
 gst_video_frame_unmap(&frame);}
 gst_sample_unref(sample);
 return result;
}
*/
import "C"

import (
	"image"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/media/codec"
	"golang.org/x/sys/unix"
)

type stream struct {
	pipe  *C.GstElement
	fd    int
	frame *image.RGBA
	last  []byte
}

func openStream(fd int, m capture.Display) *stream {
	owned, err := unix.FcntlInt(uintptr(fd), unix.F_DUPFD_CLOEXEC, 3)
	if err != nil {
		return nil
	}
	pipe := C.start(C.int(owned), C.uint(m.ID), C.int(m.Bounds.Dx()), C.int(m.Bounds.Dy()))
	if pipe == nil {
		unix.Close(owned)
		return nil
	}
	return &stream{pipe: pipe, fd: owned, frame: image.NewRGBA(m.Bounds)}
}
func (v *stream) close() { C.stop(v.pipe); unix.Close(v.fd) }
func (s *Session) Snapshot(m capture.Display) ([]byte, time.Duration) {
	if !s.Active() || !s.selectStream(m) {
		return nil, 0
	}
	v := s.video
	wait := 0
	if v.last == nil {
		wait = 1500
	}
	switch C.readFrame(v.pipe, (*C.uchar)(&v.frame.Pix[0]), C.int(m.Bounds.Dx()), C.int(m.Bounds.Dy()), C.int(wait)) {
	case 0:
		return v.last, 0
	case 1:
		start := time.Now()
		v.last = codec.Encode(v.frame)
		return v.last, time.Since(start)
	default:
		return nil, 0
	}
}
