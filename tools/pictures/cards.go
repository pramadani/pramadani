package main

import (
	"fmt"
	"math"
	"strings"
)

const line = `fill="none" stroke="#fff" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"`

// project is a card. scene draws the picture in its middle, and what moves there.
type project struct {
	key, name, brand, onLight, onDark string
	does                              []string
	logo                              string // on 32 by 32
	scene                             func(colors) (body, motion string)
}

var projects = []project{
	{
		"karali", "Karali", "#16a34a", "#15803d", "#4ade80", []string{"Send a video on WhatsApp,", "get a sticker back."},
		`<path ` + line + ` d="M11 8v16M22 8l-9 8 9 8"/>`, sceneKarali,
	},
	{
		"tw-builder", "Tw Builder", "#2563eb", "#2563eb", "#60a5fa", []string{"Write in Markdown,", "get a PDF and DOCX report."},
		`<path ` + line + ` d="M18.5 6.5h-9v19h13v-15zM14 15.5h4M14 20.5h4"/>`, sceneBuilder,
	},
	{
		"flare-tunnel", "Flare Tunnel", "#ea580c", "#c2410c", "#fb923c", []string{"Open programs on your home", "computer from anywhere."},
		`<path ` + line + ` d="M6.5 25v-8.5a9.5 9.5 0 0 1 19 0V25"/>` +
			`<path fill="#fff" d="M16 12.5l1.7 4.8 4.8 1.7-4.8 1.7L16 25.5l-1.7-4.8L9.5 19l4.8-1.7z"/>`, sceneFlare,
	},
	{
		"web-tunnel", "Web Tunnel", "#0f766e", "#0f766e", "#2dd4bf", []string{"Play with friends without a public IP", "or any router setup."},
		`<path ` + line + ` d="M8 21v-3a8 8 0 0 1 16 0v3"/><g fill="#fff"><circle cx="8" cy="22" r="3"/>` +
			`<circle cx="24" cy="22" r="3"/><circle cx="16" cy="22" r="1.5"/></g>`, sceneWeb,
	},
	{
		"one-port", "One Port", "#7c3aed", "#7c3aed", "#a78bfa", []string{"One port for every service", "on your VPS."},
		`<path ` + line + ` d="M11 16h12M16 16l6-6.5M16 16l6 6.5"/><g fill="#fff"><circle cx="8.5" cy="16" r="3"/>` +
			`<circle cx="23" cy="8.5" r="2.25"/><circle cx="24.5" cy="16" r="2.25"/><circle cx="23" cy="23.5" r="2.25"/></g>`, scenePort,
	},
	{
		"file-storage", "File Storage", "#16a34a", "#15803d", "#4ade80", []string{"Keep files on a computer", "of your own."},
		`<path fill="#fff" d="M6 10.5A2.5 2.5 0 0 1 8.5 8h4.3a2 2 0 0 1 1.5.7L16 10.6h7.5A2.5 2.5 0 0 1 26 13.1v1.4H6z"/>` +
			`<path fill="#fff" d="M6 16.5h20v5.5a2.5 2.5 0 0 1-2.5 2.5h-15A2.5 2.5 0 0 1 6 22z"/><circle cx="22" cy="20.5" r="1.5" fill="#16a34a"/>`, sceneFiles,
	},
	{
		"duplicate-finder", "Duplicate Finder", "#be185d", "#be185d", "#f472b6", []string{"Find copies, even in another", "format or quality."},
		`<path ` + line + ` d="M8.5 20.5a2 2 0 0 1-2-2v-10a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2"/>` +
			`<rect x="11.5" y="11.5" width="14" height="14" rx="2.5" fill="#fff"/>`, sceneDuplicate,
	},
	{
		"compress", "Compress", "#a16207", "#854d0e", "#facc15", []string{"Make files smaller, with", "every result checked."},
		`<path ` + line + ` d="M11 6l5 5 5-5M7 16h18M11 26l5-5 5 5"/>`, sceneCompress,
	},
	{
		"app-storage", "App Storage", "#db2777", "#be185d", "#f472b6", []string{"Keeps my releases and", "Docker images."},
		`<path fill="#fff" d="M16 6l10 5-10 5-10-5z"/><path fill="none" stroke="#fff" stroke-width="2.5" ` +
			`stroke-linecap="round" stroke-linejoin="round" d="M7 16.5l9 4.5 9-4.5M7 21.5l9 4.5 9-4.5"/>`, sceneStorage,
	},
}

