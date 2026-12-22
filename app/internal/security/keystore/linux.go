//go:build linux && cgo && !android

package keystore

/*
#cgo pkg-config: libsecret-1
#include <libsecret/secret.h>
#include <stdlib.h>

static const SecretSchema schema = {
    "com.milkeclair.sandwich.Device", SECRET_SCHEMA_NONE,
    { {"scope", SECRET_SCHEMA_ATTRIBUTE_STRING}, {NULL,0} }
};

static int loadSeed(const char *scope, unsigned char *seed, int create) {
    GError *error = NULL;
    char *password = secret_password_lookup_sync(&schema,NULL,&error,"scope",scope,NULL);
    if (error) {
        gboolean unavailable = g_error_matches(error, G_DBUS_ERROR, G_DBUS_ERROR_SERVICE_UNKNOWN);
        g_error_free(error);
        return unavailable ? -1 : 0;
    }
    if (password) {
        gsize size = 0;
        guchar *bytes = g_base64_decode(password,&size);
        secret_password_free(password);
        if (size==32) memcpy(seed,bytes,32);
        if (bytes) { explicit_bzero(bytes,size); g_free(bytes); }
        return size==32;
    }
    if (!create) return 0;
    char *value = g_base64_encode(seed,32);
    gboolean saved = secret_password_store_sync(&schema,SECRET_COLLECTION_DEFAULT,
        "sandwich",value,NULL,&error,"scope",scope,NULL);
    explicit_bzero(value,strlen(value));
    g_free(value);
    if (error) { g_error_free(error); return 0; }
    return saved;
}
*/
import "C"

import (
	"crypto/ed25519"
	"crypto/rand"
	"path/filepath"
	"unsafe"
)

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
	switch C.loadSeed(scope, (*C.uchar)(&seed[0]), allowed) {
	case -1:
		return nil, ErrUnavailable
	case 0:
		return nil, ErrLocked
	}
	return ed25519.NewKeyFromSeed(seed), nil
}
