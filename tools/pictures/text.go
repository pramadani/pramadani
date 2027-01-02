package main

import (
	"embed"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// put writes values in the place of their names: put("{x} {y}", "x", 1, "y", 2). Braces of CSS stay as they are.
func put(text string, pairs ...any) string {
	values := make([]string, len(pairs))
	for i := range pairs {
		values[i] = fmt.Sprint(pairs[i])
		if i%2 == 0 {
			values[i] = "{" + values[i] + "}"
		}
	}
	return strings.NewReplacer(values...).Replace(text)
}

// num has one digit after the point, and none when that is 0.
func num(value float64) string {
	text := strings.TrimSuffix(strconv.FormatFloat(value, 'f', 1, 64), ".0")
	if text == "-0" {
		return "0"
	}
	return text
}

func decimals(value float64, digits int) string { return strconv.FormatFloat(value, 'f', digits, 64) }

// mix is share of color over base, like color-mix() in CSS.
func mix(color string, share float64, base string) string {
	mixed := "#"
	for i := 1; i < 7; i += 2 {
		a, _ := strconv.ParseUint(color[i:i+2], 16, 8)
		b, _ := strconv.ParseUint(base[i:i+2], 16, 8)
		mixed += fmt.Sprintf("%02x", int(math.RoundToEven(float64(a)*share+float64(b)*(1-share))))
	}
	return mixed
}

// The weights of the variable font, each as a file of its own.
//
//go:embed font/*.ttf
var fonts embed.FS

var medium, semibold, extrabold = loadFace(500), loadFace(600), loadFace(800)

// face is one weight of the typeface, as outlines.
type face struct {
	font  *sfnt.Font
	units float64
	whole fixed.Int26_6 // the size at which the library answers in the units of the font
}

func loadFace(weight int) *face {
	data, err := fonts.ReadFile(fmt.Sprintf("font/schibsted-grotesk-latin-%d.ttf", weight))
	if err != nil {
		panic(err)
	}
	f, err := sfnt.Parse(data)
	if err != nil {
		panic(err)
	}
	return &face{font: f, units: float64(f.UnitsPerEm()), whole: fixed.I(int(f.UnitsPerEm()))}
}

func inUnits(x fixed.Int26_6) float64 { return float64(x) / 64 }

type placed struct {
	glyph sfnt.GlyphIndex
	x     float64
}

// place gives every glyph with its x, and the width of the whole text.
func (f *face) place(text string, size, tracking float64) ([]placed, float64) {
	var buffer sfnt.Buffer
	scale, x := size/f.units, 0.0
	var glyphs []placed
	for _, letter := range text {
		glyph, err := f.font.GlyphIndex(&buffer, letter)
		if err != nil || glyph == 0 {
			panic(fmt.Sprintf("the font has no %q: %v", letter, err))
		}
		if len(glyphs) > 0 {
			kern, err := f.font.Kern(&buffer, glyphs[len(glyphs)-1].glyph, glyph, f.whole, font.HintingNone)
			if err != nil && !errors.Is(err, sfnt.ErrNotFound) {
				panic(err)
			}
			x += inUnits(kern) * scale
		}
		glyphs = append(glyphs, placed{glyph, x})
		advance, err := f.font.GlyphAdvance(&buffer, glyph, f.whole, font.HintingNone)
		if err != nil {
			panic(err)
		}
		x += inUnits(advance)*scale + tracking*size
	}
	return glyphs, x - tracking*size
}

// outline is the glyph as the d of a path, written as short as it gets. A space has none.
func (f *face) outline(glyph sfnt.GlyphIndex, size, x, y float64) string {
	var buffer sfnt.Buffer
	segments, err := f.font.LoadGlyph(&buffer, glyph, f.whole, nil)
	if err != nil {
		panic(err)
	}
	scale := size / f.units
	at := func(p fixed.Point26_6) (string, string) {
		return num(scale*inUnits(p.X) + x), num(scale*inUnits(p.Y) + y)
	}
	var d strings.Builder
	var first, last fixed.Point26_6
	moved := false
	for i, s := range segments {
		switch s.Op {
		case sfnt.SegmentOpMoveTo:
			if i > 0 {
				d.WriteString("Z")
			}
			first, last, moved = s.Args[0], s.Args[0], true
			toX, toY := at(last)
			d.WriteString("M" + toX + " " + toY)
		case sfnt.SegmentOpLineTo:
			to := s.Args[0]
			ends := i+1 == len(segments) || segments[i+1].Op == sfnt.SegmentOpMoveTo
			if to == last || ends && to == first {
				continue // Z draws that line
			}
			toX, toY := at(to)
			switch {
			case to.X == last.X:
				d.WriteString("V" + toY)
			case to.Y == last.Y:
				d.WriteString("H" + toX)
			case moved:
				d.WriteString(" " + toX + " " + toY) // a line goes without its letter here
			default:
				d.WriteString("L" + toX + " " + toY)
			}
			last, moved = to, false
		case sfnt.SegmentOpQuadTo:
			overX, overY := at(s.Args[0])
			toX, toY := at(s.Args[1])
			d.WriteString("Q" + overX + " " + overY + " " + toX + " " + toY)
			last, moved = s.Args[1], false
		default:
			panic("a TrueType font has no cubic curves")
		}
	}
	if d.Len() > 0 {
		d.WriteString("Z")
	}
	return d.String()
}

type anchor int

const (
	start anchor = iota
	middle
)

func (f *face) text(text string, size, x, y float64, fill string, from anchor, tracking float64) string {
	glyphs, width := f.place(text, size, tracking)
	if from == middle {
		x -= width / 2
	}
	var d strings.Builder
	for _, g := range glyphs {
		d.WriteString(f.outline(g.glyph, size, x+g.x, y))
	}
	return put(`<path fill="{fill}" d="{d}"/>`, "fill", fill, "d", d.String())
}

// shapes has each letter of a picture once, and the letters are used many times, which keeps the file small.
type shapes struct {
	names map[string]string
	defs  strings.Builder
}

func (s *shapes) name(d string) string {
	if s.names == nil {
		s.names = map[string]string{}
	}
	name, ok := s.names[d]
	if !ok {
		name = fmt.Sprintf("g%d", len(s.names))
		s.names[d] = name
		s.defs.WriteString(`<path id="` + name + `" d="` + d + `"/>`)
	}
	return name
}

func (s *shapes) write(f *face, text string, size, x, y float64, fill string, from anchor, tracking float64) string {
	glyphs, width := f.place(text, size, tracking)
	if from == middle {
		x -= width / 2
	}
	var letters strings.Builder
	for _, g := range glyphs {
		if d := f.outline(g.glyph, size, 0, 0); d != "" {
			letters.WriteString(`<use href="#` + s.name(d) + `" x="` + num(x+g.x) + `"/>`)
		}
	}
	return put(`<g fill="{fill}" transform="translate(0 {y})">{letters}</g>`, "fill", fill, "y", num(y), "letters", letters.String())
}

// svg is a whole file. Motion only exists for people who have not asked for less of it.
func svg(width, height float64, body, motion, defs string) string {
	if motion != "" {
		motion = "<style>@media (prefers-reduced-motion:no-preference){" + motion + "}</style>"
	}
	if defs != "" {
		defs = "<defs>" + defs + "</defs>"
	}
	return put(`<svg xmlns="http://www.w3.org/2000/svg" width="{w}" height="{h}" viewBox="0 0 {w} {h}">`, "w", num(width), "h", num(height)) +
		motion + defs + body + "</svg>\n"
}
