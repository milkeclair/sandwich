//go:build darwin && cgo && !ios

package keystore

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Security -framework Foundation
#import <Foundation/Foundation.h>
#import <Security/Security.h>

static int loadSeed(const char *scope, unsigned char *seed, int create) {
 @autoreleasepool {
  NSMutableDictionary *q = [@{
   (__bridge id)kSecClass:(__bridge id)kSecClassGenericPassword,
   (__bridge id)kSecAttrService:@"com.milkeclair.sandwich.ed25519",
   (__bridge id)kSecAttrAccount:[NSString stringWithUTF8String:scope],
   (__bridge id)kSecReturnData:@YES
  } mutableCopy];
  CFTypeRef result=NULL;
  OSStatus status=SecItemCopyMatching((__bridge CFDictionaryRef)q,&result);
  if(status==errSecItemNotFound && create){
   [q removeObjectForKey:(__bridge id)kSecReturnData];
   q[(__bridge id)kSecValueData]=[NSData dataWithBytes:seed length:32];
   q[(__bridge id)kSecAttrAccessible]=(__bridge id)kSecAttrAccessibleWhenUnlockedThisDeviceOnly;
   return SecItemAdd((__bridge CFDictionaryRef)q,NULL)==errSecSuccess;
  }
  NSData *data=CFBridgingRelease(result);
  if(status!=errSecSuccess || data.length!=32)return 0;
  memcpy(seed,data.bytes,32);
  return 1;
 }
}
*/
import "C"

import (
	"crypto/ed25519"
	"crypto/rand"
	"path/filepath"
	"unsafe"
)

// Load は登録先ごとにOSで保護した端末鍵を取得します。
func Load(dir string, create bool) (ed25519.PrivateKey, error) {
	scope := C.CString(filepath.Base(dir))
	defer C.free(unsafe.Pointer(scope))
	seed := make([]byte, ed25519.SeedSize)
	defer clear(seed)
	var allowed C.int
	if create {
		allowed = 1
		rand.Read(seed)
	}
	if C.loadSeed(scope, (*C.uchar)(&seed[0]), allowed) == 0 {
		return nil, ErrLocked
	}
	return ed25519.NewKeyFromSeed(seed), nil
}
