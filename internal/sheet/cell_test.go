package sheet

import (
	"strings"
	"testing"

	"github.com/Gorkem5/bihua/internal/glyph"
)

func testChar(t *testing.T) Char {
	t.Helper()
	gs, err := glyph.Parse(strings.NewReader(`
char 十 "ten"
  heng M 15 50 L 85 50
  shu  M 50 15 L 50 88
end
`))
	if err != nil {
		t.Fatal(err)
	}
	c, err := FromGlyph(gs[0])
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func render(c Char, g Grid, m Mode, upto int) string {
	var sb strings.Builder
	drawCell(&sb, 10, 10, 20, g, m, c, upto)
	return sb.String()
}

func TestParseGrid(t *testing.T) {
	for in, want := range map[string]Grid{"mi": GridMi, "TIAN": GridTian, "hui": GridHui, "": GridNone} {
		got, err := ParseGrid(in)
		if err != nil || got != want {
			t.Errorf("%q: %v %v", in, got, err)
		}
	}
	if _, err := ParseGrid("diamond"); err == nil {
		t.Error("expected error")
	}
}

func TestGridLines(t *testing.T) {
	c := testChar(t)
	count := func(g Grid) int { return strings.Count(render(c, g, ModeBlank, 0), "<line") }
	if count(GridNone) != 0 || count(GridTian) != 2 || count(GridMi) != 4 {
		t.Errorf("line counts: none=%d tian=%d mi=%d", count(GridNone), count(GridTian), count(GridMi))
	}
	// border + inner square
	if n := strings.Count(render(c, GridHui, ModeBlank, 0), "<rect"); n != 2 {
		t.Errorf("hui grid should have 2 rects, got %d", n)
	}
	if n := strings.Count(render(c, GridMi, ModeBlank, 0), "<rect"); n != 1 {
		t.Errorf("mi grid should only have the border rect, got %d", n)
	}
	if strings.Contains(render(c, GridNone, ModeStep, -3), "<path") {
		t.Error("negative step should draw nothing")
	}
}

func TestLabelPos(t *testing.T) {
	c := testChar(t)
	fr := frame{x: 10, y: 10, size: 20, ox: 11.6, oy: 11.6, scale: 0.168}

	// heng starts at the left and goes right: label goes above the start
	px := fr.ox + c.Strokes[0].P.Start.X*fr.scale
	py := fr.oy + c.Strokes[0].P.Start.Y*fr.scale
	lx, ly := labelPos(c.Strokes[0], fr)
	if ly >= py || lx > px {
		t.Errorf("heng label at (%.2f,%.2f), start (%.2f,%.2f)", lx, ly, px, py)
	}

	// shu starts at the top going down: label goes to the right of the start
	px = fr.ox + c.Strokes[1].P.Start.X*fr.scale
	lx, _ = labelPos(c.Strokes[1], fr)
	if lx <= px {
		t.Errorf("shu label x=%.2f, start x=%.2f", lx, px)
	}
}

func TestLabelStaysInCell(t *testing.T) {
	gs, _ := glyph.Parse(strings.NewReader("char 点\n dian M 0 0 L 20 20\n pie M 100 100 L 80 80\nend\n"))
	c, _ := FromGlyph(gs[0])
	fr := frame{x: 10, y: 10, size: 20, ox: 11.6, oy: 11.6, scale: 0.168}
	for i, s := range c.Strokes {
		lx, ly := labelPos(s, fr)
		if lx < fr.x || ly < fr.y || lx > fr.x+fr.size || ly > fr.y+fr.size {
			t.Errorf("stroke %d: label (%.2f, %.2f) outside the cell", i, lx, ly)
		}
	}
}

func TestModes(t *testing.T) {
	c := testChar(t)
	if n := strings.Count(render(c, GridNone, ModeRef, 0), "<path"); n != 2 {
		t.Errorf("ref paths = %d", n)
	}
	if n := strings.Count(render(c, GridNone, ModeStep, 1), "<path"); n != 1 {
		t.Errorf("step 1 paths = %d", n)
	}
	step2 := render(c, GridNone, ModeStep, 2)
	if strings.Count(step2, "<path") != 2 || !strings.Contains(step2, ">2</text>") {
		t.Errorf("step 2 output:\n%s", step2)
	}
	if strings.Contains(render(c, GridNone, ModeTrace, 0), "<text") {
		t.Error("trace cells should not be numbered")
	}
	if strings.Contains(render(c, GridNone, ModeBlank, 0), "<path") {
		t.Error("blank cell has ink")
	}
}
