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

static void capabilities(void *data, struct wl_seat *seat, uint32_t flags) {
    struct client *c = data;
    c->mouse = (flags & WL_SEAT_CAPABILITY_POINTER) != 0;
}
static const struct wl_seat_listener seats = {.capabilities = capabilities};

static void global(void *p, struct wl_registry *r, uint32_t id, const char *type,
                   uint32_t version) {
    struct client *c = p;
    if (c->capturing && !strcmp(type, "ext_output_image_capture_source_manager_v1") && !c->source) {
        c->source = wl_registry_bind(r, id, &ext_output_image_capture_source_manager_v1_interface, 1);
    } else if (c->capturing && !strcmp(type, "ext_image_copy_capture_manager_v1") && !c->copy) {
        c->copy = wl_registry_bind(r, id, &ext_image_copy_capture_manager_v1_interface, 1);
    } else if (c->capturing && !strcmp(type, "wl_shm") && !c->shm) {
        c->shm = wl_registry_bind(r, id, &wl_shm_interface, 1);
    } else if (!strcmp(type, "wl_output")) {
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
        if (c->capturing && c->seat)
            wl_seat_add_listener(c->seat, &seats, c);
    } else if (!c->capturing && !strcmp(type, "zwp_virtual_keyboard_manager_v1") && !c->keys) {
        c->keys = wl_registry_bind(r, id, &zwp_virtual_keyboard_manager_v1_interface, 1);
    } else if (!c->capturing && !strcmp(type, "zwlr_virtual_pointer_manager_v1") && version >= 2 && !c->buttons) {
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
    if (c->source) ext_output_image_capture_source_manager_v1_destroy(c->source);
    if (c->copy) ext_image_copy_capture_manager_v1_destroy(c->copy);
    if (c->shm) wl_shm_destroy(c->shm);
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

static struct client *connect_client(int capturing) {
    struct client *c = calloc(1, sizeof(*c));
    if (!c)
        return NULL;
    c->capturing = capturing;
    c->display = wl_display_connect(NULL);
    if (!c->display)
        goto fail;
    c->registry = wl_display_get_registry(c->display);
    if (!c->registry || wl_registry_add_listener(c->registry, &registry, c) < 0)
        goto fail;
    if (wl_display_roundtrip(c->display) < 0 || wl_display_roundtrip(c->display) < 0)
        goto fail;
    if (c->invalid || !c->seat)
        goto fail;
    return c;
fail:
    client_close(c);
    return NULL;
}

static struct wl_output *find_output(struct client *c, const char *target) {
    struct wl_output *selected = NULL;
    for (struct output *m = c->outputs; m; m = m->next) {
        if ((*target && m->name && !strcmp(target, m->name)) || (!*target && !c->outputs->next))
            selected = m->handle;
    }
    return selected;
}
