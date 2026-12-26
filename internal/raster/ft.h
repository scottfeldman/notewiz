#ifndef NOTEWIZ_FT_H
#define NOTEWIZ_FT_H

typedef struct nw_ft nw_ft;

int nw_ft_open(nw_ft **out, const unsigned char *data, int len);
void nw_ft_close(nw_ft *f);
/* Renders one glyph. Returns 0 on success. Bitmap is 8-bit alpha, owned by f. */
int nw_ft_glyph(nw_ft *f, unsigned int rune, int px,
		unsigned char **bitmap, int *width, int *height, int *left, int *top, int *pitch);

#endif
