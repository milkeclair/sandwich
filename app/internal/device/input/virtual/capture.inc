typedef struct ext_image_copy_capture_session_v1 capture_session;
typedef struct ext_image_copy_capture_cursor_session_v1 cursor_session;
typedef struct ext_image_copy_capture_frame_v1 cursor_frame;
struct remote_cursor {
    struct client *client;
    struct wl_pointer *pointer;
    struct ext_image_capture_source_v1 *source;
    cursor_session *cursor;
    capture_session *capture;
    cursor_frame *frame;
    struct wl_buffer *buffer;
    uint32_t *pixels;
    size_t bytes;
    uint32_t width, height, format, serial;
    int x, y, left, top, inside, format_ok, configured, failed;
    int active_left, active_top, visible, observed;
    uint32_t result_width, result_height;
    uint32_t captured_width, captured_height, captured_format;
    unsigned char rgba[256 * 256 * 4];
};

static void enter_cursor(void *data, cursor_session *s) {
    ((struct remote_cursor *)data)->observed = 1;
    ((struct remote_cursor *)data)->inside = 1;
}
static void leave_cursor(void *data, cursor_session *s) {
    ((struct remote_cursor *)data)->inside = 0;
}
static void position_cursor(void *data, cursor_session *s, int32_t x, int32_t y) {
    struct remote_cursor *p = data;
    p->x = x; p->y = y;
}
static void hotspot_cursor(void *data, cursor_session *s, int32_t x, int32_t y) {
    struct remote_cursor *p = data;
    p->left = x; p->top = y;
}
static const struct ext_image_copy_capture_cursor_session_v1_listener events = {
    enter_cursor, leave_cursor, position_cursor, hotspot_cursor
};

static void buffer_size(void *data, capture_session *s, uint32_t w, uint32_t h) {
    struct remote_cursor *p = data;
    p->width = w; p->height = h; p->configured = 0;
}
static void shm_format(void *data, capture_session *s, uint32_t format) {
    struct remote_cursor *p = data;
    if (format == WL_SHM_FORMAT_ARGB8888 || format == WL_SHM_FORMAT_ABGR8888) {
        p->format = format; p->format_ok = 1;
    }
}
static void dma_device(void *data, capture_session *s, struct wl_array *device) {}
static void dma_format(void *data, capture_session *s, uint32_t fmt, struct wl_array *mods) {}
static void constraints(void *data, capture_session *s) {
    struct remote_cursor *p = data;
    p->configured = p->format_ok && p->width && p->height && p->width <= 256 && p->height <= 256;
    p->format_ok = 0;
}
static void stopped_cursor(void *data, capture_session *s) {
    ((struct remote_cursor *)data)->failed = 1;
}
static const struct ext_image_copy_capture_session_v1_listener constraints_listener = {
    buffer_size, shm_format, dma_device, dma_format, constraints, stopped_cursor
};

static void drop_frame(struct remote_cursor *p) {
    if (p->frame) ext_image_copy_capture_frame_v1_destroy(p->frame);
    if (p->buffer) wl_buffer_destroy(p->buffer);
    if (p->pixels) munmap(p->pixels, p->bytes);
    p->frame = NULL; p->buffer = NULL; p->pixels = NULL;
}
static void transformed(void *data, cursor_frame *f, uint32_t t) {}
static void damage(void *data, cursor_frame *f, int32_t x, int32_t y, int32_t w, int32_t h) {}
static void presented(void *data, cursor_frame *f, uint32_t hi, uint32_t lo, uint32_t ns) {}
static void ready_cursor(void *data, cursor_frame *f) {
    struct remote_cursor *p = data;
    p->visible = 0;
    for (size_t i = 0; i < p->bytes / 4; i++) {
        uint32_t v = p->pixels[i], a = v >> 24;
        unsigned char *d = p->rgba + 4*i;
        int argb = p->captured_format == WL_SHM_FORMAT_ARGB8888;
        d[0] = (v >> (argb ? 16 : 0)) & 255;
        d[1] = (v >> 8) & 255;
        d[2] = (v >> (argb ? 0 : 16)) & 255;
        d[3] = a;
        if (a) p->visible = 1;
    }
    p->active_left = p->left; p->active_top = p->top;
    p->result_width = p->captured_width; p->result_height = p->captured_height;
    p->serial++;
    drop_frame(p);
}
static void failed_cursor(void *data, cursor_frame *f, uint32_t reason) {
    struct remote_cursor *p = data;
    if (reason != EXT_IMAGE_COPY_CAPTURE_FRAME_V1_FAILURE_REASON_BUFFER_CONSTRAINTS) p->failed = 1;
    drop_frame(p);
}
static const struct ext_image_copy_capture_frame_v1_listener frame_listener = {
    transformed, damage, presented, ready_cursor, failed_cursor
};
#include "sample.inc"
