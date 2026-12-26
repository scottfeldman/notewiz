#ifndef NOTEWIZ_SEQ_H
#define NOTEWIZ_SEQ_H

typedef struct nw_seq nw_seq;

typedef struct nw_port {
	int client;
	int port;
	char client_name[64];
	char port_name[64];
} nw_port;

int nw_seq_open(nw_seq **out);
void nw_seq_close(nw_seq *s);
int nw_seq_list(nw_seq *s, nw_port *buf, int max);
int nw_seq_connect(nw_seq *s, int client, int port);
int nw_seq_disconnect(nw_seq *s, int client, int port);
int nw_seq_poll(nw_seq *s, int timeout_ms);
int nw_seq_pending(nw_seq *s);
/* Returns 1 if an event was read, 0 if none, <0 on error.
   kind: 1 note-on, 2 note-off, 0 other */
int nw_seq_next(nw_seq *s, int *kind, int *channel, int *note, int *vel);

#endif
