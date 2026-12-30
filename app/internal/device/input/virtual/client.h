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
