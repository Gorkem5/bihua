package glyph

import (
	"os"
	"testing"
)

// the shipped sample files should always load cleanly
func TestExamplesLoad(t *testing.T) {
	f, err := os.Open("../../examples/basic.glyphs")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	gs, err := Parse(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(gs) < 10 {
		t.Fatalf("only %d glyphs", len(gs))
	}
	for _, g := range gs {
		if g.Declared != 0 && g.Declared != len(g.Strokes) {
			t.Errorf("%c: declared %d strokes, has %d", g.Char, g.Declared, len(g.Strokes))
		}
		for i, s := range g.Strokes {
			p, err := s.Geometry()
			if err != nil {
				t.Errorf("%c stroke %d: %v", g.Char, i+1, err)
				continue
			}
			lo, hi := p.Bounds()
			if lo.X < 0 || lo.Y < 0 || hi.X > 100 || hi.Y > 100 {
				t.Errorf("%c stroke %d leaves the box: %v %v", g.Char, i+1, lo, hi)
			}
		}
	}
}
