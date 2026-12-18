package main

/*
#include <jni.h>
#include <stdlib.h>
static jstring text(JNIEnv *e,const char *v){return (*e)->NewStringUTF(e,v);}
static int length(JNIEnv *e,jbyteArray in){return (*e)->GetArrayLength(e,in);}
static int copyFrame(JNIEnv *e,jbyteArray in,void *out,int n){
 (*e)->GetByteArrayRegion(e,in,0,n,out);
 return !(*e)->ExceptionCheck(e);
}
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
	"os"
	"time"
	"unsafe"

	"github.com/milkeclair/sandwich/app/internal/device/capture/platform"
	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/milkeclair/sandwich/app/internal/security/keystore"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func init() { application.RegisterAndroidMain(main) }

//export Java_com_wails_app_WailsBridge_configure
func Java_com_wails_app_WailsBridge_configure(env *C.JNIEnv, cls C.jclass, url, dir C.jstring, seed C.jbyteArray) C.jboolean {
	target := C.chars(env, url)
	if target == nil {
		return 0
	}
	defer C.release(env, url, target)
	home := C.chars(env, dir)
	if home == nil {
		return 0
	}
	defer C.release(env, dir, home)
	var data [32]byte
	defer clear(data[:])
	if C.copySeed(env, seed, unsafe.Pointer(&data[0])) == 0 || os.Setenv("HOME", C.GoString(home)) != nil {
		return 0
	}
	endpoint = C.GoString(target)
	keystore.SetSeed(data)
	return 1
}

//export Java_com_wails_app_Share_prepare
func Java_com_wails_app_Share_prepare(env *C.JNIEnv, cls C.jclass, w, h C.jint) C.jboolean {
	if platform.Projection.Prepare(int(w), int(h)) {
		return 1
	}
	return 0
}

//export Java_com_wails_app_Share_rate
func Java_com_wails_app_Share_rate(env *C.JNIEnv, cls C.jclass) C.jint {
	return C.jint(platform.Projection.Rate())
}

//export Java_com_wails_app_Share_refresh
func Java_com_wails_app_Share_refresh(env *C.JNIEnv, cls C.jclass) C.jboolean {
	if platform.Projection.TakeRequest() {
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

//export Java_com_wails_app_Share_frame
func Java_com_wails_app_Share_frame(env *C.JNIEnv, cls C.jclass, data C.jbyteArray, elapsed C.jlong) C.jboolean {
	n := int(C.length(env, data))
	if n < 1 || n > 1<<24 {
		return 0
	}
	buf := make([]byte, n)
	if C.copyFrame(env, data, unsafe.Pointer(&buf[0]), C.int(n)) == 0 {
		return 0
	}
	if !platform.Projection.Publish(buf, time.Duration(elapsed)*time.Microsecond) {
		return 0
	}
	return 1
}

//export Java_com_wails_app_Share_poll
func Java_com_wails_app_Share_poll(env *C.JNIEnv, cls C.jclass) C.jstring {
	value := C.CString(input.Poll())
	defer C.free(unsafe.Pointer(value))
	return C.text(env, value)
}

//export Java_com_wails_app_Share_halt
func Java_com_wails_app_Share_halt(env *C.JNIEnv, cls C.jclass) {
	platform.Projection.Stop()
	input.Halt()
}
