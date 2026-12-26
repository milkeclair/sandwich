#pragma once

#include <freerdp/freerdp.h>
#include <freerdp/event.h>
#include <freerdp/gdi/gdi.h>
#include <freerdp/update.h>

typedef struct {
    rdpContext context;
    BOOL changed;
    UINT64 generation;
} DisplayContext;

static BOOL valid_size(UINT32 width, UINT32 height) {
    return width && height && width <= 8192 && height <= 8192;
}

static BOOL begin_frame(rdpContext *ctx) {
    HGDI_WND window = ctx->gdi->primary->hdc->hwnd;
    window->invalid->null = TRUE;
    window->ninvalid = 0;
    return TRUE;
}

static BOOL end_frame(rdpContext *ctx) {
    // Goが取得する前に変更のない描画が続いても、未取得の変更は残す。
    if (!ctx->gdi->primary->hdc->hwnd->invalid->null)
        ((DisplayContext*)ctx)->changed = TRUE;
    return TRUE;
}

static BOOL resize_frame(rdpContext *ctx) {
    UINT32 width = freerdp_settings_get_uint32(ctx->settings, FreeRDP_DesktopWidth);
    UINT32 height = freerdp_settings_get_uint32(ctx->settings, FreeRDP_DesktopHeight);
    rdp_update_lock(ctx->update);
    BOOL valid = valid_size(width, height);
    DisplayContext *display = (DisplayContext*)ctx;
    if (!valid || width != (UINT32)ctx->gdi->width || height != (UINT32)ctx->gdi->height) {
        display->generation++;
        if (valid) valid = gdi_resize(ctx->gdi, width, height);
        // gdi_resize内部で古い画面のEndPaintが呼ばれることがある。
        display->changed = FALSE;
    }
    rdp_update_unlock(ctx->update);
    return valid;
}

static BOOL start_display(freerdp *client) {
    rdpContext *ctx = client->context;
    if (!valid_size(freerdp_settings_get_uint32(ctx->settings, FreeRDP_DesktopWidth),
                    freerdp_settings_get_uint32(ctx->settings, FreeRDP_DesktopHeight)))
        return FALSE;
    if (!gdi_init(client, PIXEL_FORMAT_RGBA32))
        return FALSE;
    ((DisplayContext*)ctx)->changed = FALSE;
    ((DisplayContext*)ctx)->generation++;
    ctx->update->BeginPaint = begin_frame;
    ctx->update->EndPaint = end_frame;
    ctx->update->DesktopResize = resize_frame;
    return TRUE;
}

static void display_state(void *context, const StateChangedEventArgs *event) {
    rdpContext *ctx = context;
    if (!ctx->gdi || event->oldState != CONNECTION_STATE_ACTIVE ||
        event->newState != CONNECTION_STATE_CAPABILITIES_EXCHANGE_DEMAND_ACTIVE)
        return;

    // 同じ解像度に戻る場合も、更新前の画面とその入力は次の画面へ渡さない。
    rdp_update_lock(ctx->update);
    DisplayContext *display = (DisplayContext*)ctx;
    display->generation++;
    display->changed = FALSE;
    rdp_update_unlock(ctx->update);
}

static BOOL display_context(freerdp *client) {
    client->ContextSize = sizeof(DisplayContext);
    client->PostConnect = start_display;
    client->PostDisconnect = gdi_free;
    if (!freerdp_context_new(client)) return FALSE;
    if (PubSub_SubscribeStateChanged(client->context->pubSub, display_state) >= 0)
        return TRUE;
    freerdp_context_free(client);
    return FALSE;
}

static rdpGdi *take_frame(rdpContext *ctx) {
    DisplayContext *display = (DisplayContext*)ctx;
    rdpGdi *gdi = ctx->gdi;
    if (!freerdp_is_active_state(ctx) || !display->changed || !gdi || !gdi->primary_buffer ||
        !valid_size(gdi->width, gdi->height) || gdi->stride < 4U * gdi->width ||
        gdi->stride > 4U * 8192)
        return NULL;
    display->changed = FALSE;
    return gdi;
}
