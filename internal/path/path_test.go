package path

import (
	"math"
	"testing"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

func TestParseLine(t *testing.T) {
	p, err := Parse("M 10 20 L 60 20")
	if err != nil {
		t.Fatal(err)
	}
	if p.Start != (Point{10, 20}) || p.End() != (Point{60, 20}) {
		t.Errorf("bad endpoints %+v %+v", p.Start, p.End())
	}
	if !near(p.Length(), 50) {
		t.Errorf("length = %v", p.Length())
	}
	d := p.StartDir()
	if !near(d.X, 1) || !near(d.Y, 0) {
		t.Errorf("dir = %+v", d)
	}
}

func TestParseCompact(t *testing.T) {
	p, err := Parse("M10,20L30 40Q50,60 70,80")
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Segs) != 2 || p.End() != (Point{70, 80}) {
		t.Errorf("got %+v", p)
	}
}

func TestParseBad(t *testing.T) {
	for _, s := range []string{
		"", "L 1 2", "M 1 2", "M 1 2 L 3", "M 1 2 l 3 4",
		"M 1 2 L 3 4 M 5 6 L 7 8", "M 1 2 L a b", "M 1 2 Z",
	} {
		if _, err := Parse(s); err == nil {
			t.Errorf("%q: expected error", s)
		}
	}
}

func TestCurveBounds(t *testing.T) {
	// quadratic whose control point is far outside; the curve only reaches halfway
	p, err := Parse("M 0 0 Q 50 100 100 0")
	if err != nil {
		t.Fatal(err)
	}
	lo, hi := p.Bounds()
	if !near(lo.Y, 0) || !near(hi.Y, 50) || !near(hi.X, 100) {
		t.Errorf("bounds %+v %+v", lo, hi)
	}
}

func TestStartDirDegenerate(t *testing.T) {
	// first control point sits on the start, direction should come from the next one
	p, err := Parse("M 10 10 C 10 10 10 40 10 60")
	if err != nil {
		t.Fatal(err)
	}
	d := p.StartDir()
	if !near(d.X, 0) || !near(d.Y, 1) {
		t.Errorf("dir = %+v", d)
	}
}

func TestD(t *testing.T) {
	p, _ := Parse("M 10 10 L 20 30")
	if got := p.D(5, 5, 2); got != "M25 25 L 45 65" {
		t.Errorf("D = %q", got)
	}
}
