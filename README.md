# bihua

Makes printable stroke-order practice sheets (SVG, A4) for Chinese / Japanese
characters from a plain-text glyph file. You describe each stroke as a short
path, `bihua` draws one row per character:

1. a reference cell with every stroke numbered,
2. one cell per stroke, with strokes 1..k and the newest one in red,
3. a few faint cells to trace over,
4. empty cells for free practice.

Cells come with a 米 / 田 / 回 style guide grid. Everything is offline, no
fonts or stroke databases are used: the strokes come from your glyph file.

## Build

Needs Go 1.22+.

```
go build -o bihua ./cmd/bihua
go test ./...
```

## Usage

```
bihua list  examples/basic.glyphs
bihua check examples/basic.glyphs
bihua sheet [flags] examples/basic.glyphs
```

`sheet` flags:

| flag      | default | meaning                                              |
|-----------|---------|------------------------------------------------------|
| `-chars`  | all     | which characters to draw, in order (`-chars 永大木`) |
| `-grid`   | `mi`    | `none`, `tian` (cross), `mi` (cross + diagonals), `hui` |
| `-cols`   | 8       | cells per row                                        |
| `-cell`   | 20      | cell size in mm                                      |
| `-trace`  | 4       | faint trace cells after the stroke-by-stroke ones    |
| `-title`  | "Stroke order practice" | page title                           |
| `-o`      | `sheet` | output prefix, pages are written as `<prefix>-01.svg`, `-02`, ... |

Example:

```
$ bihua sheet -chars 永大一 -grid tian -o examples/sample examples/basic.glyphs
examples/sample-01.svg
```

The result of that command is checked in as `examples/sample-01.svg`.

Open the SVG in a browser (or Inkscape) and print it. Page size is 210x297 mm
and the SVG uses mm units, so "actual size" printing gives the cell size you
asked for. Old `<prefix>-NN.svg` files from a previous longer run are deleted.

## Glyph file format

```
# comment
char 永 "eternity" strokes=5
  dian       M 50 8 L 58 18
  hengzhegou M 22 32 L 76 32 L 64 44
  ...
end
```

* Coordinates are in a 0..100 box, y points down.
* Path data: absolute `M`, `L`, `Q`, `C` only, one subpath per stroke.
* Stroke names are free text for the parser, but `bihua check` only accepts
  the usual pinyin names (heng, shu, pie, na, dian, ti, hengzhe, shugou, ...;
  see `internal/check/check.go`).
* `strokes=N` is optional and only used by `check`.
* Strokes are listed in writing order.

`check` reports unknown stroke names, strokes outside the box, duplicate
characters, empty glyphs, wrong `strokes=` counts and suspiciously short
strokes (warning). It exits 1 if there is any error.

## Known limitations

* Only the 13 characters in `examples/basic.glyphs` ship with the repo, and
  their coordinates are hand-drawn, so they look a bit wobbly. Bring your own
  glyph files for anything else.
* Strokes are drawn with a constant-width round pen, there is no brush
  modelling.
* Stroke numbers are placed beside the start point but there's no collision
  avoidance, so numbers of strokes that start close together can overlap.
* Captions use a CJK font name if installed, otherwise whatever the viewer
  falls back to (it may show boxes).
* SVG only, no PDF yet.
* Stroke order rules are not checked, you are trusting your glyph file.

## License

MIT
