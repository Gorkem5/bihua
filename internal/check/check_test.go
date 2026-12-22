package check

import (
	"os"
	"strings"
	"testing"

	"github.com/Gorkem5/bihua/internal/glyph"
)

func parse(t *testing.T, src string) []glyph.Glyph {
	t.Helper()
	gs, err := glyph.Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	return gs
}

func TestShippedExamplesClean(t *testing.T) {
	f, err := os.Open("../../examples/basic.glyphs")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	gs, err := glyph.Parse(f)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range Glyphs(gs) {
		t.Errorf("%c line %d: %s %s", p.Char, p.Line, p.Sev, p.Msg)
	}
}

func TestProblems(t *testing.T) {
	gs := parse(t, `
char 一 strokes=2
  heng M 10 50 L 90 50
end
char 二
  henng M 10 30 L 90 30
  heng M 10 60 L 120 60
  heng M 5 5 L 5 6
end
char 空
end
char 一
  heng M 10 50 L 90 50
end
char 十
  heng M 10 50 L 90 50
  shu  M 50 10 L 50
end
`)
	ps := Glyphs(gs)
	want := []string{
		"header says 2 strokes but there are 1",
		`unknown stroke name "henng"`,
		"leaves the 0..100 box",
		"very short",
		"no strokes",
		"defined twice",
		"not enough numbers",
	}
	for _, w := range want {
		found := false
		for _, p := range ps {
			if strings.Contains(p.Msg, w) {
				found = true
			}
		}
		if !found {
			t.Errorf("missing problem %q in %+v", w, ps)
		}
	}
	if !HasErrors(ps) {
		t.Error("HasErrors should be true")
	}
}

func TestWarningsOnly(t *testing.T) {
	ps := Glyphs(parse(t, "char 丶\n dian M 50 50 L 51 51\nend\n"))
	if len(ps) != 1 || ps[0].Sev != Warning || HasErrors(ps) {
		t.Errorf("got %+v", ps)
	}
}