func (p project) draw(x, y float64, size int) string {
	return put(`<svg x="{x}" y="{y}" width="{size}" height="{size}" viewBox="0 0 32 32"><rect width="32" height="32" rx="8" fill="{brand}"/>{logo}</svg>`,
		"x", num(x), "y", num(y), "size", size, "brand", p.brand, "logo", p.logo)
}

// colors are the ones of a card, by name.
type colors map[string]string

// put writes the colors and other values in the place of their names.
func (c colors) put(text string, pairs ...any) string {
	for name, color := range c {
		pairs = append(pairs, name, color)
	}
	return put(text, pairs...)
}

func (p project) card(t *theme) string {
	accent := t.pick(p.onLight, p.onDark)
	mixed := func(onLight float64, lightBase string, onDark float64, darkBase string) string {
		return t.pick(mix(accent, onLight, lightBase), mix(accent, onDark, darkBase))
	}
	c := colors{
		"brand": p.brand, "accent": accent, "ink": t.ink,
		"soft":   mixed(0.12, "#7b7b88", 0.12, "#8b8b98"),
		"window": mixed(0, "#ffffff", 0.07, "#1a1a1d"),
		"edge":   mixed(0.18, "#dedee6", 0.2, "#2a2a30"),
		"stage":  mixed(0.07, "#f8f8fb", 0.05, "#111113"),
		"bubble": mixed(0.24, "#ffffff", 0.3, "#1a1a1d"),
		"ball":   t.pick("#d97706", "#fbbf24"),
		"pink":   t.pick("#db2777", "#f472b6"),
		"good":   t.pick("#15803d", "#4ade80"),
		"fill":   t.pick("#ca8a04", "#facc15"),
		"blue":   t.pick("#2563eb", "#60a5fa"),
	}
	drawing, motion := p.scene(c)
	const frame = `x="5" y="5" width="410" height="314" rx="20"`
	body := c.put(`<rect `+frame+` fill="{window}"/><path d="M5 57h410v168H5z" fill="{stage}"/>`) +
		p.draw(21, 17, 28) +
		extrabold.text(p.name, 22, 60, 38.7, t.ink, start, -0.02) +
		c.put(`<path d="M331 31h11M356 25.5h11v11h-11zM381 25.5l11 11m0-11l-11 11" fill="none" stroke="{soft}" `+
			`stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/>`) +
		`<g transform="translate(6 57)">` + drawing + "</g>"
	for i, text := range p.does {
		body += medium.text(text, 20, 24, float64(262+i*28), t.ink, start, 0)
	}
	body += c.put(`<path d="M5 57h410M5 225h410" stroke="{edge}"/><rect ` + frame + ` fill="none" stroke="{edge}" stroke-width="1.5"/>`)
	return svg(420, 324, body, motion, "")
}

// appear is a part that leaves with the rest at 34% of the loop and comes back at from. 0% and 100% are the finished state.
func appear(name string, from, length, seconds int, hidden string) string {
	return put("@keyframes {name}{0%,30%{opacity:1;transform:none}34%{opacity:0;transform:none}"+
		"34.01%{opacity:0;transform:{hidden}}{from}%{opacity:0;transform:{hidden};animation-timing-function:{ease}}{to}%,to{opacity:1;transform:none}}"+
		".{name}{transform-box:fill-box;transform-origin:center;animation:{name} {seconds}s linear infinite}",
		"name", name, "hidden", hidden, "from", from, "to", from+length, "ease", easeOut, "seconds", seconds)
}

