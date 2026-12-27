//go:build freerdp && cgo && freerdp_static

package paint

/*
#include <freerdp/freerdp.h>
#include <stdlib.h>

// 通信を行わない静的リンク試験で入力コールバックを呼び出す。
extern BOOL rdp_client_transition_to_state(rdpRdp*, CONNECTION_STATE);
typedef struct {
    UINT32 count;
    UINT16 flags, x, y;
    UINT8 key;
} Record;

static BOOL keyboard(rdpInput *input, UINT16 flags, UINT8 code) {
    Record *r = input->param1;
    r->count++;
    r->flags = flags;
    r->key = code;
    return TRUE;
}

static BOOL pointer_event(rdpInput *input, UINT16 flags, UINT16 x, UINT16 y) {
    Record *r = input->param1;
    r->count++;
    r->flags = flags;
    r->x = x;
    r->y = y;
    return TRUE;
}

static BOOL set_active(freerdp *client, BOOL active) {
    const CONNECTION_STATE state = active ? CONNECTION_STATE_ACTIVE :
        CONNECTION_STATE_CAPABILITIES_EXCHANGE_DEMAND_ACTIVE;
    return rdp_client_transition_to_state(client->context->rdp, state);
}

static Record *record_input(freerdp *client) {
    rdpContext *ctx = client->context;
    if (!rdp_client_transition_to_state(ctx->rdp, CONNECTION_STATE_ACTIVE)) return NULL;
    Record *r = calloc(1, sizeof(Record));
    if (!r) return NULL;
    ctx->input->param1 = r;
    ctx->input->KeyboardEvent = keyboard;
    ctx->input->MouseEvent = pointer_event;
    return r;
}
*/
import "C"

import "unsafe"

// Record はテスト接続がFreeRDPに渡した最後の入力を保持する。
type Record struct{ data *C.Record }

// Listen は対象のテスト接続だけの入力を記録する。
func Listen(instance unsafe.Pointer) *Record {
	data := C.record_input((*C.freerdp)(instance))
	if data == nil {
		return nil
	}
	return &Record{data: data}
}

// Close は記録領域を解放する。
func (r *Record) Close() { C.free(unsafe.Pointer(r.data)) }

// Count は入力の回数を返す。
func (r *Record) Count() int { return int(r.data.count) }

// Mouse はボタンと座標を返す。
func (r *Record) Mouse() [3]int { return [3]int{int(r.data.flags), int(r.data.x), int(r.data.y)} }

// Key は修飾フラグとスキャンコードを返す。
func (r *Record) Key() [2]int { return [2]int{int(r.data.flags), int(r.data.key)} }

// SetActive は再アクティブ化に入った、または完了した FreeRDP の接続状態を再現する。
func SetActive(instance unsafe.Pointer, active bool) bool {
	var value C.BOOL
	if active {
		value = 1
	}

	return C.set_active((*C.freerdp)(instance), value) != 0
}
