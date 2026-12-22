// Package check looks for mistakes in glyph files that parse fine but would
// give a bad practice sheet.
package check

import (
	"fmt"
	"sort"

	"github.com/Gorkem5/bihua/internal/glyph"
)

type Severity int

const (
	Warning Severity = iota
	Error
)

func (s Severity) String() string {
	if s == Error {
		return "error"
	}
	return "warning"
}

type Problem struct {
	Line int
	Char rune
	Sev  Severity
	Msg  string
}

// KnownKinds are the stroke names we accept. Compound strokes are
// written in pinyin without separators, like the dictionaries do.
var KnownKinds = map[string]bool{
	"heng": true, "shu": true, "pie": true, "na": true, "dian": true, "ti": true,
	"hengzhe": true, "hengpie": true, "hengzhegou": true, "hengzhezhe": true,
	"hengzheti": true, "hengxiegou": true, "henggou": true,
	"shuzhe": true, "shuwan": true, "shugou": true, "shuti": true,
	"shuwangou": true, "shuzhezhegou": true,
	"piezhe": true, "piedian": true, "xiegou": true, "wogou": true,
	"hengzhewangou": true, "hengpiewangou": true,
}

const minLength = 3.0 // in glyph units, shorter than this is probably a typo

func Glyphs(gs []glyph.Glyph) []Problem {
	var out []Problem
	add := func(line int, c rune, sev Severity, format string, args ...any) {
		out = append(out, Problem{line, c, sev, fmt.Sprintf(format, args...)})
	}

	seen := map[rune]int{}
	for _, g := range gs {
		if first, ok := seen[g.Char]; ok {
			add(g.Line, g.Char, Error, "defined twice (first on line %d)", first)
		} else {
			seen[g.Char] = g.Line
		}

		if len(g.Strokes) == 0 {
			add(g.Line, g.Char, Error, "no strokes")
			continue
		}
		if g.Declared != 0 && g.Declared != len(g.Strokes) {
			add(g.Line, g.Char, Error, "header says %d strokes but there are %d", g.Declared, len(g.Strokes))
		}

		for i, s := range g.Strokes {
			if !KnownKinds[s.Kind] {
				add(s.Line, g.Char, Error, "stroke %d: unknown stroke name %q", i+1, s.Kind)
			}
			p, err := s.Geometry()
			if err != nil {
				add(s.Line, g.Char, Error, "stroke %d: %v", i+1, err)
				continue
			}
			lo, hi := p.Bounds()
			if lo.X < 0 || lo.Y < 0 || hi.X > 100 || hi.Y > 100 {
				add(s.Line, g.Char, Error, "stroke %d leaves the 0..100 box", i+1)
			}
			if p.Length() < minLength {
				add(s.Line, g.Char, Warning, "stroke %d is very short (%.1f units)", i+1, p.Length())
			}
		}
	}

	sort.SliceStable(out, func(i, j int) bool { return out[i].Line < out[j].Line })
	return out
}

func HasErrors(ps []Problem) bool {
	for _, p := range ps {
		if p.Sev == Error {
			return true
		}
	}
	return false
}