// cat is the one in the video and on the sticker, around 0,0 and about 64 wide.
func cat(outline string) string {
	const head = "M-30 6C-32-10-32-26-27-33-19-31-13-26-10-23-4-25 4-25 10-23 13-26 19-31 27-33 32-26 32-10 30 6 28 24 14 31 0 31S-28 24-30 6Z"
	edge := ""
	if outline != "" {
		edge = put(`<path d="{head}" fill="{color}" stroke="{color}" stroke-width="13" stroke-linejoin="round"/>`, "head", head, "color", outline)
	}
	return edge + `<path d="` + head + `" fill="#fbbf24"/>` +
		`<g fill="#3b2506"><circle cx="-12" r="3.6"/><circle cx="12" r="3.6"/></g>` +
		`<path d="M-7 10c2 4 6 4 7 0 1 4 5 4 7 0" fill="none" stroke="#3b2506" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round"/>` +
		`<g fill="#f97316" opacity=".55"><circle cx="-19" cy="9" r="4"/><circle cx="19" cy="9" r="4"/></g>`
}

func sceneKarali(c colors) (body, motion string) {
	motion = appear("video", 36, 5, 10, "translateY(10px)") + appear("sticker", 66, 5, 10, "scale(.92)") +
		"@keyframes play{0%,34%{transform:none}34.01%,42%{transform:scaleX(0)}64%,to{transform:none}}" +
		".play{transform-box:fill-box;transform-origin:left;animation:play 10s linear infinite}" +
		"@keyframes tilt{from{transform:rotate(-5deg)}to{transform:rotate(5deg)}}.tilt{animation:tilt 2.5s ease-in-out infinite alternate}"
	// The video that was sent, on the right as in any chat, and that it was read. Then the sticker that came back.
	body = c.put(`<g class="video"><path d="M218 10h162c6 0 10 0 14-2-4 5-6 9-6 16v120a14 14 0 0 1-14 14H218a14 14 0 0 1-14-14V24a14 14 0 0 1 14-14z" fill="{bubble}"/>`+
		`<rect x="212" y="18" width="168" height="112" rx="8" fill="{brand}"/><g transform="translate(296 67)"><g class="tilt">{cat}</g></g>`+
		`<path d="M224 38v-10l8.5 5z" fill="#fff" stroke="#fff" stroke-width="2" stroke-linejoin="round"/>`+
		`<rect x="222" y="117" width="148" height="5" rx="2.5" fill="#fff" opacity=".4"/>`+
		`<rect class="play" x="222" y="117" width="148" height="5" rx="2.5" fill="#fff"/>`+
		`<path d="M351 145l5 5 10-11M361 149l1 1 10-11" fill="none" stroke="{accent}" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"/></g>`+
		`<g class="sticker"><g transform="translate(102 86) scale(1.4)"><g class="tilt">{sticker}</g></g></g>`, "cat", cat(""), "sticker", cat("#fff"))
	return body, motion
}

func sceneBuilder(c colors) (body, motion string) {
	rows := []struct {
		text  string
		start int
		part  string
	}{
		{"# Report", 38, `<rect x="284" y="24" width="72" height="11" rx="3" fill="#1c2433"/>`},
		{"## Chapter 1", 46, `<rect x="272" y="48" width="46" height="8" rx="2.5" fill="{brand}"/>`},
		{"Body text", 54, `<path d="M274.5 67h91M274.5 77h91M274.5 87h56" stroke="{words}" stroke-width="5" stroke-linecap="round"/>`},
		{"![Chart]", 62, `<rect x="272" y="100" width="96" height="46" rx="4" fill="{tint}"/>` +
			`<path d="M292 138v-14M311 138v-22M330 138v-10M349 138v-29" stroke="{brand}" stroke-width="11"/>`},
	}
	body = c.put(`<rect x="20" y="14" width="184" height="140" rx="10" fill="{window}" stroke="{edge}"/>` +
		`<rect x="258" y="8" width="124" height="152" rx="6" fill="#fff" stroke="{edge}"/>`)
	for i, row := range rows {
		y := 22 + i*32
		body += c.put(`<rect class="row{i}" x="26" y="{y}" width="172" height="28" rx="6" fill="{accent}" opacity="0"/>`, "i", i, "y", y) +
			medium.text(row.text, 19, 36, float64(y)+20.5, c["ink"], start, 0) +
			fmt.Sprintf(`<g class="part%d">`, i) +
			c.put(row.part, "words", mix(c["brand"], 0.16, "#d3d8e0"), "tint", mix(c["brand"], 0.12, "#ffffff")) + "</g>"
		motion += appear(fmt.Sprintf("part%d", i), row.start, 7, 11, "translateX(-56px)") +
			put("@keyframes row{i}{0%,{a}%{opacity:0}{b}%,{c}%{opacity:.2}{d}%,to{opacity:0}}.row{i}{animation:row{i} 11s linear infinite}",
				"i", i, "a", row.start-2, "b", row.start, "c", row.start+5, "d", row.start+9)
	}
	return body, motion
}

