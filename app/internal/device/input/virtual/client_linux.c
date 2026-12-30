//go:build linux && !android && cgo

#define _GNU_SOURCE
#include <sys/mman.h>
#include <linux/input-event-codes.h>
#include <unistd.h>
#include <string.h>
#include <time.h>
#include <errno.h>
#include <poll.h>
#include <xkbcommon/xkbcommon.h>
#include "virtual.h"
#include "wlr.h"
#include "virtual.inc"
#include "wlr.inc"
#include "client.h"
#include "output.h"
#include "cursor.h"
#include "output.inc"
#include "cursor.inc"

struct output {
    uint32_t id;
    struct wl_output *handle;
    char *name;
    struct output *next;
};
struct client {
    struct wl_display *display;
    struct wl_registry *registry;
    struct wl_seat *seat;
    struct wl_shm *shm;
    struct ext_output_image_capture_source_manager_v1 *source;
    struct ext_image_copy_capture_manager_v1 *copy;
    int capturing, mouse;
    struct output *outputs;
    struct zwp_virtual_keyboard_manager_v1 *keys;
    struct zwlr_virtual_pointer_manager_v1 *buttons;
    struct zwp_virtual_keyboard_v1 *keyboard;
    struct zwlr_virtual_pointer_v1 *pointer;
    struct xkb_keymap *map;
    struct xkb_state *state;
    int ready, invalid;
};

#include "registry.inc"
#include "capture.inc"

static int keymap(struct client *c) {
    struct xkb_context *ctx = xkb_context_new(XKB_CONTEXT_NO_FLAGS);
    if (!ctx)
        return 0;
    struct xkb_rule_names rules = {.layout = "us"};
    c->map = xkb_keymap_new_from_names(ctx, &rules, XKB_KEYMAP_COMPILE_NO_FLAGS);
    xkb_context_unref(ctx);
    if (!c->map)
        return 0;
    c->state = xkb_state_new(c->map);
    if (!c->state)
        return 0;
    char *data = xkb_keymap_get_as_string(c->map, XKB_KEYMAP_FORMAT_TEXT_V1);
    if (!data)
        return 0;
    size_t n = strlen(data) + 1;
    int fd = memfd_create("sandwich-keymap", MFD_CLOEXEC);
    int ok = fd >= 0 && write(fd, data, n) == (ssize_t)n && lseek(fd, 0, SEEK_SET) == 0;
    if (ok)
        zwp_virtual_keyboard_v1_keymap(c->keyboard, WL_KEYBOARD_KEYMAP_FORMAT_XKB_V1, fd, n);
    if (fd >= 0)
        close(fd);
    free(data);
    return ok;
}

struct client *client_open(const char *target) {
    struct client *c = connect_client(0);
    if (!c || !c->keys || !c->buttons)
        goto fail;
    struct wl_output *selected = find_output(c, target);
    if (!selected)
        goto fail;
    c->ready = 1;
    c->pointer = zwlr_virtual_pointer_manager_v1_create_virtual_pointer_with_output(
        c->buttons, c->seat, selected);
    c->keyboard = zwp_virtual_keyboard_manager_v1_create_virtual_keyboard(c->keys, c->seat);
    if (!c->pointer || !c->keyboard || !keymap(c))
        goto fail;
    if (wl_display_roundtrip(c->display) < 0 || c->invalid)
        goto fail;
    return c;
fail:
    client_close(c);
    return NULL;
}

static uint32_t now(void) {
    struct timespec t;
    clock_gettime(CLOCK_MONOTONIC, &t);
    return t.tv_sec * 1000 + t.tv_nsec / 1000000;
}
int client_sync(struct client *c) {
    struct pollfd fd = {.fd = wl_display_get_fd(c->display), .events = POLLIN};
    if (wl_display_dispatch_pending(c->display) < 0)
        return 0;
    if (poll(&fd, 1, 0) < 0 || (fd.revents & (POLLERR | POLLHUP | POLLNVAL)))
        return 0;
    if ((fd.revents & POLLIN) && wl_display_dispatch(c->display) < 0)
        return 0;
    return !c->invalid;
}
int client_delta(struct client *c, int x, int y) {
    zwlr_virtual_pointer_v1_motion(c->pointer, now(), wl_fixed_from_int(x), wl_fixed_from_int(y));
    zwlr_virtual_pointer_v1_frame(c->pointer);
    return wl_display_flush(c->display) >= 0;
}
int client_move(struct client *c, int x, int y, int w, int h) {
    zwlr_virtual_pointer_v1_motion_absolute(c->pointer, now(), x, y, w, h);
    zwlr_virtual_pointer_v1_frame(c->pointer);
    return wl_display_flush(c->display) >= 0;
}
int client_button(struct client *c, int b, int down) {
    zwlr_virtual_pointer_v1_button(c->pointer, now(), b, down);
    zwlr_virtual_pointer_v1_frame(c->pointer);
    return wl_display_flush(c->display) >= 0;
}
int client_scroll(struct client *c, double amount) {
    zwlr_virtual_pointer_v1_axis(c->pointer, now(), WL_POINTER_AXIS_VERTICAL_SCROLL,
                                wl_fixed_from_double(amount));
    zwlr_virtual_pointer_v1_frame(c->pointer);
    return wl_display_flush(c->display) >= 0;
}
int client_wheel(struct client *c, int step) {
    zwlr_virtual_pointer_v1_axis_discrete(c->pointer, now(), WL_POINTER_AXIS_VERTICAL_SCROLL,
                                          wl_fixed_from_int(step * 10), step);
    zwlr_virtual_pointer_v1_frame(c->pointer);
    return wl_display_flush(c->display) >= 0;
}
int client_key(struct client *c, uint32_t symbol, int down) {
    // US 配列には変換・無変換のキーシンボルがない。
    if (symbol == XKB_KEY_Henkan_Mode || symbol == XKB_KEY_Muhenkan) {
        uint32_t key = symbol == XKB_KEY_Henkan_Mode ? KEY_HENKAN : KEY_MUHENKAN;
        zwp_virtual_keyboard_v1_key(c->keyboard, now(), key, down);
        return wl_display_flush(c->display) >= 0;
    }
    const xkb_keysym_t *syms;
    for (xkb_keycode_t k = 8; k <= xkb_keymap_max_keycode(c->map); k++) {
        if (xkb_keymap_key_get_syms_by_level(c->map, k, 0, 0, &syms) != 1 || *syms != symbol)
            continue;
        zwp_virtual_keyboard_v1_key(c->keyboard, now(), k - 8, down);
        if (xkb_state_update_key(c->state, k, down ? XKB_KEY_DOWN : XKB_KEY_UP))
            zwp_virtual_keyboard_v1_modifiers(
                c->keyboard, xkb_state_serialize_mods(c->state, XKB_STATE_MODS_DEPRESSED), 0, 0, 0);
        return wl_display_flush(c->display) >= 0;
    }
    return 0;
}
