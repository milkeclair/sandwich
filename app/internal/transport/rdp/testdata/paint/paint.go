//go:build freerdp && cgo && freerdp_static

// Package paint は接続先なしでFreeRDPの描画コールバックを実行する。
package paint

/*
#cgo pkg-config: freerdp3
#include <freerdp/freerdp.h>
#include <freerdp/gdi/gdi.h>
#include <freerdp/gdi/region.h>

// 接続時のキャッシュ初期化は公開APIにないため、静的リンクの描画試験だけで呼ぶ。
extern BOOL cache_resize(rdpContext *context);
static BOOL resize(freerdp *client, UINT32 w, UINT32 h) {
    rdpContext *ctx = client->context;
    if (!freerdp_settings_set_uint32(ctx->settings, FreeRDP_DesktopWidth, w) ||
        !freerdp_settings_set_uint32(ctx->settings, FreeRDP_DesktopHeight, h))
        return FALSE;
    return ctx->gdi ? ctx->update->DesktopResize(ctx) : (cache_resize(ctx) && client->PostConnect(client));
}

static BOOL draw(freerdp *client, BYTE red, BOOL change) {
    rdpContext *ctx = client->context;
    rdpGdi *gdi = ctx->gdi;
    if (!ctx->update->BeginPaint(ctx)) return FALSE;
    if (change) {
        BYTE* pixel = gdi->primary_buffer + gdi->stride + 4;
        UINT32 color = FreeRDPGetColor(gdi->dstFormat, red, 23, 80, 255);
        if (!FreeRDPWriteColor(pixel, gdi->dstFormat, color) ||
            !gdi_InvalidateRegion(gdi->primary->hdc, 1, 1, 1, 1))
            return FALSE;
    }
    return ctx->update->EndPaint(ctx);
}
*/
import "C"

import "unsafe"

// Resize は初回のみPostConnectを呼ぶ。
func Resize(instance unsafe.Pointer, width, height uint32) bool {
	return C.resize((*C.freerdp)(instance), C.UINT32(width), C.UINT32(height)) != 0
}

// Draw は1画素の更新を通知する。
func Draw(instance unsafe.Pointer, red byte) bool {
	return C.draw((*C.freerdp)(instance), C.BYTE(red), 1) != 0
}

// Idle は更新のないフレームを通知する。
func Idle(instance unsafe.Pointer) bool {
	return C.draw((*C.freerdp)(instance), 0, 0) != 0
}
