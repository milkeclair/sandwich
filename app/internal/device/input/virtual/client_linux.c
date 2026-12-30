//go:build linux && !android && cgo

#define _GNU_SOURCE
#include <sys/mman.h>
#include <linux/input-event-codes.h>
#include <unistd.h>
#include <string.h>
#include <time.h>
#include <poll.h>
#include <xkbcommon/xkbcommon.h>
#include "virtual.h"
#include "wlr.h"
#include "virtual.inc"
#include "wlr.inc"
#include "client.h"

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
    struct output *outputs;
    struct zwp_virtual_keyboard_manager_v1 *keys;
    struct zwlr_virtual_pointer_manager_v1 *buttons;
    struct zwp_virtual_keyboard_v1 *keyboard;
    struct zwlr_virtual_pointer_v1 *pointer;
    struct xkb_keymap *map;
    struct xkb_state *state;
    int ready, invalid;
};

static void geometry(void *p, struct wl_output *o, int x, int y, int w, int h, int sub,
                     const char *make, const char *model, int t) {}
static void mode(void *p, struct wl_output *o, uint32_t f, int w, int h, int rate) {}
static void done(void *p, struct wl_output *o) {}
static void scale(void *p, struct wl_output *o, int factor) {}
static void description(void *p, struct wl_output *o, const char *s) {}
static void name(void *p, struct wl_output *o, const char *s) {
    struct output *m = p;
    free(m->name);
    m->name = strdup(s);
}
static const struct wl_output_listener listener = {geometry, mode, done, scale, name, description};

static void global(void *p, struct wl_registry *r, uint32_t id, const char *type,
                   uint32_t version) {
    struct client *c = p;
    if (!strcmp(type, "wl_output")) {
        if (version < 4 || c->ready) {
            c->invalid = 1;
            return;
        }
        struct output *m = calloc(1, sizeof(*m));
        if (!m) {
            c->invalid = 1;
            return;
        }
        m->id = id;
        m->next = c->outputs;
        c->outputs = m;
        m->handle = wl_registry_bind(r, id, &wl_output_interface, 4);
        if (!m->handle || wl_output_add_listener(m->handle, &listener, m) < 0)
            c->invalid = 1;
    } else if (!strcmp(type, "wl_seat")) {
        if (c->seat) {
            c->invalid = 1;
            return;
        }
        c->seat = wl_registry_bind(r, id, &wl_seat_interface, 1);
    } else if (!strcmp(type, "zwp_virtual_keyboard_manager_v1") && !c->keys) {
        c->keys = wl_registry_bind(r, id, &zwp_virtual_keyboard_manager_v1_interface, 1);
    } else if (!strcmp(type, "zwlr_virtual_pointer_manager_v1") && version >= 2 && !c->buttons) {
        c->buttons = wl_registry_bind(r, id, &zwlr_virtual_pointer_manager_v1_interface, 2);
    }
}
static void removed(void *p, struct wl_registry *r, uint32_t id) {
    struct client *c = p;
    for (struct output *m = c->outputs; m; m = m->next)
        if (id == m->id)
            c->invalid = 1;
}
static const struct wl_registry_listener registry = {global, removed};

void client_close(struct client *c) {
    if (!c)
        return;
    if (c->keyboard)
        zwp_virtual_keyboard_v1_destroy(c->keyboard);
    if (c->pointer)
        zwlr_virtual_pointer_v1_destroy(c->pointer);
    if (c->keys)
        zwp_virtual_keyboard_manager_v1_destroy(c->keys);
    if (c->buttons)
        zwlr_virtual_pointer_manager_v1_destroy(c->buttons);
    if (c->seat)
        wl_seat_destroy(c->seat);
    while (c->outputs) {
        struct output *m = c->outputs;
        c->outputs = m->next;
        if (m->handle)
            wl_output_release(m->handle);
        free(m->name);
        free(m);
    }
    if (c->registry)
        wl_registry_destroy(c->registry);
    if (c->display) {
        wl_display_flush(c->display);
        wl_display_disconnect(c->display);
    }
    xkb_state_unref(c->state);
    xkb_keymap_unref(c->map);
    free(c);
}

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
    struct client *c = calloc(1, sizeof(*c));
    if (!c)
        return NULL;
    c->display = wl_display_connect(NULL);
    if (!c->display)
        goto fail;
    c->registry = wl_display_get_registry(c->display);
    if (!c->registry || wl_registry_add_listener(c->registry, &registry, c) < 0)
        goto fail;
    if (wl_display_roundtrip(c->display) < 0 || wl_display_roundtrip(c->display) < 0)
        goto fail;
    if (c->invalid || !c->seat || !c->keys || !c->buttons)
        goto fail;
    struct wl_output *selected = NULL;
    for (struct output *m = c->outputs; m; m = m->next) {
        if ((*target && m->name && !strcmp(target, m->name)) || (!*target && !c->outputs->next))
            selected = m->handle;
    }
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
