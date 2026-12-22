#pragma once

#include <errno.h>
#include <stdlib.h>
#include <string.h>
#include <freerdp/freerdp.h>
#include <freerdp/transport_io.h>
#include <winpr/synch.h>

extern int streamRead(uintptr_t, void*, int);
extern int streamWrite(uintptr_t, void*, int);
extern void streamStop(uintptr_t);

typedef struct {
    uintptr_t handle;
    HANDLE ready;
    BOOL used;
    char *host;
} Stream;

static int read_stream(void *data, void *buffer, int size) {
    Stream *stream = data;
    int n = streamRead(stream->handle, buffer, size);
    errno = n == -1 ? EAGAIN : 0;
    return n;
}

static int write_stream(void *data, const void *buffer, int size) {
    Stream *stream = data;
    int n = streamWrite(stream->handle, (void*)buffer, size);
    errno = n < 0 ? EIO : 0;
    return n;
}

static BOOL close_stream(void *data) {
    Stream *stream = data;
    streamStop(stream->handle);
    return TRUE;
}

static HANDLE stream_event(void *data) {
    Stream *stream = data;
    return stream->ready;
}

static BOOL wait_stream(void *data, BOOL writing, DWORD timeout) {
    if (writing) return TRUE;
    return WaitForSingleObject(stream_event(data), timeout ? timeout : INFINITE) == WAIT_OBJECT_0;
}

static int deny_tcp(rdpContext *ctx, rdpSettings *settings, const char *host, int port, DWORD timeout) {
    return -1;
}

static rdpTransportLayer *open_stream(rdpTransport *transport, const char *host, int port, DWORD timeout) {
    rdpContext *ctx = transport_get_context(transport);
    Stream *stream = freerdp_get_io_callback_context(ctx);
    if (!stream || stream->used || !host || strcmp(host, stream->host) != 0)
        return NULL;
    stream->used = TRUE;
    rdpTransportLayer *layer = transport_layer_new(transport, 0);
    if (!layer) return NULL;
    layer->userContext = stream;
    layer->Read = read_stream;
    layer->Write = write_stream;
    layer->Close = close_stream;
    layer->Wait = wait_stream;
    layer->GetEvent = stream_event;
    return layer;
}

static void release_stream(Stream *stream) {
    if (stream->ready) CloseHandle(stream->ready);
    free(stream->host);
    free(stream);
}

static Stream *bind_stream(rdpContext *ctx, uintptr_t handle) {
    const rdpTransportIo *defaults = freerdp_get_io_callbacks(ctx);
    if (!defaults) return NULL;
    rdpTransportIo io = *defaults;
    io.ConnectLayer = open_stream;
    io.TCPConnect = deny_tcp;
    Stream *stream = calloc(1, sizeof(Stream));
    if (!stream) return NULL;
    stream->handle = handle;
    const char *host = freerdp_settings_get_string(ctx->settings, FreeRDP_ServerHostname);
    stream->host = host ? _strdup(host) : NULL;
    stream->ready = CreateEventA(NULL, TRUE, FALSE, NULL);
    if (!stream->host || !stream->ready ||
        !freerdp_settings_set_uint32(ctx->settings, FreeRDP_ProxyType, PROXY_TYPE_IGNORE) ||
        !freerdp_settings_set_bool(ctx->settings, FreeRDP_GatewayEnabled, FALSE) ||
        !freerdp_set_io_callbacks(ctx, &io) || !freerdp_set_io_callback_context(ctx, stream)) {
        release_stream(stream);
        return NULL;
    }
    return stream;
}
