package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Gorkem5/bihua/internal/check"
	"github.com/Gorkem5/bihua/internal/glyph"
	"github.com/Gorkem5/bihua/internal/sheet"
)

const usage = `bihua - stroke order practice sheets

usage:
  bihua list  <glyph file>
  bihua check <glyph file>
  bihua sheet [flags] <glyph file>

run "bihua sheet -h" for the sheet flags
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "list":
		return cmdList(args[1:], stdout, stderr)
	case "sheet":
		return cmdSheet(args[1:], stdout, stderr)
	case "check":
		return cmdCheck(args[1:], stdout, stderr)
	case "-h", "--help", "help":
		fmt.Fprint(stdout, usage)
		return 0
	}
	fmt.Fprintf(stderr, "bihua: unknown command %q\n\n%s", args[0], usage)
	return 2
}

func load(file string) ([]glyph.Glyph, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	gs, err := glyph.Parse(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	return gs, nil
}

func cmdList(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(stderr, "usage: bihua list <glyph file>")
		return 2
	}
	gs, err := load(args[0])
	if err != nil {
		fmt.Fprintln(stderr, "bihua:", err)
		return 1
	}
	for _, g := range gs {
		fmt.Fprintf(stdout, "%c  %d strokes  %s\n", g.Char, len(g.Strokes), g.Name)
	}
	return 0
}

func cmdCheck(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(stderr, "usage: bihua check <glyph file>")
		return 2
	}
	gs, err := load(args[0])
	if err != nil {
		fmt.Fprintln(stderr, "bihua:", err)
		return 1
	}
	ps := check.Glyphs(gs)
	for _, p := range ps {
		fmt.Fprintf(stdout, "%s:%d: %s: %c: %s\n", args[0], p.Line, p.Sev, p.Char, p.Msg)
	}
	if check.HasErrors(ps) {
		return 1
	}
	if len(ps) == 0 {
		fmt.Fprintf(stdout, "%s: %d glyphs ok\n", args[0], len(gs))
	}
	return 0
}

func cmdSheet(args []string, stdout, stderr io.Writer) int {
	o := sheet.DefaultOptions()
	fs := flag.NewFlagSet("sheet", flag.ContinueOnError)
	fs.SetOutput(stderr)
	gridName := fs.String("grid", "mi", "guide grid: none, tian, mi, hui")
	chars := fs.String("chars", "", "characters to draw (default: everything in the file)")
	out := fs.String("o", "sheet", "output file prefix, pages become <prefix>-01.svg ...")
	fs.IntVar(&o.Cols, "cols", o.Cols, "cells per row")
	fs.Float64Var(&o.CellMM, "cell", o.CellMM, "cell size in mm")
	fs.IntVar(&o.Trace, "trace", o.Trace, "faint trace cells after the stroke-by-stroke ones")
	fs.StringVar(&o.Title, "title", o.Title, "page title")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "usage: bihua sheet [flags] <glyph file>")
		return 2
	}

	grid, err := sheet.ParseGrid(*gridName)
	if err != nil {
		fmt.Fprintln(stderr, "bihua:", err)
		return 2
	}
	o.Grid = grid

	gs, err := load(fs.Arg(0))
	if err != nil {
		fmt.Fprintln(stderr, "bihua:", err)
		return 1
	}

	byRune := map[rune]glyph.Glyph{}
	for _, g := range gs {
		// first definition wins, same as what check reports
		if _, dup := byRune[g.Char]; !dup {
			byRune[g.Char] = g
		}
	}
	var picked []glyph.Glyph
	if *chars == "" {
		picked = gs
	} else {
		for _, r := range *chars {
			g, ok := byRune[r]
			if !ok {
				fmt.Fprintf(stderr, "bihua: %c is not in %s\n", r, fs.Arg(0))
				return 1
			}
			picked = append(picked, g)
		}
	}

	var cs []sheet.Char
	for _, g := range picked {
		c, err := sheet.FromGlyph(g)
		if err != nil {
			fmt.Fprintln(stderr, "bihua:", err)
			return 1
		}
		cs = append(cs, c)
	}

	pages, err := sheet.Render(cs, o)
	if err != nil {
		fmt.Fprintln(stderr, "bihua:", err)
		return 1
	}
	if dir := filepath.Dir(*out); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			fmt.Fprintln(stderr, "bihua:", err)
			return 1
		}
	}
	prefix := strings.TrimSuffix(*out, ".svg")
	written := map[string]bool{}
	for i, p := range pages {
		name := fmt.Sprintf("%s-%02d.svg", prefix, i+1)
		if err := os.WriteFile(name, []byte(p), 0o644); err != nil {
			fmt.Fprintln(stderr, "bihua:", err)
			return 1
		}
		written[filepath.Clean(name)] = true
		fmt.Fprintln(stdout, name)
	}
	if err := removeStale(prefix, written); err != nil {
		fmt.Fprintln(stderr, "bihua: warning:", err)
	}
	return 0
}

// removeStale deletes <prefix>-NN.svg files left over from an earlier,
// longer run so that globbing the prefix only prints the current pages.
func removeStale(prefix string, written map[string]bool) error {
	dir := filepath.Dir(prefix)
	re := regexp.MustCompile("^" + regexp.QuoteMeta(filepath.Base(prefix)) + `-\d{2,}\.svg$`)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() || !re.MatchString(e.Name()) {
			continue
		}
		p := filepath.Join(dir, e.Name())
		if written[p] {
			continue
		}
		if err := os.Remove(p); err != nil {
			return err
		}
	}
	return nil
}
