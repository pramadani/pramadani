package main

import "slices"

// spot is a box: left, top, width, and height.
type spot [4]int

// way goes from one box to the next. Something goes along at that second.
type way struct{ d, second string }

type layout struct {
	width, height                                   float64
	push, build, store, run, tunnel, port, visitors spot
	ways                                            []way
}

var wide = layout{
	846, 416, spot{2, 98, 118, 72}, spot{152, 2, 244, 264}, spot{428, 52, 160, 164}, spot{620, 2, 224, 264}, spot{428, 308, 176, 68},
	spot{668, 308, 176, 68}, spot{152, 308, 244, 68},
	[]way{
		{"M120 134H152", "0.5"}, {"M396 134H428", "4.6"}, {"M588 134H620", "6.2"}, {"M690 266C690 292 516 282 516 308", "8"},
		{"M756 266V308", "8"}, {"M428 342H396", "9.4"}, {"M756 376C756 400 756 400 730 400H300C274 400 274 400 274 376", "9.4"},
	},
}

var tall = layout{
	340, 1044, spot{2, 2, 336, 68}, spot{2, 106, 336, 272}, spot{2, 414, 336, 126}, spot{2, 576, 336, 256}, spot{2, 868, 162, 68},
	spot{176, 868, 162, 68}, spot{2, 972, 336, 68},
	[]way{
		{"M170 70V106", "0.5"}, {"M170 378V414", "4.6"}, {"M170 540V576", "6.2"}, {"M83 832V868", "8"}, {"M257 832V868", "8"},
		{"M83 936V972", "9.4"}, {"M257 936V972", "9.4"},
	},
}

// jobs run on the PC at the same time. part is how long each takes, of the longest.
var jobs = []struct {
	name string
	part float64
}{{"Tests", 0.62}, {"Linux", 0.5}, {"Windows", 0.78}, {"Android", 1}, {"Docker images", 0.7}}

var onServer = []string{"karali", "tw-builder", "flare-tunnel", "web-tunnel", "one-port", "app-storage"}