func sceneFlare(c colors) (body, motion string) {
	// Home, with a computer in it, and the browser at the other end.
	body = c.put(`<path d="M20 74 78 24l58 50M34 64v78h88V64" fill="none" stroke="{soft}" stroke-width="4" stroke-linecap="round" stroke-linejoin="round"/>`+
		`<path d="M78 114v14M64 129h28" stroke="{accent}" stroke-width="4" stroke-linecap="round"/>`+
		`<path d="{road}" fill="none" stroke="{edge}" stroke-width="3"/>`+
		`<path class="data" d="{road}" fill="none" stroke="{accent}" stroke-width="8" stroke-linecap="round" stroke-dasharray="0 24"/>`+
		`<rect x="50" y="76" width="56" height="38" rx="5" fill="{window}" stroke="{accent}" stroke-width="4"/>`+
		`<path d="M62 88l6 6-6 6M74 101h10" fill="none" stroke="{accent}" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"/>`+
		`<rect x="266" y="26" width="122" height="116" rx="10" fill="{window}" stroke="{soft}" stroke-width="4"/>`+
		`<rect x="278" y="38" width="98" height="12" rx="6" fill="{edge}"/>`+
		`<rect class="load a" x="278" y="60" width="98" height="38" rx="5" fill="{accent}"/>`+
		`<rect class="load b" x="278" y="107" width="98" height="7" rx="3.5" fill="{soft}"/>`+
		`<rect class="load d" x="278" y="121" width="62" height="7" rx="3.5" fill="{soft}"/>`, "road", "M108 95C160 95 160 46 208 46S252 84 264 84")
	return body, "@keyframes data{to{stroke-dashoffset:-24}}.data{animation:data 1.6s linear infinite}" +
		"@keyframes load{from{opacity:.45}to{opacity:1}}.load{animation:load 2.4s ease-in-out infinite alternate}" +
		".b{animation-delay:-2s}.d{animation-delay:-1.6s}"
}

