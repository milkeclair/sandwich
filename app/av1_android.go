package main

/*
#include <jni.h>
static const void *payload(JNIEnv *env,jobject buffer) { return (*env)->GetDirectBufferAddress(env,buffer); }
static jlong lengthOf(JNIEnv *env,jobject buffer) { return (*env)->GetDirectBufferCapacity(env,buffer); }
*/
import "C"

import (
	"unsafe"

	"github.com/milkeclair/sandwich/app/internal/device/capture/platform"
	"github.com/milkeclair/sandwich/app/internal/device/capture/projection"
)

//export Java_com_wails_app_Hardware_offer
func Java_com_wails_app_Hardware_offer(env *C.JNIEnv, cls C.jclass) { platform.Projection.Offer() }

//export Java_com_wails_app_Hardware_settings
func Java_com_wails_app_Hardware_settings(env *C.JNIEnv, cls C.jclass, output C.jobject) {
	const planBytes = 6 * 4
	if C.lengthOf(env, output) != planBytes {
		return
	}
	ptr := C.payload(env, output)
	if ptr == nil {
		return
	}
	plan := platform.Projection.Settings()
	values := (*[6]int32)(ptr)
	*values = [6]int32{int32(plan.Size.X), int32(plan.Size.Y), int32(plan.FPS), int32(plan.BPS), int32(plan.Revision)}
	if plan.Refresh {
		values[5] = 1
	}
}

//export Java_com_wails_app_Hardware_packet
func Java_com_wails_app_Hardware_packet(env *C.JNIEnv, cls C.jclass, revision C.jint, data C.jobject, key C.jboolean) {
	size := C.lengthOf(env, data)
	ptr := C.payload(env, data)
	if ptr == nil || size <= 0 || size > 1<<24 {
		return
	}
	platform.Projection.PublishEncoded(projection.Packet{Revision: uint32(revision), Data: unsafe.Slice((*byte)(ptr), int(size)), Key: key != 0})
}
