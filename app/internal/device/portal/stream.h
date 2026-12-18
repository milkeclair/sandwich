#include <pipewire/pipewire.h>
#include <spa/param/video/format-utils.h>
#include <libyuv/convert_argb.h>
#include <libyuv/scale_argb.h>
#include <unistd.h>

typedef struct {
    struct pw_thread_loop *loop;
    struct pw_context *context;
    struct pw_core *core;
    struct pw_stream *stream;
    uint32_t node;
    struct pw_registry *registry;
    struct spa_hook listener, nodes, connection;
    struct spa_video_info_raw video;
    bool stopped;
} Screen;

static void removed(void *data, uint32_t id) {
    Screen *s = data;
    if (id == s->node) {
        s->stopped = true;
        pw_thread_loop_signal(s->loop, false);
    }
}

static void failed(void *data, uint32_t id, int seq, int res, const char *message) {
    Screen *s = data;
    if (id == PW_ID_CORE) {
        s->stopped = true;
        pw_thread_loop_signal(s->loop, false);
    }
}

static const struct pw_registry_events nodes = {
    .version = PW_VERSION_REGISTRY_EVENTS,
    .global_remove = removed,
};
static const struct pw_core_events connection = {
    .version = PW_VERSION_CORE_EVENTS,
    .error = failed,
};

static void state(void *data, enum pw_stream_state old, enum pw_stream_state next, const char *error) {
    Screen *s = data;
    if (next == PW_STREAM_STATE_ERROR || next == PW_STREAM_STATE_UNCONNECTED) {
        s->stopped = true;
        pw_thread_loop_signal(s->loop, false);
    }
}

static void format(void *data, uint32_t id, const struct spa_pod *param) {
    Screen *s = data;
    if (id != SPA_PARAM_Format) return;
    s->video = (struct spa_video_info_raw){0};
    if (param && spa_format_video_raw_parse(param, &s->video) < 0) {
        s->stopped = true;
        pw_thread_loop_signal(s->loop, false);
    }
}

static void ready(void *data) {
    Screen *s = data;
    pw_thread_loop_signal(s->loop, false);
}

static const struct pw_stream_events events = {
    .version = PW_VERSION_STREAM_EVENTS,
    .state_changed = state,
    .param_changed = format,
    .process = ready,
};

static void stop(Screen *s) {
    if (s->loop) pw_thread_loop_stop(s->loop);
    if (s->stream) pw_stream_destroy(s->stream);
    if (s->registry) pw_proxy_destroy((struct pw_proxy*)s->registry);
    if (s->core) pw_core_disconnect(s->core);
    if (s->context) pw_context_destroy(s->context);
    if (s->loop) pw_thread_loop_destroy(s->loop);
    free(s);
}

static Screen *start(int fd, uint32_t id) {
    Screen *s = calloc(1, sizeof(*s));
    if (!s) { close(fd); return NULL; }
    s->loop = pw_thread_loop_new("sandwich", NULL);
    if (s->loop) s->context = pw_context_new(pw_thread_loop_get_loop(s->loop), NULL, 0);
    if (!s->context) { close(fd); goto fail; }
    // connect_fd は失敗時にも渡されたファイル記述子を閉じる。
    s->core = pw_context_connect_fd(s->context, fd, NULL, 0);
    if (!s->core) goto fail;
    s->node = id;
    pw_core_add_listener(s->core, &s->connection, &connection, s);
    s->registry = pw_core_get_registry(s->core, PW_VERSION_REGISTRY, 0);
    if (!s->registry) goto fail;
    pw_registry_add_listener(s->registry, &s->nodes, &nodes, s);
    s->stream = pw_stream_new(s->core, "Sandwich", pw_properties_new(
        PW_KEY_MEDIA_TYPE, "Video", PW_KEY_MEDIA_CATEGORY, "Capture", NULL));
    if (!s->stream) goto fail;
    pw_stream_add_listener(s->stream, &s->listener, &events, s);
    uint8_t buf[1024];
    struct spa_pod_builder b = SPA_POD_BUILDER_INIT(buf, sizeof(buf));
    const struct spa_pod *params[] = {
        spa_pod_builder_add_object(&b, SPA_TYPE_OBJECT_Format, SPA_PARAM_EnumFormat,
            SPA_FORMAT_mediaType, SPA_POD_Id(SPA_MEDIA_TYPE_video),
            SPA_FORMAT_mediaSubtype, SPA_POD_Id(SPA_MEDIA_SUBTYPE_raw),
            SPA_FORMAT_VIDEO_format, SPA_POD_CHOICE_ENUM_Id(5, SPA_VIDEO_FORMAT_BGRx,
                SPA_VIDEO_FORMAT_BGRx, SPA_VIDEO_FORMAT_BGRA, SPA_VIDEO_FORMAT_RGBx, SPA_VIDEO_FORMAT_RGBA))
    };
    if (pw_stream_connect(s->stream, PW_DIRECTION_INPUT, id,
        PW_STREAM_FLAG_AUTOCONNECT | PW_STREAM_FLAG_MAP_BUFFERS | PW_STREAM_FLAG_DONT_RECONNECT,
        params, 1) < 0 || pw_thread_loop_start(s->loop) < 0) goto fail;
    return s;
fail:
    stop(s);
    return NULL;
}

static int copyFrame(Screen *s, struct spa_buffer *buffer, uint8_t *dst, int w, int h) {
    if (!buffer->n_datas) return -1;
    struct spa_data *d = &buffer->datas[0];
    if (!d->chunk || !d->chunk->size) return 0;
    uint32_t offset = d->chunk->offset;
    int stride = d->chunk->stride;
    uint32_t width = s->video.size.width, height = s->video.size.height;
    if (!width || !height || width > 8192 || height > 8192 || stride < (int)width*4) return -1;
    size_t bytes = (size_t)(height-1)*stride + width*4;
    if (!d->data || offset > d->maxsize || bytes > d->maxsize-offset || bytes > d->chunk->size) return -1;
    uint8_t *src = (uint8_t*)d->data + offset;
    if (ARGBScale(src, stride, width, height, dst, w*4, w, h, kFilterBilinear)) return -1;
    switch (s->video.format) {
    case SPA_VIDEO_FORMAT_BGRx:
    case SPA_VIDEO_FORMAT_BGRA:
        if (ABGRToARGB(dst, w*4, dst, w*4, w, h)) return -1;
        break;
    case SPA_VIDEO_FORMAT_RGBx:
    case SPA_VIDEO_FORMAT_RGBA:
        break;
    default: return -1;
    }
    return 1;
}

static int readFrame(Screen *s, uint8_t *pixels, int w, int h, int wait) {
    pw_thread_loop_lock(s->loop);
    struct timespec deadline;
    pw_thread_loop_get_time(s->loop, &deadline, (int64_t)wait * SPA_NSEC_PER_MSEC);
    int result = 0;
    while (!s->stopped) {
        struct pw_buffer *frame = pw_stream_dequeue_buffer(s->stream);
        if (frame) {
            // 描画が遅れた場合は残っている最新の画像だけを変換する。
            struct pw_buffer *next;
            while ((next = pw_stream_dequeue_buffer(s->stream))) {
                pw_stream_queue_buffer(s->stream, frame);
                frame = next;
            }
            result = copyFrame(s, frame->buffer, pixels, w, h);
            pw_stream_queue_buffer(s->stream, frame);
            if (result) break;
        }
        if (!wait || pw_thread_loop_timed_wait_full(s->loop, &deadline) < 0) break;
    }
    if (s->stopped) result = -1;
    pw_thread_loop_unlock(s->loop);
    return result;
}