func sceneWeb(c colors) (body, motion string) {
	// Both screens show the same game, so both balls move together.
	game := c.put(`<rect x="-30" y="12" width="60" height="5" rx="2.5" fill="{accent}"/><g class="run"><circle class="hop" cy="5" r="6" fill="{ball}"/></g>`)
	// Each device reaches out, and they meet halfway.
	body = c.put(`<rect x="28" y="38" width="112" height="76" rx="8" fill="{window}" stroke="{soft}" stroke-width="4"/>`+
		`<path d="M18 126h132" stroke="{soft}" stroke-width="7" stroke-linecap="round"/>`+
		`<g transform="translate(84 81) scale(1.3)">{game}</g>`+
		`<rect x="300" y="20" width="76" height="128" rx="12" fill="{window}" stroke="{soft}" stroke-width="4"/>`+
		`<path d="M330 137h16" stroke="{soft}" stroke-width="4" stroke-linecap="round"/>`+
		`<g transform="translate(338 80) scale(.95)">{game}</g>`+
		`<g class="link" fill="none" stroke="{accent}" stroke-width="4" stroke-linecap="round">`+
		`<path {reach} d="M156 78h64"/><path {reach} d="M284 78h-64"/></g>`+
		`<g class="meet"><circle cx="220" cy="78" r="15" fill="{accent}"/><path d="M213 78.5l5 5 9-10" fill="none" `+
		`stroke="{stage}" stroke-width="3.5" stroke-linecap="round" stroke-linejoin="round"/></g>`,
		"game", game, "reach", `class="reach" pathLength="1" stroke-dasharray="1 2"`)
	return body, appear("meet", 62, 5, 10, "scale(.9)") +
		"@keyframes link{0%,30%{opacity:1}34%,42%{opacity:0}42.01%,to{opacity:1}}.link{animation:link 10s linear infinite}" +
		"@keyframes reach{0%,34%{stroke-dashoffset:0}34.01%,42%{stroke-dashoffset:1;animation-timing-function:" + easeInOut +
		"}62%,to{stroke-dashoffset:0}}.reach{animation:reach 10s linear infinite}" +
		"@keyframes run{from{transform:translateX(-22px)}to{transform:translateX(22px)}}.run{animation:run 3s ease-in-out infinite alternate}" +
		"@keyframes hop{to{transform:translateY(-22px)}}.hop{animation:hop .75s cubic-bezier(.33,1,.68,1) infinite alternate}"
}

func curveLength(points [4][2]float64) float64 {
	const steps = 400
	total, last := 0.0, points[0]
	for i := 1; i <= steps; i++ {
		t := float64(i) / steps
		weights := [4]float64{(1 - t) * (1 - t) * (1 - t), 3 * (1 - t) * (1 - t) * t, 3 * (1 - t) * t * t, t * t * t}
		var here [2]float64
		for n, p := range points {
			here[0] += weights[n] * p[0]
			here[1] += weights[n] * p[1]
		}
		total += math.Hypot(here[0]-last[0], here[1]-last[1])
		last = here
	}
	return total
}

func scenePort(c colors) (body, motion string) {
	const pitch = 48.0
	var tracks, dots, ends strings.Builder
	for i, lane := range []struct {
		label       string
		y           int
		color, icon string
	}{
		{"SSH", 32, c["accent"], `<path d="M-7-6l6 6-6 6M2 7h7"/>`},
		{"HTTPS", 84, c["pink"], `<circle r="9.5"/><path d="M-9.5 0h19M0-9.5c-6 6-6 13 0 19M0-9.5c6 6 6 13 0 19"/>`},
		{"TCP", 136, c["blue"], `<ellipse cy="-6" rx="8.5" ry="3.5"/><path d="M-8.5-6V6c0 5 17 5 17 0V-6M-8.5 0c0 5 17 5 17 0"/>`},
	} {
		y := float64(lane.y)
		d := put("M92 {y}C136 {y} 136 84 180 84H240C284 84 284 {y} 334 {y}", "y", lane.y)
		// Shift the dots so that the three lanes take turns inside the shared port.
		offset := math.Mod(-(curveLength([4][2]float64{{92, y}, {136, y}, {136, 84}, {180, 84}}) + float64(i)*pitch/3), pitch)
		if offset < 0 {
			offset += pitch
		}
		tracks.WriteString(`<path d="` + d + `"/>`)
		dots.WriteString(put(`<path class="lane{i}" d="{d}" stroke="{color}" stroke-dasharray="0 48" stroke-dashoffset="{offset}"/>`,
			"i", i, "d", d, "color", lane.color, "offset", num(offset)))
		motion += put("@keyframes lane{i}{to{stroke-dashoffset:{to}}}.lane{i}{animation:lane{i} 3.2s linear infinite}", "i", i, "to", num(offset-pitch))
		box := c.put(`fill="{window}" stroke="{color}" stroke-width="2.5"`, "color", lane.color)
		ends.WriteString(put(`<rect x="12" y="{y}" width="82" height="36" rx="18" {box}/>`, "y", lane.y-18, "box", box) +
			semibold.text(lane.label, 19, 53, y+6.7, c["ink"], middle, 0) +
			c.put(`<rect x="334" y="{top}" width="58" height="42" rx="10" {box}/><g transform="translate(363 {y})" fill="none" `+
				`stroke="{ink}" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round">{icon}</g>`,
				"top", lane.y-21, "box", box, "y", lane.y, "icon", lane.icon))
	}
	// The one port is see-through, so that the traffic shows inside.
	body = c.put(`<g fill="none" stroke="{edge}" stroke-width="3">{tracks}</g>`+
		`<rect x="178" y="58" width="64" height="52" rx="14" fill="{accent}" fill-opacity=".16" stroke="{accent}" stroke-width="4"/>`+
		`<g fill="none" stroke-width="9" stroke-linecap="round">{dots}</g>{ends}`,
		"tracks", tracks.String(), "dots", dots.String(), "ends", ends.String())
	return body, motion
}

