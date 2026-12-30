static int next_sample(struct remote_cursor *p) {
    if (!p->configured || !p->inside || p->frame) return 1;
    p->bytes = p->width * p->height * 4;
    int fd = memfd_create("sandwich-cursor", MFD_CLOEXEC);
    if (fd < 0) return 0;
    if (ftruncate(fd, p->bytes)) { close(fd); return 0; }
    void *mapping = mmap(NULL, p->bytes, PROT_READ, MAP_SHARED, fd, 0);
    if (mapping == MAP_FAILED) { close(fd); return 0; }
    p->pixels = mapping;
    struct wl_shm_pool *pool = wl_shm_create_pool(p->client->shm, fd, p->bytes);
    close(fd);
    if (!pool) return 0;
    p->buffer = wl_shm_pool_create_buffer(pool, 0, p->width, p->height, 4*p->width, p->format);
    wl_shm_pool_destroy(pool);
    if (!p->buffer) return 0;
    p->captured_width = p->width;
    p->captured_height = p->height;
    p->captured_format = p->format;
    p->frame = ext_image_copy_capture_session_v1_create_frame(p->capture);
    if (!p->frame || ext_image_copy_capture_frame_v1_add_listener(p->frame, &frame_listener, p) < 0) return 0;
    ext_image_copy_capture_frame_v1_attach_buffer(p->frame, p->buffer);
    ext_image_copy_capture_frame_v1_damage_buffer(p->frame, 0, 0, p->width, p->height);
    ext_image_copy_capture_frame_v1_capture(p->frame);
    return wl_display_flush(p->client->display) >= 0 || errno == EAGAIN;
}

int cursor_read(struct remote_cursor *p, struct cursor_state *out) {
    if (p->failed) return -1;
    if (!client_sync(p->client) || p->failed || !p->client->mouse || !next_sample(p)) {
        p->failed = 1;
        return -1;
    }
    if (!p->observed || !p->serial) return 0;
    out->x = p->x; out->y = p->y;
    out->visible = p->inside && p->visible;
    if (out->serial != p->serial) {
        out->width = p->result_width; out->height = p->result_height;
        out->left = p->active_left; out->top = p->active_top;
        out->serial = p->serial;
        memcpy(out->rgba, p->rgba, 4 * out->width * out->height);
    }
    return 1;
}

void cursor_close(struct remote_cursor *p) {
    if (!p) return;
    drop_frame(p);
    if (p->capture) ext_image_copy_capture_session_v1_destroy(p->capture);
    if (p->cursor) ext_image_copy_capture_cursor_session_v1_destroy(p->cursor);
    if (p->source) ext_image_capture_source_v1_destroy(p->source);
    if (p->pointer) wl_pointer_destroy(p->pointer);
    client_close(p->client);
    free(p);
}

static int supported(struct client *c) {
    return c && c->source && c->copy && c->shm && c->mouse;
}
int cursor_supported(void) {
    struct client *c = connect_client(1);
    int ok = supported(c);
    client_close(c);
    return ok;
}

struct remote_cursor *cursor_open(const char *target) {
    struct remote_cursor *p = calloc(1, sizeof(*p));
    if (!p) return NULL;
    struct client *c = p->client = connect_client(1);
    if (!supported(c)) goto fail;
    struct wl_output *output = find_output(c, target);
    if (!output) goto fail;
    c->ready = 1;
    p->pointer = wl_seat_get_pointer(c->seat);
    p->source = ext_output_image_capture_source_manager_v1_create_source(c->source, output);
    if (!p->pointer || !p->source) goto fail;
    p->cursor = ext_image_copy_capture_manager_v1_create_pointer_cursor_session(c->copy, p->source, p->pointer);
    if (!p->cursor || ext_image_copy_capture_cursor_session_v1_add_listener(p->cursor, &events, p) < 0) goto fail;
    p->capture = ext_image_copy_capture_cursor_session_v1_get_capture_session(p->cursor);
    if (!p->capture || ext_image_copy_capture_session_v1_add_listener(p->capture, &constraints_listener, p) < 0) goto fail;
    if (wl_display_flush(c->display) < 0 && errno != EAGAIN) goto fail;
    return p;
fail:
    cursor_close(p);
    return NULL;
}
