package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"
)

const (
	easeOut   = "cubic-bezier(.23,1,.32,1)"
	easeInOut = "cubic-bezier(.77,0,.175,1)"

	blue, violet, pink = "#3b5bff", "#8448ff", "#ec4899"
)

type theme struct {
	name, ground, ink, pill string
	glow                    float64
}

var (
	light = &theme{"light", "#f5f4ff", "#121218", "#ebebf2", 0.42}
	dark  = &theme{"dark", "#101014", "#f3f3f6", "#26262d", 0.62}
)

// pick gives the value for the theme.
func (t *theme) pick(onLight, onDark string) string {
	if t == dark {
		return onDark
	}
	return onLight
}

var phrases = []string{"Connecting devices.", "Connecting chats.", "Connecting documents."}

const typeLetter, eraseLetter, holdPhrase, gap = 0.08, 0.035, 2.6, 0.5 // seconds

// typed has the phrases, typed and erased letter by letter. The first one is complete when the picture appears.
func typed(f *face, size, center, y float64, ink string) (body, motion, defs string) {
	total := 0.0
	for _, p := range phrases {
		total += float64(len(p))*(typeLetter+eraseLetter) + holdPhrase + gap
	}
	percent := func(seconds float64) float64 {
		seconds = math.Mod(seconds, total)
		if seconds < 0 {
			seconds += total
		}
		return seconds / total * 100
	}

	type moment struct{ at, value float64 }
	byTime := func(a, b moment) int { return cmp.Or(cmp.Compare(a.at, b.at), cmp.Compare(a.value, b.value)) }
	var s shapes
	var letters, rules strings.Builder
	var caret []moment
	begin := -float64(len(phrases[0])) * typeLetter // the loop begins when the first phrase is done
	for number, phrase := range phrases {
		glyphs, width := f.place(phrase, size, 0)
		left, count := center-width/2, float64(len(phrase))
		edges := make([]float64, 0, len(glyphs)+1)
		for _, g := range glyphs {
			edges = append(edges, left+g.x)
		}
		edges = append(edges, left+width)
		erase := begin + count*typeLetter + holdPhrase
		caret = append(caret, moment{percent(begin), left})
		for i, g := range glyphs {
			on := percent(begin + float64(i+1)*typeLetter)
			off := percent(erase + (count-float64(i))*eraseLetter)
			caret = append(caret, moment{on, edges[i+1]}, moment{off, edges[i]})
			d := f.outline(g.glyph, size, 0, 0)
			if d == "" {
				continue // a space
			}
			name := fmt.Sprintf("l%d-%d", number, i)
			letters.WriteString(put(`<use href="#{shape}" x="{x}" y="{y}" class="{name}"/>`,
				"shape", s.name(d), "x", num(edges[i]), "y", num(y), "name", name))
			frames := []moment{{on, 1}, {off, 0}}
			slices.SortFunc(frames, byTime)
			if frames[0].at > 0 {
				first := moment{}
				if number == 0 {
					first.value = 1
				}
				frames = slices.Insert(frames, 0, first)
			}
			rules.WriteString("@keyframes " + name + "{")
			for _, frame := range frames {
				rules.WriteString(put("{at}%{opacity:{value}}", "at", decimals(frame.at, 2), "value", frame.value))
			}
			rules.WriteString(put("}.{name}{animation:{name} {total}s step-end infinite}", "name", name, "total", decimals(total, 2)))
		}
		begin = erase + count*eraseLetter + gap
	}

	slices.SortFunc(caret, byTime)
	rules.WriteString("@keyframes caret{")
	for _, c := range caret {
		rules.WriteString(put("{at}%{transform:translateX({x}px)}", "at", decimals(c.at, 2), "x", num(c.value)))
	}
	rules.WriteString(put("}.caret{animation:caret {total}s step-end infinite}", "total", decimals(total, 2)))
	rules.WriteString("@keyframes blink{50%{opacity:0}}.blink{animation:blink 1.1s step-end infinite}")
	rules.WriteString(".still{display:none}.typed{display:inline}")
	mark := put(`<g class="caret"><rect class="blink" x="3" y="{y}" width="{w}" height="{h}" rx="1"/></g>`,
		"y", num(y-size*0.78), "w", num(size*0.09), "h", num(size))
	return `<g class="typed" display="none" fill="` + ink + `">` + letters.String() + mark + "</g>", rules.String(), s.defs.String()
}