func sign(x, y int, color, stage, d string) string {
	return put(`<g transform="translate({x} {y})"><g class="sign"><circle r="15" fill="{color}" stroke="{stage}" stroke-width="4"/>`+
		`<path d="{d}" fill="none" stroke="#fff" stroke-width="3.4" stroke-linecap="round" stroke-linejoin="round"/></g></g>`,
		"x", x, "y", y, "color", color, "stage", stage, "d", d)
}

const tick, tickColor = "M-6 0l5 5 8-9", "#16a34a"

// photo is a landscape around 0,0, 124 by 92.
func photo(c colors) string {
	return c.put(`<rect x="-62" y="-46" width="124" height="92" rx="9" fill="{brand}"/><circle cx="28" cy="-18" r="10" fill="#fde68a"/>` +
		`<path d="M-62 30L-26-10-2 16 16-2 62 34V37a9 9 0 0 1-9 9H-53a9 9 0 0 1-9-9z" fill="#fff" opacity=".85"/>`)
}

// sceneFiles sends a photo from a phone into a folder at home.
func sceneFiles(c colors) (body, motion string) {
	body = c.put(`<rect x="62" y="14" width="72" height="140" rx="13" fill="{window}" stroke="{soft}" stroke-width="4"/>`+
		`<path d="M90 142h16" stroke="{soft}" stroke-width="4" stroke-linecap="round"/><g transform="translate(98 76) scale(.42)">{photo}</g>`+
		`<path d="M158 76h60" stroke="{soft}" stroke-width="5" stroke-linecap="round" stroke-dasharray="0 12"/>`+
		`<path d="M242 50a10 10 0 0 1 10-10h34a10 10 0 0 1 8 4l7 9h71a10 10 0 0 1 10 10v77a10 10 0 0 1-10 10H252a10 10 0 0 1-10-10z" fill="{brand}"/>`+
		`<g class="send"><g transform="translate(312 78) scale(.42)">{photo}</g></g>`+
		`<path d="M242 108h140v32a10 10 0 0 1-10 10H252a10 10 0 0 1-10-10z" fill="{accent}"/>`, "photo", photo(colors{"brand": "#0e7490"})) +
		sign(378, 44, tickColor, c["stage"], tick)
	return body, appear("sign", 64, 5, 9, "scale(.8)") + send
}

