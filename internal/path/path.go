// Package path handles the tiny subset of SVG path data that strokes use:
// absolute M, L, Q and C, one subpath per stroke.
package path

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

type Point struct{ X, Y float64 }

func (p Point) Sub(q Point) Point { return Point{p.X - q.X, p.Y - q.Y} }
func (p Point) Len() float64      { return math.Hypot(p.X, p.Y) }

type Seg struct {
	Op  byte // 'L', 'Q' or 'C'
	Pts []Point
}

type Path struct {
	Start Point
	Segs  []Seg
}

var argCount = map[byte]int{'M': 1, 'L': 1, 'Q': 2, 'C': 3}

func Parse(s string) (Path, error) {
	// make "M10,20L30 40" tokenizable
	var sb strings.Builder
	for _, c := range s {
		switch {
		case c == ',':
			sb.WriteByte(' ')
		case (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z'):
			sb.WriteByte(' ')
			sb.WriteRune(c)
			sb.WriteByte(' ')
		default:
			sb.WriteRune(c)
		}
	}
	toks := strings.Fields(sb.String())
	if len(toks) == 0 {
		return Path{}, fmt.Errorf("empty path")
	}

	var p Path
	i := 0
	first := true
	for i < len(toks) {
		t := toks[i]
		if len(t) != 1 || !strings.ContainsAny(t, "MLQC") {
			return Path{}, fmt.Errorf("unsupported command %q (only absolute M L Q C)", t)
		}
		op := t[0]
		i++
		if first && op != 'M' {
			return Path{}, fmt.Errorf("path must start with M")
		}
		if !first && op == 'M' {
			return Path{}, fmt.Errorf("only one subpath per stroke")
		}
		n := argCount[op]
		pts := make([]Point, 0, n)
		for k := 0; k < n; k++ {
			if i+1 >= len(toks) {
				return Path{}, fmt.Errorf("%c: not enough numbers", op)
			}
			x, err1 := strconv.ParseFloat(toks[i], 64)
			y, err2 := strconv.ParseFloat(toks[i+1], 64)
			if err1 != nil || err2 != nil {
				return Path{}, fmt.Errorf("%c: bad number near %q", op, toks[i])
			}
			pts = append(pts, Point{x, y})
			i += 2
		}
		if first {
			p.Start = pts[0]
			first = false
		} else {
			p.Segs = append(p.Segs, Seg{op, pts})
		}
	}
	if len(p.Segs) == 0 {
		return Path{}, fmt.Errorf("stroke has no segments")
	}
	return p, nil
}

// Note: everything below assumes the Path came from Parse (at least one
// segment). A zero Path will panic.
func (p Path) End() Point {
	last := p.Segs[len(p.Segs)-1]
	return last.Pts[len(last.Pts)-1]
}

// StartDir is the unit vector the pen leaves the start point in.
func (p Path) StartDir() Point {
	seg := p.Segs[0]
	for _, q := range seg.Pts {
		d := q.Sub(p.Start)
		if l := d.Len(); l > 1e-9 {
			return Point{d.X / l, d.Y / l}
		}
	}
	return Point{1, 0}
}

// Flatten turns curves into line pieces, steps per curve segment.
func (p Path) Flatten(steps int) []Point {
	if steps < 1 {
		steps = 1
	}
	pts := []Point{p.Start}
	cur := p.Start
	for _, s := range p.Segs {
		switch s.Op {
		case 'L':
			pts = append(pts, s.Pts[0])
		case 'Q':
			for k := 1; k <= steps; k++ {
				t := float64(k) / float64(steps)
				u := 1 - t
				pts = append(pts, Point{
					u*u*cur.X + 2*u*t*s.Pts[0].X + t*t*s.Pts[1].X,
					u*u*cur.Y + 2*u*t*s.Pts[0].Y + t*t*s.Pts[1].Y,
				})
			}
		case 'C':
			for k := 1; k <= steps; k++ {
				t := float64(k) / float64(steps)
				u := 1 - t
				a, b, c, d := u*u*u, 3*u*u*t, 3*u*t*t, t*t*t
				pts = append(pts, Point{
					a*cur.X + b*s.Pts[0].X + c*s.Pts[1].X + d*s.Pts[2].X,
					a*cur.Y + b*s.Pts[0].Y + c*s.Pts[1].Y + d*s.Pts[2].Y,
				})
			}
		}
		cur = s.Pts[len(s.Pts)-1]
	}
	return pts
}

func (p Path) Length() float64 {
	pts := p.Flatten(16)
	total := 0.0
	for i := 1; i < len(pts); i++ {
		total += pts[i].Sub(pts[i-1]).Len()
	}
	return total
}

// Bounds of the flattened curve (so control points outside the box are fine
// as long as the ink stays in).
func (p Path) Bounds() (lo, hi Point) {
	pts := p.Flatten(16)
	lo, hi = pts[0], pts[0]
	for _, q := range pts[1:] {
		lo.X = math.Min(lo.X, q.X)
		lo.Y = math.Min(lo.Y, q.Y)
		hi.X = math.Max(hi.X, q.X)
		hi.Y = math.Max(hi.Y, q.Y)
	}
	return
}

// D renders the path as an SVG "d" attribute, offset and scaled.
func (p Path) D(ox, oy, scale float64) string {
	f := func(pt Point) string {
		return num(ox+pt.X*scale) + " " + num(oy+pt.Y*scale)
	}
	var sb strings.Builder
	sb.WriteString("M" + f(p.Start))
	for _, s := range p.Segs {
		sb.WriteByte(' ')
		sb.WriteByte(s.Op)
		for _, q := range s.Pts {
			sb.WriteByte(' ')
			sb.WriteString(f(q))
		}
	}
	return sb.String()
}

func num(v float64) string {
	return strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64)
}
