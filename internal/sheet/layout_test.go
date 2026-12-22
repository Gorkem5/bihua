package sheet

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/Gorkem5/bihua/internal/glyph"
)

func chars(t *testing.T, n int) []Char {
	t.Helper()
	var out []Char
	c := testChar(t)
	for i := 0; i < n; i++ {
		out = append(out, c)
	}
	return out
}

func wellFormed(t *testing.T, doc string) {
	t.Helper()
	d := xml.NewDecoder(strings.NewReader(doc))
	for {
		_, err := d.Token()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return
			}
			t.Fatalf("bad xml: %v", err)
		}
	}
}

func TestRenderOnePage(t *testing.T) {
	pages, err := Render(chars(t, 2), DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) != 1 {
		t.Fatalf("got %d pages", len(pages))
	}
	wellFormed(t, pages[0])
	// 十 has 2 strokes: ref + 2 steps + 4 trace = 7, padded to 8 per char
	if n := strings.Count(pages[0], "<rect x="); n != 16 {
		t.Errorf("expected 16 cells, got %d", n)
	}
	if !strings.Contains(pages[0], "1 / 1") {
		t.Error("page counter missing")
	}
}

func TestRenderPaginates(t *testing.T) {
	o := DefaultOptions()
	pages, err := Render(chars(t, 30), o)
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) < 2 {
		t.Fatalf("expected several pages, got %d", len(pages))
	}
	for i, p := range pages {
		wellFormed(t, p)
		if !strings.Contains(p, fmt.Sprintf("%d / %d", i+1, len(pages))) {
			t.Errorf("page %d has no total", i+1)
		}
	}
}

func TestRowWraps(t *testing.T) {
	// 3 columns: ref + 2 steps + 4 trace = 7 cells -> 3 rows
	o := DefaultOptions()
	o.Cols = 3
	pages, err := Render(chars(t, 1), o)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(pages[0], "<rect x="); n != 9 {
		t.Errorf("expected 9 cells, got %d", n)
	}
}

func TestCaptionSingular(t *testing.T) {
	gs, _ := glyph.Parse(strings.NewReader("char 一 \"one\"\n heng M 12 50 L 88 50\nend\n"))
	c, _ := FromGlyph(gs[0])
	pages, err := Render([]Char{c}, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(pages[0], "1 stroke:") {
		t.Error("expected singular caption")
	}
}

func TestValidate(t *testing.T) {
	bad := []func(*Options){
		func(o *Options) { o.Cols = 0 },
		func(o *Options) { o.CellMM = 0 },
		func(o *Options) { o.Cols = 20 },
		func(o *Options) { o.Trace = -1 },
		func(o *Options) { o.PageH = 40 },
	}
	for i, mod := range bad {
		o := DefaultOptions()
		mod(&o)
		if _, err := Render(chars(t, 1), o); err == nil {
			t.Errorf("case %d: expected error", i)
		}
	}
	if _, err := Render(nil, DefaultOptions()); err == nil {
		t.Error("empty input should fail")
	}
}

func TestNoStrokes(t *testing.T) {
	gs, _ := glyph.Parse(strings.NewReader("char 空\nend\n"))
	c, _ := FromGlyph(gs[0])
	if _, err := Render([]Char{c}, DefaultOptions()); err == nil {
		t.Error("expected error for glyph with no strokes")
	}
}

func TestCaptionEscaped(t *testing.T) {
	c := testChar(t)
	c.Name = "a<b & c"
	pages, err := Render([]Char{c}, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	wellFormed(t, pages[0])
}
