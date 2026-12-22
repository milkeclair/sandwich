//go:build freerdp && cgo

package rdp

/*
#include <freerdp/freerdp.h>
#include <winpr/synch.h>

static BOOL poll_display(rdpContext *ctx) {
    HANDLE events[64];
    if (freerdp_shall_disconnect_context(ctx)) return FALSE;
    DWORD count = freerdp_get_event_handles(ctx, events, ARRAYSIZE(events));
    if (!count || count > ARRAYSIZE(events)) return FALSE;
    // 静止画面でも入力や中止を処理できるよう、待機は60fpsの1フレーム以内にする。
    DWORD result = WaitForMultipleObjects(count, events, FALSE, 16);
    if (result == WAIT_TIMEOUT) return TRUE;
    if (result >= WAIT_OBJECT_0 + count) return FALSE;
    return freerdp_check_event_handles(ctx) && !freerdp_shall_disconnect_context(ctx);
}
*/
import "C"

import "context"

// Poll は接続を所有するgoroutineで描画や通信のイベントを処理する。
func (client *Client) Poll(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if client.instance == nil || !client.connected || client.stream == nil {
		return ErrStream
	}
	active := C.poll_display(client.instance.context)
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case <-client.stream.stopped:
		return ErrStream
	default:
	}
	if active == 0 {
		return ErrStream
	}
	display := client.instance.context
	C.rdp_update_lock(display.update)
	defer C.rdp_update_unlock(display.update)
	if C.freerdp_is_active_state(display) != 0 {
		_, err := client.syncDisplay()
		return err
	}
	return nil
}
