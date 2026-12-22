package glyph

import (
	"strings"
	"testing"
)

const sample = `
# two simple ones
char 十 "ten" strokes=2
  heng M 15 50 L 85 50
  shu  M 50 15 L 50 88
end

char 人
  pie M 50 15 Q 45 60 20 85   # left falling
  na  M 45 45 Q 60 70 82 85
end
`

func TestParse(t *testing.T) {
	gs, err := Parse(strings.NewReader(sample))
	if err != nil {
		t.Fatal(err)
	}
	if len(gs) != 2 {
		t.Fatalf("got %d glyphs", len(gs))
	}
	g := gs[0]
	if g.Char != '十' || g.Name != "ten" || g.Declared != 2 {
		t.Errorf("bad header: %+v", g)
	}
	if len(g.Strokes) != 2 || g.Strokes[1].Kind != "shu" {
		t.Errorf("bad strokes: %+v", g.Strokes)
	}
	if gs[1].Strokes[0].Path != "M 50 15 Q 45 60 20 85" {
		t.Errorf("trailing comment not stripped: %q", gs[1].Strokes[0].Path)
	}
}

func TestGeometry(t *testing.T) {
	gs, _ := Parse(strings.NewReader(sample))
	for _, g := range gs {
		for _, s := range g.Strokes {
			if _, err := s.Geometry(); err != nil {
				t.Errorf("%c %s: %v", g.Char, s.Kind, err)
			}
		}
	}
	bad := Stroke{Kind: "heng", Path: "L 1 2", Line: 7}
	if _, err := bad.Geometry(); err == nil {
		t.Error("expected error for path without M")
	}
}

func TestHashInName(t *testing.T) {
	gs, err := Parse(strings.NewReader("char 一 \"item #1\" # real comment\n heng M 10 50 L 90 50\nend\n"))
	if err != nil {
		t.Fatal(err)
	}
	if gs[0].Name != "item #1" {
		t.Errorf("name = %q", gs[0].Name)
	}
}

func TestParseErrors(t *testing.T) {
	cases := map[string]string{
		"junk before char": "hello\n",
		"stroke outside":   " heng M 0 0 L 1 1\n",
		"missing end":      "char 一\n heng M 0 0 L 1 1\n",
		"bad count":        "char 一 strokes=x\nend\n",
		"unterminated":     "char 一 \"abc\nend\n",
		"short stroke":     "char 一\n heng\nend\n",
	}
	for name, src := range cases {
		if _, err := Parse(strings.NewReader(src)); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}