func banner(t *theme, compact bool) string {
	width, height, corner := 846.0, 350.0, 28
	nameSize, lineSize, nameY, lineY := 146.0, 32.0, 194.0, 258.0
	complete := []string{"Connecting devices, chats, and documents."}
	if compact {
		width, height, corner = 340, 260, 20
		nameSize, lineSize, nameY, lineY = 58, 20, 130, 173
		complete = []string{"Connecting devices,", "chats, and documents."}
	}
	center := width / 2

	// Clouds of color. A gradient that fades out is already soft, so nothing needs a costly blur filter.
	clouds := []struct {
		color                                  string
		x, y, radiusX, radiusY, driftX, driftY float64
		growth                                 string
		seconds                                int
	}{
		{blue, 0.10, 0.18, 0.52, 0.80, 0.16, 0.14, "1.12", 19},
		{violet, 0.50, 0.02, 0.56, 0.86, -0.10, 0.16, "1.16", 23},
		{pink, 0.92, 0.22, 0.50, 0.80, -0.15, 0.12, "1.1", 21},
		{blue, 0.80, 1.05, 0.44, 0.56, -0.18, -0.10, "1.14", 27},
		{pink, 0.20, 1.08, 0.42, 0.52, 0.18, -0.08, "1.12", 25},
	}
	var defs, ellipses, motion string
	for i, c := range clouds {
		glow := t.glow
		if i >= 3 {
			glow *= 0.6
		}
		defs += put(`<radialGradient id="c{i}"><stop stop-color="{color}" stop-opacity="{full}"/>`+
			`<stop offset=".5" stop-color="{color}" stop-opacity="{half}"/>`+
			`<stop offset="1" stop-color="{color}" stop-opacity="0"/></radialGradient>`,
			"i", i, "color", c.color, "full", decimals(glow, 2), "half", decimals(glow*0.42, 2))
		ellipses += put(`<ellipse class="c{i}" cx="{x}" cy="{y}" rx="{rx}" ry="{ry}" fill="url(#c{i})"/>`, "i", i,
			"x", num(c.x*width), "y", num(c.y*height), "rx", num(c.radiusX*width), "ry", num(c.radiusY*height))
		motion += put("@keyframes c{i}{to{transform:translate({x}px,{y}px) scale({growth})}}"+
			".c{i}{transform-box:fill-box;transform-origin:center;animation:c{i} {seconds}s ease-in-out infinite alternate}",
			"i", i, "x", num(c.driftX*width), "y", num(c.driftY*height), "growth", c.growth, "seconds", c.seconds)
	}

	line, lineMotion, lineDefs := typed(semibold, lineSize, center, lineY, t.ink)
	still := ""
	for i, text := range complete {
		still += semibold.text(text, lineSize, center, lineY+float64(i)*lineSize*1.35, t.ink, middle, 0)
	}
	defs += put(`<clipPath id="card"><rect width="{w}" height="{h}" rx="{corner}"/></clipPath>`, "w", width, "h", height, "corner", corner)
	body := put(`<g clip-path="url(#card)"><rect width="{w}" height="{h}" fill="{ground}"/>{ellipses}</g>`,
		"w", width, "h", height, "ground", t.ground, "ellipses", ellipses) +
		extrabold.text("Pramadani", nameSize, center, nameY, t.ink, middle, -0.04) +
		`<g class="still">` + still + "</g>" + line
	return svg(width, height, body, motion+lineMotion, defs+lineDefs)
}

const (
	arrowOut  = "M2.5 9.5 9.5 2.5M4 2.5h5.5V8"
	arrowDown = "M6 1.5v9M2 6.5l4 4 4-4"
)

// pill is a button of the menu.
type pill struct{ key, label, icon string }

var pills = []pill{
	{"website", "Website", arrowOut}, {"projects", "Projects", arrowDown}, {"open-source", "Open source", arrowDown},
	{"linkedin", "LinkedIn", arrowOut},
}

func (p pill) draw(t *theme, main bool) string {
	back, ink := t.pill, t.ink
	if main {
		back, ink = t.ink, t.ground
	}
	const size, side, space = 16.0, 14.0, 6.0
	_, text := semibold.place(p.label, size, 0)
	width := math.RoundToEven(side*2 + text + space + 12)
	// The empty 2 on the sides and 4 above and below keep the buttons apart.
	body := put(`<rect x="2" y="4" width="{w}" height="44" rx="22" fill="{back}"/>`, "w", width, "back", back) +
		semibold.text(p.label, size, 2+side, 31.5, ink, start, 0) +
		put(`<path transform="translate({x} 20)" fill="none" stroke="{ink}" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" d="{icon}"/>`,
			"x", num(2+side+text+space), "ink", ink, "icon", p.icon)
	return svg(width+4, 52, body, "", "")
}

func footer(t *theme) string {
	const width, height, count = 846.0, 90, 24
	strength := 0.42
	if t == dark {
		strength = 0.55
	}
	// The colors repeat with the wave, so moving by one width ends where it began.
	defs := `<linearGradient id="w" gradientUnits="userSpaceOnUse" x2="846" spreadMethod="repeat">` +
		`<stop offset="0" stop-color="` + blue + `"/><stop offset="0.33" stop-color="` + violet + `"/>` +
		`<stop offset="0.66" stop-color="` + pink + `"/><stop offset="1" stop-color="` + blue + `"/></linearGradient>` +
		`<clipPath id="card"><rect y="-40" width="846" height="130" rx="28"/></clipPath>`
	var body, motion string
	for i, wave := range []struct {
		middle, swell, phase float64
		seconds              int
		share                float64
	}{{22, 12, 0, 52, 0.55}, {38, 10, 2.1, 40, 0.7}, {56, 8, 4, 30, 1}} {
		var ys [count]float64
		for n := range ys {
			a := float64(n) / count * 2 * math.Pi
			ys[n] = wave.middle + wave.swell*(math.Sin(a*2+wave.phase)*0.7+math.Cos(a+wave.phase)*0.6)
		}
		const step = width / count
		d := "M0 " + num(ys[0])
		for n := range count * 2 { // Catmull-Rom, which stays smooth where the loop closes
			before, here, after, later := ys[(n+count-1)%count], ys[n%count], ys[(n+1)%count], ys[(n+2)%count]
			x := float64(n) * step
			d += "C" + num(x+step/3) + " " + num(here+(after-before)/6) + " " +
				num(x+step*2/3) + " " + num(after-(later-here)/6) + " " + num(x+step) + " " + num(after)
		}
		body += put(`<path class="w{i}" d="{d}V{h}H0z" fill="url(#w)" opacity="{opacity}"/>`,
			"i", i, "d", d, "h", height, "opacity", decimals(strength*wave.share, 2))
		motion += put("@keyframes w{i}{to{transform:translateX(-846px)}}.w{i}{animation:w{i} {seconds}s linear infinite}",
			"i", i, "seconds", wave.seconds)
	}
	return svg(width, height, `<g clip-path="url(#card)">`+body+"</g>", motion, defs)
}
