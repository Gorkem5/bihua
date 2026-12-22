// Package glyph reads the plain text glyph definition format.
//
//	# comment
//	char 永 "eternity" strokes=5
//	  dian  M 50 8 L 55 15
//	  heng  M 20 30 L 80 30
//	end
package glyph

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/Gorkem5/bihua/internal/path"
)

type Stroke struct {
	Kind string // heng, shu, pie ...
	Path string // raw path data, parsed later
	Line int    // source line, for error messages
}

// Geometry parses the raw path data.
func (s Stroke) Geometry() (path.Path, error) {
	p, err := path.Parse(s.Path)
	if err != nil {
		return p, &ParseError{s.Line, err.Error()}
	}
	return p, nil
}

type Glyph struct {
	Char     rune
	Name     string
	Declared int // strokes=N from the header, 0 if absent
	Strokes  []Stroke
	Line     int
}

type ParseError struct {
	Line int
	Msg  string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("line %d: %s", e.Line, e.Msg)
}

func Parse(r io.Reader) ([]Glyph, error) {
	sc := bufio.NewScanner(r)
	var out []Glyph
	var cur *Glyph
	n := 0
	for sc.Scan() {
		n++
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = stripComment(line)

		if cur == nil {
			if !strings.HasPrefix(line, "char ") {
				return nil, &ParseError{n, "expected 'char', got " + strconv.Quote(line)}
			}
			g, err := parseHeader(line[5:], n)
			if err != nil {
				return nil, err
			}
			cur = g
			continue
		}

		if line == "end" {
			out = append(out, *cur)
			cur = nil
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 2 {
			return nil, &ParseError{n, "stroke needs a name and a path"}
		}
		kind := fields[0]
		path := strings.Join(fields[1:], " ")
		cur.Strokes = append(cur.Strokes, Stroke{Kind: kind, Path: path, Line: n})
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if cur != nil {
		return nil, &ParseError{cur.Line, "glyph " + string(cur.Char) + " is missing 'end'"}
	}
	return out, nil
}

// stripComment cuts a trailing " # ..." but leaves '#' inside quotes alone.
func stripComment(line string) string {
	inQuote := false
	for i, c := range line {
		switch {
		case c == '"':
			inQuote = !inQuote
		case c == '#' && !inQuote && i > 0 && line[i-1] == ' ':
			return strings.TrimSpace(line[:i])
		}
	}
	return line
}

func parseHeader(s string, line int) (*Glyph, error) {
	s = strings.TrimSpace(s)
	runes := []rune(s)
	if len(runes) == 0 {
		return nil, &ParseError{line, "char needs a character"}
	}
	g := &Glyph{Char: runes[0], Line: line}
	rest := strings.TrimSpace(string(runes[1:]))

	// optional quoted name
	if strings.HasPrefix(rest, "\"") {
		end := strings.Index(rest[1:], "\"")
		if end < 0 {
			return nil, &ParseError{line, "unterminated name"}
		}
		g.Name = rest[1 : end+1]
		rest = strings.TrimSpace(rest[end+2:])
	}

	for _, opt := range strings.Fields(rest) {
		k, v, ok := strings.Cut(opt, "=")
		if !ok {
			return nil, &ParseError{line, "bad option " + strconv.Quote(opt)}
		}
		switch k {
		case "strokes":
			n, err := strconv.Atoi(v)
			if err != nil || n < 1 {
				return nil, &ParseError{line, "bad stroke count " + strconv.Quote(v)}
			}
			g.Declared = n
		default:
			return nil, &ParseError{line, "unknown option " + strconv.Quote(k)}
		}
	}
	return g, nil
}
