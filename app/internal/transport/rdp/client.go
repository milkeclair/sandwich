//go:build freerdp && cgo

// Package rdp はWindowsの標準リモートデスクトップに接続するクライアントを扱う。
package rdp

/*
#cgo pkg-config: freerdp3
#include <freerdp/freerdp.h>
#include <freerdp/version.h>
#include "frame.h"
#include "stream.h"
#include <stdlib.h>
#include <string.h>

#if FREERDP_VERSION_MAJOR != 3 || FREERDP_VERSION_MINOR < 35
#error FreeRDP 3.35 or newer 3.x is required
#endif

extern int verifyChain(uintptr_t, char*, void*, size_t);
extern int loginWindows(uintptr_t, rdpSettings*);

static BOOL authenticate(freerdp *client, char **user, char **password, char **domain,
                         rdp_auth_reason reason) {
    Stream *stream = freerdp_get_io_callback_context(client->context);
    // MS-RDPBCGR 2.2.1.2.1。今回要求したHYBRIDだけを認証対象にする。
    const UINT32 hybrid = 2;
    if (!stream || reason != AUTH_NLA ||
        freerdp_settings_get_uint32(client->context->settings, FreeRDP_SelectedProtocol) != hybrid)
        return FALSE;
    return loginWindows(stream->handle, client->context->settings);
}

static int verify_server(freerdp* instance, const BYTE* data, size_t length,
                         const char* host, UINT16 port, DWORD flags) {
    const char* expected = freerdp_settings_get_string(instance->context->settings, FreeRDP_ServerHostname);
    Stream *stream = freerdp_get_io_callback_context(instance->context);
    if (!stream || !expected || !host || strcmp(expected, host) != 0 || flags != VERIFY_CERT_FLAG_NONE)
        return 0;
    return verifyChain(stream->handle, (char*)expected, (void*)data, length);
}

static BOOL configure(freerdp* client, const char* host) {
    rdpSettings* s = client->context->settings;
    client->VerifyX509Certificate = verify_server;
    client->AuthenticateEx = authenticate;
    // TLS単独での認証を許すとNLAを必須にできない。NLAの内部ではTLSを使う。
    return freerdp_settings_set_string(s, FreeRDP_ServerHostname, host)
        && freerdp_settings_set_bool(s, FreeRDP_Authentication, TRUE)
        && freerdp_settings_set_bool(s, FreeRDP_NlaSecurity, TRUE)
        && freerdp_settings_set_bool(s, FreeRDP_TlsSecurity, FALSE)
        && freerdp_settings_set_bool(s, FreeRDP_RdpSecurity, FALSE)
        && freerdp_settings_set_bool(s, FreeRDP_ExtSecurity, FALSE)
        && freerdp_settings_set_bool(s, FreeRDP_RdstlsSecurity, FALSE)
        && freerdp_settings_set_bool(s, FreeRDP_AadSecurity, FALSE)
        && freerdp_settings_set_bool(s, FreeRDP_ExternalCertificateManagement, TRUE)
        && freerdp_settings_set_bool(s, FreeRDP_IgnoreCertificate, FALSE)
        && freerdp_settings_set_bool(s, FreeRDP_AutoAcceptCertificate, FALSE)
        && freerdp_settings_set_bool(s, FreeRDP_AutoDenyCertificate, TRUE)
        && freerdp_settings_set_uint32(s, FreeRDP_AuthenticationLevel, 1)
        && freerdp_settings_set_bool(s, FreeRDP_AutoReconnectionEnabled, FALSE)
        && freerdp_settings_set_bool(s, FreeRDP_GatewayUseSameCredentials, FALSE)
        && freerdp_settings_set_bool(s, FreeRDP_RedirectClipboard, FALSE)
        && freerdp_settings_set_bool(s, FreeRDP_RedirectDrives, FALSE);
}
*/
import "C"

import (
	"crypto/x509"
	"strings"
	"unsafe"
)

// Client は1回の接続だけに使い、所有するgoroutineで解放する。
type Client struct {
	Prompt    Prompt
	roots     *x509.CertPool
	instance  *C.freerdp
	stream    *stream
	connected bool
	controls  controls
}

// New は照合対象のホスト名で認証を準備する。通信は開始しない。
func New(host string) (*Client, error) {
	if host == "" || strings.ContainsRune(host, 0) || strings.TrimSpace(host) != host {
		return nil, ErrHost
	}
	instance := C.freerdp_new()
	if instance == nil {
		return nil, ErrInit
	}
	if C.display_context(instance) == 0 {
		C.freerdp_free(instance)
		return nil, ErrInit
	}
	client := &Client{instance: instance}
	name := C.CString(host)
	defer C.free(unsafe.Pointer(name))
	if C.configure(instance, name) == 0 || !client.strict() {
		client.Close()
		return nil, ErrInit
	}
	return client, nil
}

func (client *Client) strict() bool {
	settings := client.instance.context.settings
	return C.freerdp_settings_get_bool(settings, C.FreeRDP_NlaSecurity) != 0 &&
		C.freerdp_settings_get_bool(settings, C.FreeRDP_TlsSecurity) == 0 &&
		C.freerdp_settings_get_bool(settings, C.FreeRDP_RdpSecurity) == 0 &&
		C.freerdp_settings_get_bool(settings, C.FreeRDP_ExtSecurity) == 0 &&
		C.freerdp_settings_get_bool(settings, C.FreeRDP_RdstlsSecurity) == 0 &&
		C.freerdp_settings_get_bool(settings, C.FreeRDP_AadSecurity) == 0 &&
		C.freerdp_settings_get_bool(settings, C.FreeRDP_AutoReconnectionEnabled) == 0 &&
		C.freerdp_settings_get_bool(settings, C.FreeRDP_ExternalCertificateManagement) != 0 &&
		C.freerdp_settings_get_bool(settings, C.FreeRDP_IgnoreCertificate) == 0 &&
		C.freerdp_settings_get_bool(settings, C.FreeRDP_AutoAcceptCertificate) == 0 &&
		C.freerdp_settings_get_string(settings, C.FreeRDP_CertificateAcceptedFingerprints) == nil
}

// Close は接続ごとの認証状態を解放する。
func (client *Client) Close() {
	if client.instance == nil {
		return
	}
	if client.stream != nil {
		client.stream.stop()
		defer client.stream.release()
	}
	if client.connected {
		C.freerdp_disconnect(client.instance)
		client.connected = false
	}
	C.freerdp_context_free(client.instance)
	C.freerdp_free(client.instance)
	client.instance = nil
}
