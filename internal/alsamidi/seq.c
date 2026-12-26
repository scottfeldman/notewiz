#include "seq.h"

#include <alsa/asoundlib.h>
#include <errno.h>
#include <poll.h>
#include <stdlib.h>
#include <string.h>

struct nw_seq {
	snd_seq_t *seq;
	int port;
	int npfds;
	struct pollfd *pfds;
	int connected_client;
	int connected_port;
};

int nw_seq_open(nw_seq **out)
{
	nw_seq *s = calloc(1, sizeof(*s));
	if (!s)
		return -1;
	if (snd_seq_open(&s->seq, "default", SND_SEQ_OPEN_INPUT, 0) < 0) {
		free(s);
		return -1;
	}
	snd_seq_set_client_name(s->seq, "notewiz");
	/* Subscribers share a source port, so LMMS or another synth can keep
	   the same keyboard while Notewiz listens. */
	s->port = snd_seq_create_simple_port(
		s->seq, "in",
		SND_SEQ_PORT_CAP_WRITE | SND_SEQ_PORT_CAP_SUBS_WRITE,
		SND_SEQ_PORT_TYPE_MIDI_GENERIC | SND_SEQ_PORT_TYPE_APPLICATION);
	if (s->port < 0) {
		snd_seq_close(s->seq);
		free(s);
		return -1;
	}
	snd_seq_nonblock(s->seq, 1);
	s->npfds = snd_seq_poll_descriptors_count(s->seq, POLLIN);
	s->pfds = calloc((size_t)s->npfds, sizeof(struct pollfd));
	if (!s->pfds) {
		snd_seq_close(s->seq);
		free(s);
		return -1;
	}
	snd_seq_poll_descriptors(s->seq, s->pfds, (unsigned int)s->npfds, POLLIN);
	s->connected_client = -1;
	s->connected_port = -1;
	*out = s;
	return 0;
}

void nw_seq_close(nw_seq *s)
{
	if (!s)
		return;
	if (s->seq)
		snd_seq_close(s->seq);
	free(s->pfds);
	free(s);
}

int nw_seq_list(nw_seq *s, nw_port *buf, int max)
{
	snd_seq_client_info_t *cinfo;
	snd_seq_port_info_t *pinfo;
	int n = 0;
	int self;

	if (!s || !buf || max <= 0)
		return 0;
	snd_seq_client_info_alloca(&cinfo);
	snd_seq_port_info_alloca(&pinfo);
	self = snd_seq_client_id(s->seq);

	snd_seq_client_info_set_client(cinfo, -1);
	while (snd_seq_query_next_client(s->seq, cinfo) >= 0) {
		int client = snd_seq_client_info_get_client(cinfo);
		const char *cname = snd_seq_client_info_get_name(cinfo);
		if (client == self || client == SND_SEQ_CLIENT_SYSTEM)
			continue;
		snd_seq_port_info_set_client(pinfo, client);
		snd_seq_port_info_set_port(pinfo, -1);
		while (snd_seq_query_next_port(s->seq, pinfo) >= 0) {
			unsigned int cap = snd_seq_port_info_get_capability(pinfo);
			unsigned int need = SND_SEQ_PORT_CAP_READ | SND_SEQ_PORT_CAP_SUBS_READ;
			if ((cap & need) != need)
				continue;
			if (n >= max)
				return n;
			buf[n].client = client;
			buf[n].port = snd_seq_port_info_get_port(pinfo);
			strncpy(buf[n].client_name, cname ? cname : "", sizeof(buf[n].client_name) - 1);
			strncpy(buf[n].port_name, snd_seq_port_info_get_name(pinfo),
				sizeof(buf[n].port_name) - 1);
			n++;
		}
	}
	return n;
}

int nw_seq_connect(nw_seq *s, int client, int port)
{
	if (!s)
		return -1;
	if (s->connected_client >= 0)
		snd_seq_disconnect_from(s->seq, s->port, s->connected_client, s->connected_port);
	if (snd_seq_connect_from(s->seq, s->port, client, port) < 0)
		return -1;
	s->connected_client = client;
	s->connected_port = port;
	return 0;
}

int nw_seq_disconnect(nw_seq *s, int client, int port)
{
	if (!s)
		return -1;
	if (snd_seq_disconnect_from(s->seq, s->port, client, port) < 0)
		return -1;
	if (s->connected_client == client && s->connected_port == port) {
		s->connected_client = -1;
		s->connected_port = -1;
	}
	return 0;
}

int nw_seq_poll(nw_seq *s, int timeout_ms)
{
	if (!s)
		return -1;
	int r = poll(s->pfds, (nfds_t)s->npfds, timeout_ms);
	if (r < 0 && errno == EINTR)
		return 0;
	return r;
}

int nw_seq_pending(nw_seq *s)
{
	if (!s)
		return 0;
	/* Events already pulled into the sequencer buffer do not wake poll(). */
	return snd_seq_event_input_pending(s->seq, 1);
}

int nw_seq_next(nw_seq *s, int *kind, int *channel, int *note, int *vel)
{
	snd_seq_event_t *ev = NULL;
	int r;

	if (!s)
		return -1;
	r = snd_seq_event_input(s->seq, &ev);
	if (r == -EAGAIN || r == -ENOSPC)
		return 0;
	if (r < 0 || !ev)
		return r < 0 ? r : 0;

	*kind = 0;
	*channel = 0;
	*note = 0;
	*vel = 0;
	switch (ev->type) {
	case SND_SEQ_EVENT_NOTEON:
		*channel = ev->data.note.channel;
		*note = ev->data.note.note;
		*vel = ev->data.note.velocity;
		*kind = (*vel == 0) ? 2 : 1;
		break;
	case SND_SEQ_EVENT_NOTEOFF:
		*channel = ev->data.note.channel;
		*note = ev->data.note.note;
		*vel = ev->data.note.velocity;
		*kind = 2;
		break;
	default:
		break;
	}
	return 1;
}
