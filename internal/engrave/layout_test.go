package engrave

import (
	"testing"

	"github.com/sfeldma/notewiz/internal/score"
)

func TestLayoutHasStavesAndNotes(t *testing.T) {
	sc := score.Build(100, 4, 4, score.DemoEvents(), 32)
	lay := LayoutScore(sc, Options{Width: 1000, Staff: 9, ShowCursor: true, Cursor: 8})
	if lay.Height < 100 {
		t.Fatalf("height %v", lay.Height)
	}
	glyphs, lines := 0, 0
	for _, op := range lay.Ops {
		switch op.Kind {
		case OpGlyph:
			glyphs++
		case OpLine:
			lines++
		}
	}
	if glyphs < 10 {
		t.Fatalf("too few glyphs: %d", glyphs)
	}
	if lines < 10 {
		t.Fatalf("too few staff lines: %d", lines)
	}
}
