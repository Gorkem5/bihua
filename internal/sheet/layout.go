package sheet

import (
	"fmt"
	"html"
	"strings"
)

type Options struct {
	Grid   Grid
	Cols   int     // cells per row
	CellMM float64 // cell edge
	Trace  int     // faint trace cells after the stroke-by-stroke ones
	PageW  float64 // mm
	PageH  float64
	Margin float64
	Title  string
}

func DefaultOptions() Options {
	return Options{
		Grid:   GridMi,
		Cols:   8,
		CellMM: 20,
		Trace:  4,
		PageW:  210,
		PageH:  297,
		Margin: 12,
		Title:  "Stroke order practice",
	}
}

const (
	headerH  = 9.0 // page title
	captionH = 6.0 // line above each character block
)

type cellSpec struct {
	mode Mode
	upto int
}

func (o Options) validate() error {
	if o.Cols < 1 {
		return fmt.Errorf("need at least 1 column")
	}
	if o.CellMM <= 0 {
		return fmt.Errorf("cell size must be positive")
	}
	if o.Trace < 0 {
		return fmt.Errorf("trace count can't be negative")
	}
	if float64(o.Cols)*o.CellMM+2*o.Margin > o.PageW {
		return fmt.Errorf("%d cells of %.1fmm don't fit on a %.0fmm wide page", o.Cols, o.CellMM, o.PageW)
	}
	if o.PageH-2*o.Margin-headerH < captionH+o.CellMM {
		return fmt.Errorf("page is too short for even one row")
	}
	return nil
}

// cellsFor lists the cells of one character block, not yet padded to a full row.
func cellsFor(c Char, o Options) []cellSpec {
	cells := []cellSpec{{ModeRef, 0}}
	for k := 1; k <= len(c.Strokes); k++ {
		cells = append(cells, cellSpec{ModeStep, k})
	}
	for i := 0; i < o.Trace; i++ {
		cells = append(cells, cellSpec{ModeTrace, 0})
	}
	for len(cells)%o.Cols != 0 {
		cells = append(cells, cellSpec{ModeBlank, 0})
	}
	return cells
}

// Render lays the characters out and returns one SVG document per page.
func Render(chars []Char, o Options) ([]string, error) {
	if err := o.validate(); err != nil {
		return nil, err
	}
	if len(chars) == 0 {
		return nil, fmt.Errorf("nothing to draw")
	}

	top := o.Margin + headerH
	bottom := o.PageH - o.Margin
	left := (o.PageW - float64(o.Cols)*o.CellMM) / 2

	var pages []*strings.Builder
	var sb *strings.Builder
	y := top
	newPage := func() {
		sb = &strings.Builder{}
		pages = append(pages, sb)
		y = top
	}
	newPage()

	for _, c := range chars {
		if len(c.Strokes) == 0 {
			return nil, fmt.Errorf("%c has no strokes", c.Rune)
		}
		cells := cellsFor(c, o)
		rows := len(cells) / o.Cols
		need := captionH + float64(rows)*o.CellMM
		// keep a block together if it can fit on one page at all
		if y+need > bottom && need <= bottom-top && y > top {
			newPage()
		}
		for r := 0; r < rows; r++ {
			h := o.CellMM
			if r == 0 {
				h += captionH
			}
			if y+h > bottom {
				newPage()
			}
			if r == 0 {
				caption(sb, left, y, c)
				y += captionH
			}
			for k := 0; k < o.Cols; k++ {
				cs := cells[r*o.Cols+k]
				drawCell(sb, left+float64(k)*o.CellMM, y, o.CellMM, o.Grid, cs.mode, c, cs.upto)
			}
			y += o.CellMM
		}
		y += 2 // small gap between blocks
	}

	out := make([]string, len(pages))
	for i, p := range pages {
		out[i] = wrap(p.String(), o, i+1, len(pages))
	}
	return out, nil
}

func caption(sb *strings.Builder, x, y float64, c Char) {
	var kinds []string
	for _, s := range c.Strokes {
		kinds = append(kinds, s.Kind)
	}
	text := fmt.Sprintf("%c", c.Rune)
	if c.Name != "" {
		text += "  " + c.Name
	}
	noun := "strokes"
	if len(c.Strokes) == 1 {
		noun = "stroke"
	}
	text += fmt.Sprintf(" - %d %s: %s", len(c.Strokes), noun, strings.Join(kinds, " "))
	fmt.Fprintf(sb, `<text x="%s" y="%s" font-size="3.6" font-family="'Noto Sans CJK SC', 'Noto Sans CJK JP', sans-serif" fill="#333">%s</text>`+"\n",
		f(x), f(y+captionH-1.6), html.EscapeString(text))
}

func wrap(body string, o Options, page, total int) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, `<?xml version="1.0" encoding="UTF-8"?>`+"\n")
	fmt.Fprintf(&sb, `<svg xmlns="http://www.w3.org/2000/svg" width="%smm" height="%smm" viewBox="0 0 %s %s">`+"\n",
		f(o.PageW), f(o.PageH), f(o.PageW), f(o.PageH))
	fmt.Fprintf(&sb, `<rect width="%s" height="%s" fill="white"/>`+"\n", f(o.PageW), f(o.PageH))
	fmt.Fprintf(&sb, `<text x="%s" y="%s" font-size="5" font-family="sans-serif" fill="#222">%s</text>`+"\n",
		f(o.Margin), f(o.Margin+4), html.EscapeString(o.Title))
	fmt.Fprintf(&sb, `<text x="%s" y="%s" font-size="3" font-family="sans-serif" fill="#888" text-anchor="end">%d / %d</text>`+"\n",
		f(o.PageW-o.Margin), f(o.PageH-o.Margin/2), page, total)
	sb.WriteString(body)
	sb.WriteString("</svg>\n")
	return sb.String()
}