// pipeline goes from a push to the visitors. It lights up box after box, and is complete without that.
func pipeline(t *theme, compact bool) string {
	place := wide
	if compact {
		place = tall
	}
	soft, back, edge := t.pick("#5d5d6b", "#a9a9b8"), t.pick("#ffffff", "#18181d"), t.pick("#d5d5e0", "#34343d")
	green, rose := t.pick("#15803d", "#4ade80"), t.pick("#be185d", "#f472b6")
	sky, orange, purple := t.pick("#2563eb", "#60a5fa"), t.pick("#c2410c", "#fb923c"), t.pick("#7c3aed", "#a78bfa")
	var s shapes

	body := ""
	motion := "@keyframes lit{0%,17%,to{opacity:0}3%,11%{opacity:1}}" +
		"@keyframes go{0%{opacity:1;stroke-dashoffset:.3}8%{opacity:1;stroke-dashoffset:-1}8.01%,to{opacity:0;stroke-dashoffset:-1}}"
	for i, w := range place.ways {
		body += put(`<path d="{d}" fill="none" stroke="{soft}" stroke-width="3" stroke-linecap="round" stroke-dasharray="0 8" marker-end="url(#to)"/>`+
			`<path class="go{i}" d="{d}" pathLength="1" fill="none" stroke="{ink}" stroke-width="4" stroke-linecap="round" `+
			`stroke-dasharray=".3 2" stroke-dashoffset=".3" opacity="0"/>`, "i", i, "d", w.d, "soft", soft, "ink", t.ink)
		motion += put(".go{i}{animation:go 12s linear {second}s infinite}", "i", i, "second", w.second)
	}

	box := func(key string, at spot, color, title, note, second, inside string) {
		body += put(`<g transform="translate({x} {y})"><rect width="{w}" height="{h}" rx="16" fill="{back}" stroke="{edge}" stroke-width="1.5"/>`+
			`<rect class="lit {key}" width="{w}" height="{h}" rx="16" fill="none" stroke="{color}" stroke-width="2.5" opacity="0"/>`,
			"x", at[0], "y", at[1], "w", at[2], "h", at[3], "back", back, "edge", edge, "key", key, "color", color) +
			s.write(extrabold, title, 18, 16, 30, color, start, -0.01) + s.write(medium, note, 14.5, 16, 52, soft, start, 0) + inside + "</g>"
		motion += put(".{key}{animation:lit 12s ease-in-out {second}s infinite}", "key", key, "second", second)
	}

	box("push", place.push, t.ink, "GitHub", "Push to main", "0", "")

	const left = 142
	bars, step := "", 39
	if compact {
		step = 40
	}
	for i, job := range jobs {
		y := 84 + i*step
		bars += s.write(semibold, job.name, 15.5, 16, float64(y)+5.5, t.ink, start, 0) +
			put(`<rect x="{x}" y="{y}" width="{w}" height="12" rx="6" fill="{edge}"/>`+
				`<rect class="job{i}" x="{x}" y="{y}" width="{w}" height="12" rx="6" fill="{green}"/>`,
				"i", i, "x", left, "y", y-6, "w", place.build[2]-left-16, "edge", edge, "green", green)
		motion += put("@keyframes job{i}{0%,3%{opacity:1;transform:none}6%{opacity:0;transform:none}6.01%{opacity:0;transform:scaleX(0)}"+
			"13%{opacity:1;transform:scaleX(0);animation-timing-function:{ease}}{end}%,to{opacity:1;transform:none}}"+
			".job{i}{transform-box:fill-box;transform-origin:left;animation:job{i} 12s linear infinite}",
			"i", i, "ease", easeInOut, "end", num(15+job.part*20))
	}
	box("build", place.build, green, "My PC", "Woodpecker, one build image", "1.3", bars)

	x, top, note := 80.0, 88.0, "Releases, images"
	if compact {
		x, top, note = 276, 46, "Releases and images"
	}
	layers := layer(x, top+30, 42, "#85859a", back) + layer(x, top+15, 42, "#85859a", back) + layer(x, top, 42, rose, back)
	if compact {
		layers += s.write(medium, "Only layers that changed are sent", 14.5, 16, 104, soft, start, 0)
	} else {
		layers += s.write(medium, "Only new layers", 14.5, 80, 148, soft, middle, 0)
	}
	box("store", place.store, rose, "App Storage", note, "5.4", layers)

	const size = 48
	apps, apart := "", size+float64(place.run[2]-2*20-3*size)/2
	for i, key := range onServer {
		p := projects[slices.IndexFunc(projects, func(p project) bool { return p.key == key })]
		apps += p.draw(20+float64(i%3)*apart, float64(72+i/3*62), size)
	}
	for i, text := range []string{"Docker Compose, healthy", "Set up by Ansible"} {
		y := place.run[3] - 46 + i*25
		apps += put(`<path d="M18 {y}l4.5 4.5 8-9" fill="none" stroke="{green}" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"/>`,
			"y", y, "green", green) + s.write(medium, text, 14.5, 39, float64(y+5), soft, start, 0)
	}
	box("run", place.run, sky, "VPS", "1 core, 2 GB of RAM", "7", apps)
	box("tunnel", place.tunnel, orange, "Flare Tunnel", "Cloudflare Tunnel", "8.7", "")
	box("port", place.port, purple, "One Port", "SSH, HTTPS, more", "8.7", "")
	box("visitors", place.visitors, t.ink, "Visitors", "Websites, apps, downloads", "10", "")

	defs := put(`<marker id="to" viewBox="0 0 10 10" refX="10" refY="5" markerWidth="11" markerHeight="11" markerUnits="userSpaceOnUse" `+
		`orient="auto"><path d="M2 1l5 4-5 4" fill="none" stroke="{soft}" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></marker>`,
		"soft", soft) + s.defs.String()
	return svg(place.width, place.height, body, motion, defs)
}