func sceneDuplicate(c colors) (body, motion string) {
	photo := photo(c)
	body = `<g transform="translate(112 74)">` + photo + "</g>" +
		medium.text("beach.jpg", 16, 112, 145, c["ink"], middle, 0) +
		c.put(`<path d="M193 66h22M193 80h22" stroke="{accent}" stroke-width="5" stroke-linecap="round"/>`) +
		`<g class="copy" opacity=".4" transform="translate(300 74) scale(.82)">` + photo + "</g>" +
		medium.text("beach (2).webp", 16, 300, 145, c["ink"], middle, 0) +
		sign(168, 32, tickColor, c["stage"], tick) +
		sign(349, 38, c["brand"], c["stage"], "M-5.5 0h11") +
		c.put(`<path class="scan" d="M40 16v114" stroke="{accent}" stroke-width="4" stroke-linecap="round" opacity="0"/>`)
	return body, appear("sign", 66, 5, 9, "scale(.8)") +
		"@keyframes copy{0%,30%,66%,to{opacity:.4}34%,62%{opacity:1}}.copy{animation:copy 9s linear infinite}" +
		"@keyframes scan{0%,34%{opacity:0;transform:none}37%{opacity:1;transform:none;animation-timing-function:" + easeInOut +
		"}62%{opacity:1;transform:translateX(330px)}65%,to{opacity:0;transform:translateX(330px)}}.scan{animation:scan 9s linear infinite}"
}

func sceneCompress(c colors) (body, motion string) {
	for i, file := range []struct {
		name  string
		share float64
	}{{"photo.jpg", 0.3}, {"film.mov", 0.44}, {"report.pdf", 0.62}} {
		y, from := 40+i*44, 42+i*3
		_, label := semibold.place(file.name, 19, 0)
		body += semibold.text(file.name, 19, 118-label, float64(y)+6.5, c["ink"], start, 0) +
			c.put(`<rect x="134" y="{top}" width="214" height="24" rx="7" fill="{window}" stroke="{edge}" stroke-width="1.5"/>`+
				`<rect class="size{i}" x="134" y="{top}" width="{w}" height="24" rx="7" fill="{fill}"/>`+
				`<path class="sign" d="M364 {y}l5 5 9-10" fill="none" stroke="{good}" stroke-width="3.4" stroke-linecap="round" stroke-linejoin="round"/>`,
				"top", y-12, "i", i, "w", num(214*file.share), "y", y)
		motion += put("@keyframes size{i}{0%,30%{opacity:1;transform:none}34%{opacity:0;transform:none}34.01%{opacity:0;transform:{full}}"+
			"38%,{from}%{opacity:1;transform:{full};animation-timing-function:{ease}}{to}%,to{opacity:1;transform:none}}"+
			".size{i}{transform-box:fill-box;transform-origin:left;animation:size{i} 9s linear infinite}",
			"i", i, "full", "scaleX("+decimals(1/file.share, 3)+")", "from", from, "ease", easeInOut, "to", from+18)
	}
	return body, motion + appear("sign", 67, 5, 9, "scale(.8)")
}

// send moves a part from the left side to the right one.
const send = "@keyframes send{0%,30%{opacity:1;transform:none}34%{opacity:0;transform:none}34.01%{opacity:0;transform:translateX(-214px)}" +
	"38%,40%{opacity:1;transform:translateX(-214px);animation-timing-function:" + easeInOut +
	"}62%,to{opacity:1;transform:none}}.send{animation:send 9s linear infinite}"

// layer is one of an image, seen from above.
func layer(x, y, width float64, color, edge string) string {
	down := width * 15 / 52
	return put(`<path d="M{x} {y}l{w} {down}-{w} {down}-{w}-{down}z" fill="{color}" stroke="{edge}" stroke-width="3" stroke-linejoin="round"/>`,
		"x", num(x), "y", num(y-down), "w", width, "down", num(down), "color", color, "edge", edge)
}

func sceneStorage(c colors) (body, motion string) {
	for _, x := range []float64{98, 312} {
		for _, y := range []float64{130, 108, 86} {
			body += layer(x, y, 52, c["soft"], c["stage"])
		}
	}
	body += c.put(`<path d="M166 64h80" stroke="{soft}" stroke-width="5" stroke-linecap="round" stroke-dasharray="0 12"/>`) +
		layer(98, 64, 52, c["brand"], c["accent"]) +
		`<g class="send">` + layer(312, 64, 52, c["brand"], c["accent"]) + "</g>" +
		sign(366, 40, tickColor, c["stage"], tick)
	return body, appear("sign", 64, 5, 9, "scale(.8)") +
		send
}
