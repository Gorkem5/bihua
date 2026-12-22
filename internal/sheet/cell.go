package sheet

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/Gorkem5/bihua/internal/glyph"
	"github.com/Gorkem5/bihua/internal/path"
)

type Grid int

const (
	GridNone Grid = iota
	GridTian      // cross
	GridMi        // cross + diagonals
	GridHui       // inner square + cross
)

func ParseGrid(s string) (Grid, error) {
	switch strings.ToLower(s) {
	case "none", "":
		return GridNone, nil
	case "tian":
		return GridTian, nil
	case "mi":
		return GridMi, nil
	case "hui":
		return GridHui, nil
	}
	return GridNone, fmt.Errorf("unknown grid %q (none, tian, mi, hui)", s)
}

type Stroke struct {
	Kind string
	P    path.Path
}

type Char struct {
	Rune    rune
	Name    string
	Strokes []Stroke
}

// FromGlyph parses the path data of every stroke.
func FromGlyph(g glyph.Glyph) (Char, error) {
	c := Char{Rune: g.Char, Name: g.Name}
	for _, s := range g.Strokes {
		p, err := s.Geometry()
		if err != nil {
			return c, fmt.Errorf("%c: %w", g.Char, err)
		}
		c.Strokes = append(c.Strokes, Stroke{s.Kind, p})
	}
	return c, nil
}

type Mode int

const (
	ModeBlank Mode = iota
	ModeRef        // every stroke, numbered
	ModeStep       // strokes 1..K, the K-th highlighted
	ModeTrace      // everything, faint
)

const (
	colGuide  = "#d9a3a3"
	colBorder = "#b34b4b"
	colInk    = "#1a1a1a"
	colPast   = "#555555"
	colNew    = "#d12020"
	colTrace  = "#d0d0d0"
)

// drawCell appends one practice cell with its top-left corner at (x, y).
// size is the cell edge in mm. upto only matters for ModeStep.
func drawCell(sb *strings.Builder, x, y, size float64, grid Grid, mode Mode, c Char, upto int) {
	// border
	fmt.Fprintf(sb, `<rect x="%s" y="%s" width="%s" height="%s" fill="none" stroke="%s" stroke-width="0.35"/>`+"\n",
		f(x), f(y), f(size), f(size), colBorder)

	drawGrid(sb, x, y, size, grid)

	pad := size * 0.08
	scale := (size - 2*pad) / 100
	ox, oy := x+pad, y+pad
	width := size * 0.05
	fr := frame{x: x, y: y, size: size, ox: ox, oy: oy, scale: scale}

	switch mode {
	case ModeRef:
		for i, s := range c.Strokes {
			strokePath(sb, s, ox, oy, scale, width, colInk)
			number(sb, s, i+1, fr)
		}
	case ModeStep:
		if upto > len(c.Strokes) {
			upto = len(c.Strokes)
		}
		if upto < 0 {
			upto = 0
		}
		for i := 0; i < upto; i++ {
			col := colPast
			if i == upto-1 {
				col = colNew
			}
			strokePath(sb, c.Strokes[i], ox, oy, scale, width, col)
		}
		if upto > 0 {
			number(sb, c.Strokes[upto-1], upto, fr)
		}
	case ModeTrace:
		for _, s := range c.Strokes {
			strokePath(sb, s, ox, oy, scale, width, colTrace)
		}
	}
}

func drawGrid(sb *strings.Builder, x, y, size float64, grid Grid) {
	if grid == GridNone {
		return
	}
	line := func(x1, y1, x2, y2 float64) {
		fmt.Fprintf(sb, `<line x1="%s" y1="%s" x2="%s" y2="%s" stroke="%s" stroke-width="0.2" stroke-dasharray="1.2 0.9"/>`+"\n",
			f(x1), f(y1), f(x2), f(y2), colGuide)
	}
	h := size / 2
	// cross is in all of them
	line(x+h, y, x+h, y+size)
	line(x, y+h, x+size, y+h)
	if grid == GridMi {
		line(x, y, x+size, y+size)
		line(x+size, y, x, y+size)
	}
	if grid == GridHui {
		q := size / 4
		fmt.Fprintf(sb, `<rect x="%s" y="%s" width="%s" height="%s" fill="none" stroke="%s" stroke-width="0.2" stroke-dasharray="1.2 0.9"/>`+"\n",
			f(x+q), f(y+q), f(h), f(h), colGuide)
	}
}

func strokePath(sb *strings.Builder, s Stroke, ox, oy, scale, width float64, col string) {
	fmt.Fprintf(sb, `<path d="%s" fill="none" stroke="%s" stroke-width="%s" stroke-linecap="round" stroke-linejoin="round"/>`+"\n",
		s.P.D(ox, oy, scale), col, f(width))
}

// frame is where a cell sits on the page and how glyph units map into it.
type frame struct {
	x, y, size float64 // cell corner and edge
	ox, oy     float64 // glyph origin (cell corner + padding)
	scale      float64 // mm per glyph unit
}

// labelPos puts the stroke number beside the start point: off to the left of
// the direction of travel and a bit behind the start, then pulled back inside
// the cell if that pushed it over the border.
func labelPos(s Stroke, fr frame) (float64, float64) {
	px := fr.ox + s.P.Start.X*fr.scale
	py := fr.oy + s.P.Start.Y*fr.scale
	d := s.P.StartDir()

	side := fr.size * 0.09
	back := fr.size * 0.04
	// left of travel on screen (y points down) is (dy, -dx)
	lx := px - d.X*back + d.Y*side
	ly := py - d.Y*back - d.X*side

	half := fr.size * 0.14 * 0.4
	lx = math.Max(fr.x+half, math.Min(fr.x+fr.size-half, lx))
	ly = math.Max(fr.y+half, math.Min(fr.y+fr.size-half, ly))
	return lx, ly
}

func number(sb *strings.Builder, s Stroke, n int, fr frame) {
	px := fr.ox + s.P.Start.X*fr.scale
	py := fr.oy + s.P.Start.Y*fr.scale
	fmt.Fprintf(sb, `<circle cx="%s" cy="%s" r="%s" fill="%s"/>`+"\n", f(px), f(py), f(fr.size*0.025), colNew)
	lx, ly := labelPos(s, fr)
	fs := fr.size * 0.14
	// baseline sits a bit below the middle of the digit
	fmt.Fprintf(sb, `<text x="%s" y="%s" font-size="%s" fill="%s" font-family="sans-serif" text-anchor="middle">%d</text>`+"\n",
		f(lx), f(ly+fs*0.35), f(fs), colNew, n)
}

func f(v float64) string {
	return strconv.FormatFloat(v, 'f', 2, 64)
}
