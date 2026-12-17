package main

/*
#include <jni.h>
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
	"github.com/milkeclair/sandwich/app/internal/security/keystore"
	"github.com/wailsapp/wails/v3/pkg/application"
	"os"
	"unsafe"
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
