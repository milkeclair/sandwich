#include <stdint.h>
struct client;
struct client *client_open(const char *);
void client_close(struct client *);
int client_sync(struct client *);
int client_delta(struct client *, int, int);
int client_move(struct client *, int, int, int, int);
int client_button(struct client *, int, int);
int client_key(struct client *, uint32_t, int);
int client_scroll(struct client *, double);
int client_wheel(struct client *, int);
struct remote_cursor;
struct remote_cursor *cursor_open(const char *);
void cursor_close(struct remote_cursor *);
int cursor_supported(void);
struct cursor_state {
    int x, y, left, top, visible;
    uint32_t width, height, serial;
    unsigned char rgba[256 * 256 * 4];
};
int cursor_read(struct remote_cursor *, struct cursor_state *);
