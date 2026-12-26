#include "ft.h"

#include <ft2build.h>
#include FT_FREETYPE_H
#include <stdlib.h>

struct nw_ft {
	FT_Library lib;
	FT_Face face;
};

int nw_ft_open(nw_ft **out, const unsigned char *data, int len)
{
	nw_ft *f = calloc(1, sizeof(*f));
	if (!f)
		return -1;
	if (FT_Init_FreeType(&f->lib)) {
		free(f);
		return -1;
	}
	if (FT_New_Memory_Face(f->lib, data, len, 0, &f->face)) {
		FT_Done_FreeType(f->lib);
		free(f);
		return -1;
	}
	*out = f;
	return 0;
}

void nw_ft_close(nw_ft *f)
{
	if (!f)
		return;
	if (f->face)
		FT_Done_Face(f->face);
	if (f->lib)
		FT_Done_FreeType(f->lib);
	free(f);
}

int nw_ft_glyph(nw_ft *f, unsigned int rune, int px,
		unsigned char **bitmap, int *width, int *height, int *left, int *top, int *pitch)
{
	if (!f || !f->face)
		return -1;
	if (FT_Set_Pixel_Sizes(f->face, 0, (FT_UInt)px))
		return -1;
	if (FT_Load_Char(f->face, rune, FT_LOAD_RENDER))
		return -1;
	FT_GlyphSlot g = f->face->glyph;
	*bitmap = g->bitmap.buffer;
	*width = (int)g->bitmap.width;
	*height = (int)g->bitmap.rows;
	*left = g->bitmap_left;
	*top = g->bitmap_top;
	*pitch = g->bitmap.pitch;
	return 0;
}
