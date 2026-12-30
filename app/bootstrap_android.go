package main

/*
#include <jni.h>
static jstring text(JNIEnv *e,const char *v){return (*e)->NewStringUTF(e,v);}
static void *pixels(JNIEnv *env, jobject data){return (*env)->GetDirectBufferAddress(env,data);}
static jlong capacity(JNIEnv *env, jobject data){return (*env)->GetDirectBufferCapacity(env,data);}
static const char *chars(JNIEnv *e,jstring s){return (*e)->GetStringUTFChars(e,s,NULL);}
static void release(JNIEnv *e,jstring s,const char *p){(*e)->ReleaseStringUTFChars(e,s,p);}
static int copySeed(JNIEnv *e,jbyteArray in,void *out){
 if((*e)->GetArrayLength(e,in)!=32)return 0;
 (*e)->GetByteArrayRegion(e,in,0,32,out);
 return !(*e)->ExceptionCheck(e);
}
*/
import "C"

import (
	"context"
	"image"
	"os"
	"unsafe"

	"github.com/milkeclair/sandwich/app/internal/application/update"
	"github.com/milkeclair/sandwich/app/internal/device/capture/platform"
	"github.com/milkeclair/sandwich/app/internal/device/capture/projection"
	"github.com/milkeclair/sandwich/app/internal/device/clipboard"
	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/milkeclair/sandwich/app/internal/media/audio"
	"github.com/milkeclair/sandwich/app/internal/security/keystore"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
	"github.com/milkeclair/sandwich/app/internal/wailsapi"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func init() {
	androidClipboard = clipboard.Inbox(input.Paste)
	application.RegisterAndroidMain(main)
}

func androidOrigin(env *C.JNIEnv, url, dir C.jstring) string {
	target := C.chars(env, url)
	if target == nil {
		return ""
	}
	defer C.release(env, url, target)
	home := C.chars(env, dir)
	if home == nil {
		return ""
	}
	defer C.release(env, dir, home)
	next := C.GoString(target)
	if next == "" || signaling.Address(next) != next || os.Setenv("HOME", C.GoString(home)) != nil {
		return ""
	}
	return next
}

//export Java_com_wails_app_WailsBridge_canCreateKey
func Java_com_wails_app_WailsBridge_canCreateKey(env *C.JNIEnv, cls C.jclass, url, dir C.jstring) C.jboolean {
	next := androidOrigin(env, url, dir)
	if next != "" && wailsapi.CanCreateKey(next) {
		return 1
	}
	return 0
}

//export Java_com_wails_app_WailsBridge_configure
func Java_com_wails_app_WailsBridge_configure(env *C.JNIEnv, cls C.jclass, url, dir C.jstring, seed C.jbyteArray) C.jboolean {
	next := androidOrigin(env, url, dir)
	var data [32]byte
	defer clear(data[:])
	if next == "" || C.copySeed(env, seed, unsafe.Pointer(&data[0])) == 0 {
		return 0
	}
	if state := mobile.Load(); state != nil {
		state.lock.Lock()
		defer state.lock.Unlock()
		if state.host.Busy() {
			return 0
		}
		state.useEndpoint(next)
	} else {
		endpoint = next
	}
	keystore.SetSeed(data)
	return 1
}

//export Java_com_wails_app_WailsBridge_viewing
func Java_com_wails_app_WailsBridge_viewing(env *C.JNIEnv, cls C.jclass, id C.jstring) C.jboolean {
	local := C.chars(env, id)
	if local == nil {
		return 0
	}
	defer C.release(env, id, local)

	state := mobile.Load()
	if state == nil {
		return 0
	}
	state.lock.Lock()
	defer state.lock.Unlock()

	if state.host.Devices != nil && state.host.Devices.Viewing(C.GoString(local)) {
		return 1
	}
	return 0
}

//export Java_com_wails_app_WailsBridge_download
func Java_com_wails_app_WailsBridge_download(env *C.JNIEnv, cls C.jclass, file C.jstring) C.jboolean {
	path := C.chars(env, file)
	if path == nil {
		return 0
	}
	defer C.release(env, file, path)
	state := mobile.Load()
	if state == nil {
		return 0
	}
	state.lock.Lock()
	if state.host.Devices == nil {
		state.lock.Unlock()
		return 0
	}
	feed := update.Configured()
	state.lock.Unlock()
	digest, err := feed.Download(context.Background(), C.GoString(path))
	if err != nil || digest == "" {
		return 0
	}
	return 1
}

//export Java_com_wails_app_Share_prepare
func Java_com_wails_app_Share_prepare(env *C.JNIEnv, cls C.jclass, w, h C.jint, keyboard C.jboolean) C.jboolean {
	input.TouchOnly.Store(keyboard == 0)
	if platform.Projection.Prepare(int(w), int(h)) {
		return 1
	}
	return 0
}

//export Java_com_wails_app_Share_started
func Java_com_wails_app_Share_started(env *C.JNIEnv, cls C.jclass) C.jboolean {
	if platform.Projection.Started() {
		return 1
	}
	return 0
}

//export Java_com_wails_app_Share_size
func Java_com_wails_app_Share_size(env *C.JNIEnv, cls C.jclass) C.jint {
	size := platform.Projection.Target()
	return C.jint(size.X<<16 | size.Y)
}

//export Java_com_wails_app_Share_frame
func Java_com_wails_app_Share_frame(env *C.JNIEnv, cls C.jclass, data C.jobject, stride, width, height C.jint) C.jboolean {
	n := C.capacity(env, data)
	ptr := C.pixels(env, data)
	if n <= 0 || n > 1<<29 || ptr == nil {
		return 0
	}
	if !platform.Projection.PublishSize(unsafe.Slice((*byte)(ptr), int(n)), projection.Plane{Stride: int(stride), Size: image.Pt(int(width), int(height))}) {
		return 0
	}
	return 1
}

//export Java_com_wails_app_Share_poll
func Java_com_wails_app_Share_poll(env *C.JNIEnv, cls C.jclass, busy C.jboolean) C.jstring {
	// NewStringUTF は呼び出し中にコピーするので、入力待ちのたびにCで領域を確保する必要はない。
	value := []byte(input.Poll(busy != 0) + "\x00")

	return C.text(env, (*C.char)(unsafe.Pointer(&value[0])))
}

//export Java_com_wails_app_Share_halt
func Java_com_wails_app_Share_halt(env *C.JNIEnv, cls C.jclass) {
	platform.Projection.Stop()
	input.Halt()
}

//export Java_com_wails_app_Playback_publish
func Java_com_wails_app_Playback_publish(env *C.JNIEnv, cls C.jclass, samples C.jobject) {
	if C.capacity(env, samples) != audio.Size {
		return
	}
	if data := C.pixels(env, samples); data != nil {
		audio.Publish(*(*audio.Packet)(data))
	}
}
