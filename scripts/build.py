# /// script
# requires-python = ">=3.12"
# dependencies = ["fonttools", "brotli", "uharfbuzz"]
# ///
"""Draws every picture in the README. Run it with: uv run scripts/build.py

GitHub shows the pictures as plain images, so each file has to stand on its own: text is outlined, colors are written
out, and everything that moves is CSS inside the file. Without motion a picture shows its finished state.
"""

import io
from math import cos, pi, sin
from pathlib import Path

import uharfbuzz as hb
from fontTools.pens.svgPathPen import SVGPathPen
from fontTools.pens.transformPen import TransformPen
from fontTools.ttLib import TTFont
from fontTools.varLib.instancer import instantiateVariableFont

ROOT = Path(__file__).resolve().parent.parent
ASSETS = ROOT / "assets"
FONT = ROOT / "scripts/font/schibsted-grotesk-latin-wght-normal.woff2"
LIMIT = 50_000  # bytes, for each file

EASE_OUT = "cubic-bezier(.23,1,.32,1)"
EASE_IN_OUT = "cubic-bezier(.77,0,.175,1)"

BLUE, VIOLET, PINK = "#3b5bff", "#8448ff", "#ec4899"

THEMES = {
    "light": {"ground": "#f5f4ff", "ink": "#121218", "pill": "#ebebf2", "glow": 0.42},
    "dark": {"ground": "#101014", "ink": "#f3f3f6", "pill": "#26262d", "glow": 0.62},
}


def num(value):
    text = f"{value:.1f}".rstrip("0").rstrip(".")
    return "0" if text == "-0" else text


def mix(color, share, base):
    """share of color over base, like color-mix() in CSS."""
    a, b = ([int(c[i : i + 2], 16) for i in (1, 3, 5)] for c in (color, base))
    return "#" + "".join(f"{round(x * share + y * (1 - share)):02x}" for x, y in zip(a, b))


class Face:
    """One weight of the typeface, as outlines."""

    def __init__(self, weight):
        font = instantiateVariableFont(TTFont(FONT), {"wght": weight})
        font.flavor = None
        data = io.BytesIO()
        font.save(data)
        self.glyphs = font.getGlyphSet()
        self.order = font.getGlyphOrder()
        self.units = font["head"].unitsPerEm
        self.shaper = hb.Font(hb.Face(data.getvalue()))

    def place(self, text, size, tracking=0.0):
        """Every glyph with its x, and the width of the whole text."""
        buffer = hb.Buffer()
        buffer.add_str(text)
        buffer.guess_segment_properties()
        hb.shape(self.shaper, buffer, {"kern": True, "liga": False})
        scale, x, placed = size / self.units, 0.0, []
        for info, position in zip(buffer.glyph_infos, buffer.glyph_positions):
            placed.append((self.order[info.codepoint], x + position.x_offset * scale))
            x += position.x_advance * scale + tracking * size
        return placed, x - tracking * size

    def outline(self, glyph, size, x=0.0, y=0.0):
        scale = size / self.units
        pen = SVGPathPen(self.glyphs, ntos=num)
        self.glyphs[glyph].draw(TransformPen(pen, (scale, 0, 0, -scale, x, y)))
        return pen.getCommands()

    def text(self, text, size, x, y, fill, anchor="start", tracking=0.0):
        placed, width = self.place(text, size, tracking)
        x -= {"start": 0, "middle": width / 2}[anchor]
        d = "".join(self.outline(glyph, size, x + dx, y) for glyph, dx in placed)
        return f'<path fill="{fill}" d="{d}"/>'


MEDIUM, SEMIBOLD, EXTRABOLD = Face(500), Face(600), Face(800)


def svg(width, height, body, motion="", defs=""):
    """Motion only exists for people who have not asked for less of it."""
    style = f"<style>@media (prefers-reduced-motion:no-preference){{{motion}}}</style>" if motion else ""
    defs = f"<defs>{defs}</defs>" if defs else ""
    return (
        f'<svg xmlns="http://www.w3.org/2000/svg" width="{num(width)}" height="{num(height)}" '
        f'viewBox="0 0 {num(width)} {num(height)}">{style}{defs}{body}</svg>\n'
    )


# Banner

PHRASES = ("Connecting devices.", "Connecting chats.", "Connecting documents.")
TYPE, ERASE, HOLD, GAP = 0.08, 0.035, 2.6, 0.5  # seconds: a letter, a letter, a phrase, between phrases


def typed(face, size, center, y, ink):
    """The phrases, typed and erased letter by letter. The first one is complete when the picture appears."""
    total = sum(len(p) * (TYPE + ERASE) + HOLD + GAP for p in PHRASES)

    def percent(seconds):
        return seconds % total / total * 100

    shapes, letters, rules, caret = {}, [], [], []
    start = -len(PHRASES[0]) * TYPE  # the loop begins when the first phrase is done
    for number, phrase in enumerate(PHRASES):
        placed, width = face.place(phrase, size)
        left = center - width / 2
        edges = [left + x for _, x in placed] + [left + width]
        erase = start + len(phrase) * TYPE + HOLD
        caret.append((percent(start), left))
        for i, (glyph, _) in enumerate(placed):
            on = percent(start + (i + 1) * TYPE)
            off = percent(erase + (len(phrase) - i) * ERASE)
            caret += [(on, edges[i + 1]), (off, edges[i])]
            d = face.outline(glyph, size)
            if not d:
                continue  # a space
            key = shapes.setdefault(d, f"g{len(shapes)}")
            name = f"l{number}-{i}"
            letters.append(f'<use href="#{key}" x="{num(edges[i])}" y="{num(y)}" class="{name}"/>')
            frames = sorted([(on, 1), (off, 0)])
            if frames[0][0] > 0:
                frames.insert(0, (0, 1 if number == 0 else 0))
            steps = "".join(f"{at:.2f}%{{opacity:{value}}}" for at, value in frames)
            rules.append(f"@keyframes {name}{{{steps}}}.{name}{{animation:{name} {total:.2f}s step-end infinite}}")
        start = erase + len(phrase) * ERASE + GAP

    steps = "".join(f"{at:.2f}%{{transform:translateX({num(x)}px)}}" for at, x in sorted(caret))
    rules.append(f"@keyframes caret{{{steps}}}.caret{{animation:caret {total:.2f}s step-end infinite}}")
    rules.append("@keyframes blink{50%{opacity:0}}.blink{animation:blink 1.1s step-end infinite}")
    rules.append(".still{display:none}.typed{display:inline}")
    mark = (
        f'<g class="caret"><rect class="blink" x="3" y="{num(y - size * 0.78)}" width="{num(size * 0.09)}" '
        f'height="{num(size)}" rx="1"/></g>'
    )
    defs = "".join(f'<path id="{key}" d="{d}"/>' for d, key in shapes.items())
    return f'<g class="typed" display="none" fill="{ink}">{"".join(letters)}{mark}</g>', "".join(rules), defs


def banner(theme, compact):
    t = THEMES[theme]
    width, height = (340, 260) if compact else (846, 350)
    center = width / 2
    name_size, line_size = (58, 20) if compact else (146, 32)
    name_y, line_y = (130, 173) if compact else (194, 258)

    # Clouds of color. A gradient that fades out is already soft, so nothing needs a costly blur filter.
    clouds = [
        # color, x, y, radius x, radius y, drift x, drift y, growth, seconds
        (BLUE, 0.10, 0.18, 0.52, 0.80, 0.16, 0.14, 1.12, 19),
        (VIOLET, 0.50, 0.02, 0.56, 0.86, -0.10, 0.16, 1.16, 23),
        (PINK, 0.92, 0.22, 0.50, 0.80, -0.15, 0.12, 1.10, 21),
        (BLUE, 0.80, 1.05, 0.44, 0.56, -0.18, -0.10, 1.14, 27),
        (PINK, 0.20, 1.08, 0.42, 0.52, 0.18, -0.08, 1.12, 25),
    ]
    defs = shapes = motion = ""
    for i, (color, x, y, rx, ry, dx, dy, growth, seconds) in enumerate(clouds):
        glow = t["glow"] * (1 if i < 3 else 0.6)
        defs += (
            f'<radialGradient id="c{i}"><stop stop-color="{color}" stop-opacity="{glow:.2f}"/>'
            f'<stop offset=".5" stop-color="{color}" stop-opacity="{glow * 0.42:.2f}"/>'
            f'<stop offset="1" stop-color="{color}" stop-opacity="0"/></radialGradient>'
        )
        shapes += (
            f'<ellipse class="c{i}" cx="{num(x * width)}" cy="{num(y * height)}" rx="{num(rx * width)}" '
            f'ry="{num(ry * height)}" fill="url(#c{i})"/>'
        )
        motion += (
            f"@keyframes c{i}{{to{{transform:translate({num(dx * width)}px,{num(dy * height)}px) scale({growth})}}}}"
            f".c{i}{{transform-box:fill-box;transform-origin:center;"
            f"animation:c{i} {seconds}s ease-in-out infinite alternate}}"
        )

    line, line_motion, line_defs = typed(SEMIBOLD, line_size, center, line_y, t["ink"])
    complete = ["Connecting devices, chats, and documents."]
    if compact:
        complete = ["Connecting devices,", "chats, and documents."]
    still = "".join(
        SEMIBOLD.text(text, line_size, center, line_y + i * line_size * 1.35, t["ink"], "middle")
        for i, text in enumerate(complete)
    )
    defs += f'<clipPath id="card"><rect width="{width}" height="{height}" rx="{20 if compact else 28}"/></clipPath>'
    body = (
        f'<g clip-path="url(#card)"><rect width="{width}" height="{height}" fill="{t["ground"]}"/>{shapes}</g>'
        + EXTRABOLD.text("Pramadani", name_size, center, name_y, t["ink"], "middle", -0.04)
        + f'<g class="still">{still}</g>{line}'
    )
    return svg(width, height, body, motion + line_motion, defs + line_defs)


# Menu

OUT = "M2.5 9.5 9.5 2.5M4 2.5h5.5V8"
DOWN = "M6 1.5v9M2 6.5l4 4 4-4"
PILLS = {
    "website": ("Website", OUT),
    "projects": ("Projects", DOWN),
    "open-source": ("Open source", DOWN),
    "linkedin": ("LinkedIn", OUT),
}


def pill(theme, label, icon, main):
    t = THEMES[theme]
    back, ink = (t["ink"], t["ground"]) if main else (t["pill"], t["ink"])
    size, side, gap = 16, 14, 6
    text = SEMIBOLD.place(label, size)[1]
    width = round(side * 2 + text + gap + 12)
    # The empty 2 on the sides and 4 above and below keep the buttons apart.
    body = (
        f'<rect x="2" y="4" width="{width}" height="44" rx="22" fill="{back}"/>'
        + SEMIBOLD.text(label, size, 2 + side, 31.5, ink)
        + f'<path transform="translate({num(2 + side + text + gap)} 20)" fill="none" stroke="{ink}" '
        f'stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" d="{icon}"/>'
    )
    return svg(width + 4, 52, body)


# Project cards

LINE = 'fill="none" stroke="#fff" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"'
LOGOS = {
    "karali": f'<path {LINE} d="M11 8v16M22 8l-9 8 9 8"/>',
    "tw-builder": f'<path {LINE} d="M18.5 6.5h-9v19h13v-15zM14 15.5h4M14 20.5h4"/>',
    "flare-tunnel": f'<path {LINE} d="M6.5 25v-8.5a9.5 9.5 0 0 1 19 0V25"/>'
    '<path fill="#fff" d="M16 12.5l1.7 4.8 4.8 1.7-4.8 1.7L16 25.5l-1.7-4.8L9.5 19l4.8-1.7z"/>',
    "web-tunnel": f'<path {LINE} d="M8 21v-3a8 8 0 0 1 16 0v3"/><g fill="#fff"><circle cx="8" cy="22" r="3"/>'
    '<circle cx="24" cy="22" r="3"/><circle cx="16" cy="22" r="1.5"/></g>',
    "one-port": f'<path {LINE} d="M11 16h12M16 16l6-6.5M16 16l6 6.5"/><g fill="#fff"><circle cx="8.5" cy="16" r="3"/>'
    '<circle cx="23" cy="8.5" r="2.25"/><circle cx="24.5" cy="16" r="2.25"/><circle cx="23" cy="23.5" r="2.25"/></g>',
    "duplicate-finder": f'<path {LINE} d="M8.5 20.5a2 2 0 0 1-2-2v-10a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2"/>'
    '<rect x="11.5" y="11.5" width="14" height="14" rx="2.5" fill="#fff"/>',
    "compress": f'<path {LINE} d="M11 6l5 5 5-5M7 16h18M11 26l5-5 5 5"/>',
    "app-storage": '<path fill="#fff" d="M16 6l10 5-10 5-10-5z"/><path fill="none" stroke="#fff" stroke-width="2.5" '
    'stroke-linecap="round" stroke-linejoin="round" d="M7 16.5l9 4.5 9-4.5M7 21.5l9 4.5 9-4.5"/>',
}


def logo(project, x, y, size, brand):
    return (
        f'<svg x="{num(x)}" y="{num(y)}" width="{size}" height="{size}" viewBox="0 0 32 32">'
        f'<rect width="32" height="32" rx="8" fill="{brand}"/>{LOGOS[project]}</svg>'
    )


def appear(name, start, seconds, hidden, length=5):
    """A part that leaves with the rest at 34% of the loop and comes back at start. 0% and 100% are the finished state."""
    return (
        f"@keyframes {name}{{0%,30%{{opacity:1;transform:none}}34%{{opacity:0;transform:none}}"
        f"34.01%{{opacity:0;transform:{hidden}}}{start}%{{opacity:0;transform:{hidden};"
        f"animation-timing-function:{EASE_OUT}}}{start + length}%,to{{opacity:1;transform:none}}}}"
        f".{name}{{transform-box:fill-box;transform-origin:center;animation:{name} {seconds}s linear infinite}}"
    )


def cat(outline=""):
    """The cat in the video and on the sticker, around 0,0 and about 64 wide."""
    head = "M-30 6C-32-10-32-26-27-33-19-31-13-26-10-23-4-25 4-25 10-23 13-26 19-31 27-33 32-26 32-10 30 6 28 24 14 31 0 31S-28 24-30 6Z"
    dark = 'fill="none" stroke="#3b2506" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round"'
    edge = f'<path d="{head}" fill="{outline}" stroke="{outline}" stroke-width="13" stroke-linejoin="round"/>'
    return (
        (edge if outline else "") + f'<path d="{head}" fill="#fbbf24"/>'
        '<g fill="#3b2506"><circle cx="-12" r="3.6"/><circle cx="12" r="3.6"/></g>'
        f'<path d="M-7 10c2 4 6 4 7 0 1 4 5 4 7 0" {dark}/>'
        '<g fill="#f97316" opacity=".55"><circle cx="-19" cy="9" r="4"/><circle cx="19" cy="9" r="4"/></g>'
    )


def scene_karali(c):
    seconds = 10
    motion = (
        appear("video", 36, seconds, "translateY(10px)")
        + appear("sticker", 66, seconds, "scale(.92)")
        + "@keyframes play{0%,34%{transform:none}34.01%,42%{transform:scaleX(0)}64%,to{transform:none}}"
        + f".play{{transform-box:fill-box;transform-origin:left;animation:play {seconds}s linear infinite}}"
        + "@keyframes tilt{from{transform:rotate(-5deg)}to{transform:rotate(5deg)}}"
        + ".tilt{animation:tilt 2.5s ease-in-out infinite alternate}"
    )
    body = (
        # The video that was sent, on the right as in any chat.
        f'<g class="video"><path d="M218 10h162c6 0 10 0 14-2-4 5-6 9-6 16v120a14 14 0 0 1-14 14H218a14 14 0 0 1-14-14V24a14 14 0 0 1 14-14z" fill="{c["bubble"]}"/>'
        f'<rect x="212" y="18" width="168" height="112" rx="8" fill="{c["brand"]}"/>'
        f'<g transform="translate(296 67)"><g class="tilt">{cat()}</g></g>'
        '<path d="M224 38v-10l8.5 5z" fill="#fff" stroke="#fff" stroke-width="2" stroke-linejoin="round"/>'
        '<rect x="222" y="117" width="148" height="5" rx="2.5" fill="#fff" opacity=".4"/>'
        '<rect class="play" x="222" y="117" width="148" height="5" rx="2.5" fill="#fff"/>'
        # Sent and read.
        f'<path d="M351 145l5 5 10-11M361 149l1 1 10-11" fill="none" stroke="{c["accent"]}" stroke-width="2.4" '
        'stroke-linecap="round" stroke-linejoin="round"/></g>'
        # The sticker that came back.
        f'<g class="sticker"><g transform="translate(102 86) scale(1.4)"><g class="tilt">{cat("#fff")}</g></g></g>'
    )
    return body, motion


def scene_tw(c):
    seconds = 11
    rows = ("# Report", "## Chapter 1", "Body text", "![Chart]")
    starts = (38, 46, 54, 62)
    brand, words, tint = c["brand"], mix(c["brand"], 0.16, "#d3d8e0"), mix(c["brand"], 0.12, "#ffffff")
    parts = (
        '<rect x="284" y="24" width="72" height="11" rx="3" fill="#1c2433"/>',
        f'<rect x="272" y="48" width="46" height="8" rx="2.5" fill="{brand}"/>',
        f'<path d="M274.5 67h91M274.5 77h91M274.5 87h56" stroke="{words}" stroke-width="5" stroke-linecap="round"/>',
        f'<rect x="272" y="100" width="96" height="46" rx="4" fill="{tint}"/>'
        f'<path d="M292 138v-14M311 138v-22M330 138v-10M349 138v-29" stroke="{brand}" stroke-width="11"/>',
    )
    body = (
        f'<rect x="20" y="14" width="184" height="140" rx="10" fill="{c["window"]}" stroke="{c["edge"]}"/>'
        f'<rect x="258" y="8" width="124" height="152" rx="6" fill="#fff" stroke="{c["edge"]}"/>'
    )
    motion = ""
    for i, (row, part, start) in enumerate(zip(rows, parts, starts)):
        y = 22 + i * 32
        body += f'<rect class="row{i}" x="26" y="{y}" width="172" height="28" rx="6" fill="{c["accent"]}" opacity="0"/>'
        body += MEDIUM.text(row, 19, 36, y + 20.5, c["ink"])
        body += f'<g class="part{i}">{part}</g>'
        motion += appear(f"part{i}", start, seconds, "translateX(-56px)", 7)
        motion += (
            f"@keyframes row{i}{{0%,{start - 2}%{{opacity:0}}{start}%,{start + 5}%{{opacity:.2}}"
            f"{start + 9}%,to{{opacity:0}}}}.row{i}{{animation:row{i} {seconds}s linear infinite}}"
        )
    return body, motion


def scene_flare(c):
    road = "M108 95C160 95 160 46 208 46S252 84 264 84"
    accent, soft = c["accent"], c["soft"]
    body = (
        # Home, with a computer in it.
        f'<path d="M20 74 78 24l58 50M34 64v78h88V64" fill="none" stroke="{soft}" stroke-width="4" stroke-linecap="round" stroke-linejoin="round"/>'
        f'<path d="M78 114v14M64 129h28" stroke="{accent}" stroke-width="4" stroke-linecap="round"/>'
        f'<path d="{road}" fill="none" stroke="{c["edge"]}" stroke-width="3"/>'
        f'<path class="data" d="{road}" fill="none" stroke="{accent}" stroke-width="8" stroke-linecap="round" stroke-dasharray="0 24"/>'
        f'<rect x="50" y="76" width="56" height="38" rx="5" fill="{c["window"]}" stroke="{accent}" stroke-width="4"/>'
        f'<path d="M62 88l6 6-6 6M74 101h10" fill="none" stroke="{accent}" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"/>'
        # The browser at the other end.
        f'<rect x="266" y="26" width="122" height="116" rx="10" fill="{c["window"]}" stroke="{soft}" stroke-width="4"/>'
        f'<rect x="278" y="38" width="98" height="12" rx="6" fill="{c["edge"]}"/>'
        f'<rect class="load a" x="278" y="60" width="98" height="38" rx="5" fill="{accent}"/>'
        f'<rect class="load b" x="278" y="107" width="98" height="7" rx="3.5" fill="{soft}"/>'
        f'<rect class="load d" x="278" y="121" width="62" height="7" rx="3.5" fill="{soft}"/>'
    )
    motion = (
        "@keyframes data{to{stroke-dashoffset:-24}}.data{animation:data 1.6s linear infinite}"
        "@keyframes load{from{opacity:.45}to{opacity:1}}.load{animation:load 2.4s ease-in-out infinite alternate}"
        ".b{animation-delay:-2s}.d{animation-delay:-1.6s}"
    )
    return body, motion


def scene_web(c):
    seconds = 10
    accent, soft = c["accent"], c["soft"]
    screen = f'fill="{c["window"]}" stroke="{soft}" stroke-width="4"'
    # Both screens show the same game, so both balls move together.
    game = (
        f'<rect x="-30" y="12" width="60" height="5" rx="2.5" fill="{accent}"/>'
        f'<g class="run"><circle class="hop" cy="5" r="6" fill="{c["ball"]}"/></g>'
    )
    reach = 'class="reach" pathLength="1" stroke-dasharray="1 2"'
    body = (
        f'<rect x="28" y="38" width="112" height="76" rx="8" {screen}/>'
        f'<path d="M18 126h132" stroke="{soft}" stroke-width="7" stroke-linecap="round"/>'
        f'<g transform="translate(84 81) scale(1.3)">{game}</g>'
        f'<rect x="300" y="20" width="76" height="128" rx="12" {screen}/>'
        f'<path d="M330 137h16" stroke="{soft}" stroke-width="4" stroke-linecap="round"/>'
        f'<g transform="translate(338 80) scale(.95)">{game}</g>'
        # Each device reaches out, and they meet halfway.
        f'<g class="link" fill="none" stroke="{accent}" stroke-width="4" stroke-linecap="round">'
        f'<path {reach} d="M156 78h64"/><path {reach} d="M284 78h-64"/></g>'
        f'<g class="meet"><circle cx="220" cy="78" r="15" fill="{accent}"/><path d="M213 78.5l5 5 9-10" fill="none" '
        f'stroke="{c["stage"]}" stroke-width="3.5" stroke-linecap="round" stroke-linejoin="round"/></g>'
    )
    motion = (
        appear("meet", 62, seconds, "scale(.9)")
        + "@keyframes link{0%,30%{opacity:1}34%,42%{opacity:0}42.01%,to{opacity:1}}"
        + f".link{{animation:link {seconds}s linear infinite}}"
        + "@keyframes reach{0%,34%{stroke-dashoffset:0}34.01%,42%{stroke-dashoffset:1;"
        + f"animation-timing-function:{EASE_IN_OUT}}}62%,to{{stroke-dashoffset:0}}}}"
        + f".reach{{animation:reach {seconds}s linear infinite}}"
        + "@keyframes run{from{transform:translateX(-22px)}to{transform:translateX(22px)}}"
        + ".run{animation:run 3s ease-in-out infinite alternate}"
        + "@keyframes hop{to{transform:translateY(-22px)}}"
        + ".hop{animation:hop .75s cubic-bezier(.33,1,.68,1) infinite alternate}"
    )
    return body, motion


def curve_length(points, steps=400):
    total, last = 0.0, points[0]
    for i in range(1, steps + 1):
        t = i / steps
        weights = ((1 - t) ** 3, 3 * (1 - t) ** 2 * t, 3 * (1 - t) * t * t, t**3)
        here = tuple(sum(w * p[axis] for w, p in zip(weights, points)) for axis in (0, 1))
        total += ((here[0] - last[0]) ** 2 + (here[1] - last[1]) ** 2) ** 0.5
        last = here
    return total


def scene_port(c):
    pitch, seconds = 48, 3.2
    lanes = (
        ("SSH", 32, c["accent"], '<path d="M-7-6l6 6-6 6M2 7h7"/>'),
        ("HTTPS", 84, c["pink"], '<circle r="9.5"/><path d="M-9.5 0h19M0-9.5c-6 6-6 13 0 19M0-9.5c6 6 6 13 0 19"/>'),
        ("TCP", 136, c["blue"], '<ellipse cy="-6" rx="8.5" ry="3.5"/><path d="M-8.5-6V6c0 5 17 5 17 0V-6M-8.5 0c0 5 17 5 17 0"/>'),
    )
    tracks = dots = ends = motion = ""
    for i, (label, y, color, icon) in enumerate(lanes):
        d = f"M92 {y}C136 {y} 136 84 180 84H240C284 84 284 {y} 334 {y}"
        # Shift the dots so that the three lanes take turns inside the shared port.
        before = curve_length([(92, y), (136, y), (136, 84), (180, 84)])
        offset = -(before + i * pitch / 3) % pitch
        tracks += f'<path d="{d}"/>'
        dots += f'<path class="lane{i}" d="{d}" stroke="{color}" stroke-dasharray="0 {pitch}" stroke-dashoffset="{num(offset)}"/>'
        motion += (
            f"@keyframes lane{i}{{to{{stroke-dashoffset:{num(offset - pitch)}}}}}"
            f".lane{i}{{animation:lane{i} {seconds}s linear infinite}}"
        )
        box = f'fill="{c["window"]}" stroke="{color}" stroke-width="2.5"'
        ends += (
            f'<rect x="12" y="{y - 18}" width="82" height="36" rx="18" {box}/>'
            + SEMIBOLD.text(label, 19, 53, y + 6.7, c["ink"], "middle")
            + f'<rect x="334" y="{y - 21}" width="58" height="42" rx="10" {box}/>'
            f'<g transform="translate(363 {y})" fill="none" stroke="{c["ink"]}" stroke-width="2.2" '
            f'stroke-linecap="round" stroke-linejoin="round">{icon}</g>'
        )
    body = (
        f'<g fill="none" stroke="{c["edge"]}" stroke-width="3">{tracks}</g>'
        # The one port, see-through so that the traffic shows inside.
        f'<rect x="178" y="58" width="64" height="52" rx="14" fill="{c["accent"]}" fill-opacity=".16" '
        f'stroke="{c["accent"]}" stroke-width="4"/>'
        f'<g fill="none" stroke-width="9" stroke-linecap="round">{dots}</g>{ends}'
    )
    return body, motion


def photo(brand):
    return (
        f'<rect x="-62" y="-46" width="124" height="92" rx="9" fill="{brand}"/><circle cx="28" cy="-18" r="10" fill="#fde68a"/>'
        '<path d="M-62 30L-26-10-2 16 16-2 62 34V37a9 9 0 0 1-9 9H-53a9 9 0 0 1-9-9z" fill="#fff" opacity=".85"/>'
    )


def sign(x, y, color, stage, d):
    return (
        f'<g transform="translate({x} {y})"><g class="sign"><circle r="15" fill="{color}" stroke="{stage}" stroke-width="4"/>'
        f'<path d="{d}" fill="none" stroke="#fff" stroke-width="3.4" stroke-linecap="round" stroke-linejoin="round"/></g></g>'
    )


def scene_duplicate(c):
    seconds = 9
    body = (
        f'<g transform="translate(112 74)">{photo(c["brand"])}</g>'
        + MEDIUM.text("beach.jpg", 16, 112, 145, c["ink"], "middle")
        + f'<path d="M193 66h22M193 80h22" stroke="{c["accent"]}" stroke-width="5" stroke-linecap="round"/>'
        f'<g class="copy" opacity=".4" transform="translate(300 74) scale(.82)">{photo(c["brand"])}</g>'
        + MEDIUM.text("beach (2).webp", 16, 300, 145, c["ink"], "middle")
        + sign(168, 32, "#16a34a", c["stage"], "M-6 0l5 5 8-9")
        + sign(349, 38, c["brand"], c["stage"], "M-5.5 0h11")
        + f'<path class="scan" d="M40 16v114" stroke="{c["accent"]}" stroke-width="4" stroke-linecap="round" opacity="0"/>'
    )
    motion = (
        appear("sign", 66, seconds, "scale(.8)")
        + "@keyframes copy{0%,30%,66%,to{opacity:.4}34%,62%{opacity:1}}"
        + f".copy{{animation:copy {seconds}s linear infinite}}"
        + "@keyframes scan{0%,34%{opacity:0;transform:none}37%{opacity:1;transform:none;"
        + f"animation-timing-function:{EASE_IN_OUT}}}62%{{opacity:1;transform:translateX(330px)}}"
        + "65%,to{opacity:0;transform:translateX(330px)}}"
        + f".scan{{animation:scan {seconds}s linear infinite}}"
    )
    return body, motion


def scene_compress(c):
    seconds = 9
    body = motion = ""
    for i, (name, share) in enumerate((("photo.jpg", 0.3), ("film.mov", 0.44), ("report.pdf", 0.62))):
        y = 40 + i * 44
        label = SEMIBOLD.place(name, 19)[1]
        body += (
            SEMIBOLD.text(name, 19, 118 - label, y + 6.5, c["ink"])
            + f'<rect x="134" y="{y - 12}" width="214" height="24" rx="7" fill="{c["window"]}" stroke="{c["edge"]}" stroke-width="1.5"/>'
            f'<rect class="size{i}" x="134" y="{y - 12}" width="{num(214 * share)}" height="24" rx="7" fill="{c["fill"]}"/>'
            f'<path class="sign" d="M364 {y}l5 5 9-10" fill="none" stroke="{c["good"]}" stroke-width="3.4" '
            'stroke-linecap="round" stroke-linejoin="round"/>'
        )
        full, start = f"scaleX({1 / share:.3f})", 42 + i * 3
        motion += (
            f"@keyframes size{i}{{0%,30%{{opacity:1;transform:none}}34%{{opacity:0;transform:none}}"
            f"34.01%{{opacity:0;transform:{full}}}38%,{start}%{{opacity:1;transform:{full};animation-timing-function:{EASE_IN_OUT}}}"
            f"{start + 18}%,to{{opacity:1;transform:none}}}}"
            f".size{i}{{transform-box:fill-box;transform-origin:left;animation:size{i} {seconds}s linear infinite}}"
        )
    return body, motion + appear("sign", 67, seconds, "scale(.8)")


def layer(x, y, color, edge, width=52):
    down = width * 15 / 52
    return (
        f'<path d="M{num(x)} {num(y - down)}l{width} {num(down)}-{width} {num(down)}-{width}-{num(down)}z" fill="{color}" '
        f'stroke="{edge}" stroke-width="3" stroke-linejoin="round"/>'
    )


def scene_storage(c):
    seconds = 9
    old = "".join(layer(x, y, c["soft"], c["stage"]) for x in (98, 312) for y in (130, 108, 86))
    body = (
        f'{old}<path d="M166 64h80" stroke="{c["soft"]}" stroke-width="5" stroke-linecap="round" stroke-dasharray="0 12"/>'
        + layer(98, 64, c["brand"], c["accent"])
        + f'<g class="send">{layer(312, 64, c["brand"], c["accent"])}</g>'
        + sign(366, 40, "#16a34a", c["stage"], "M-6 0l5 5 8-9")
    )
    motion = (
        appear("sign", 64, seconds, "scale(.8)")
        + "@keyframes send{0%,30%{opacity:1;transform:none}34%{opacity:0;transform:none}"
        + "34.01%{opacity:0;transform:translateX(-214px)}"
        + f"38%,40%{{opacity:1;transform:translateX(-214px);animation-timing-function:{EASE_IN_OUT}}}"
        + "62%,to{opacity:1;transform:none}}"
        + f".send{{animation:send {seconds}s linear infinite}}"
    )
    return body, motion


PROJECTS = {
    # name, color of the logo, accent on light, accent on dark, what it does, the picture
    "karali": ("Karali", "#16a34a", "#15803d", "#4ade80", ("Send a video on WhatsApp,", "get a sticker back."), scene_karali),
    "tw-builder": (
        "Tw Builder", "#2563eb", "#2563eb", "#60a5fa", ("Write in Markdown,", "get a PDF and DOCX report."), scene_tw,
    ),
    "flare-tunnel": (
        "Flare Tunnel", "#ea580c", "#c2410c", "#fb923c", ("Open programs on your home", "computer from anywhere."), scene_flare,
    ),
    "web-tunnel": (
        "Web Tunnel", "#0f766e", "#0f766e", "#2dd4bf",
        ("Play with friends without a public IP", "or any router setup."), scene_web,
    ),
    "one-port": (
        "One Port", "#7c3aed", "#7c3aed", "#a78bfa", ("One port for every service", "on your VPS."), scene_port,
    ),
    "duplicate-finder": (
        "Duplicate Finder", "#be185d", "#be185d", "#f472b6", ("Find copies, even in another", "format or quality."), scene_duplicate,
    ),
    "compress": (
        "Compress", "#a16207", "#854d0e", "#facc15", ("Make files smaller, with", "every result checked."), scene_compress,
    ),
    "app-storage": (
        "App Storage", "#db2777", "#be185d", "#f472b6", ("Keeps my releases and", "Docker images."), scene_storage,
    ),
}  # fmt: skip


def card(theme, project):
    name, brand, on_light, on_dark, lines, scene = PROJECTS[project]
    dark = theme == "dark"
    ink, accent = THEMES[theme]["ink"], on_dark if dark else on_light
    c = {
        "brand": brand,
        "accent": accent,
        "ink": ink,
        "soft": mix(accent, 0.12, "#8b8b98" if dark else "#7b7b88"),
        "window": mix(accent, 0.07, "#1a1a1d") if dark else "#ffffff",
        "edge": mix(accent, 0.2, "#2a2a30") if dark else mix(accent, 0.18, "#dedee6"),
        "stage": mix(accent, 0.05, "#111113") if dark else mix(accent, 0.07, "#f8f8fb"),
        "bubble": mix(accent, 0.3, "#1a1a1d") if dark else mix(accent, 0.24, "#ffffff"),
        "ball": "#fbbf24" if dark else "#d97706",
        "pink": "#f472b6" if dark else "#db2777",
        "good": "#4ade80" if dark else "#15803d",
        "fill": "#facc15" if dark else "#ca8a04",
        "blue": "#60a5fa" if dark else "#2563eb",
    }
    drawing, motion = scene(c)
    frame = 'x="5" y="5" width="410" height="314" rx="20"'
    body = (
        f'<rect {frame} fill="{c["window"]}"/><path d="M5 57h410v168H5z" fill="{c["stage"]}"/>'
        + logo(project, 21, 17, 28, brand)
        + EXTRABOLD.text(name, 22, 60, 38.7, ink, tracking=-0.02)
        + f'<path d="M331 31h11M356 25.5h11v11h-11zM381 25.5l11 11m0-11l-11 11" fill="none" stroke="{c["soft"]}" '
        'stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/>'
        f'<g transform="translate(6 57)">{drawing}</g>'
        + "".join(MEDIUM.text(line, 20, 24, 262 + i * 28, ink) for i, line in enumerate(lines))
        + f'<path d="M5 57h410M5 225h410" stroke="{c["edge"]}"/>'
        f'<rect {frame} fill="none" stroke="{c["edge"]}" stroke-width="1.5"/>'
    )
    return svg(420, 324, body, motion)


# How a change goes live

WIDE = {
    "size": (846, 416),
    "push": (2, 98, 118, 72),
    "build": (152, 2, 244, 264),
    "store": (428, 52, 160, 164),
    "run": (620, 2, 224, 264),
    "tunnel": (428, 308, 176, 68),
    "port": (668, 308, 176, 68),
    "visitors": (152, 308, 244, 68),
    "ways": (  # each with the second at which something goes along
        ("M120 134H152", 0.5), ("M396 134H428", 4.6), ("M588 134H620", 6.2), ("M690 266C690 292 516 282 516 308", 8),
        ("M756 266V308", 8), ("M428 342H396", 9.4), ("M756 376C756 400 756 400 730 400H300C274 400 274 400 274 376", 9.4),
    ),
}  # fmt: skip
TALL = {
    "size": (340, 1044),
    "push": (2, 2, 336, 68),
    "build": (2, 106, 336, 272),
    "store": (2, 414, 336, 126),
    "run": (2, 576, 336, 256),
    "tunnel": (2, 868, 162, 68),
    "port": (176, 868, 162, 68),
    "visitors": (2, 972, 336, 68),
    "ways": (
        ("M170 70V106", 0.5), ("M170 378V414", 4.6), ("M170 540V576", 6.2), ("M83 832V868", 8),
        ("M257 832V868", 8), ("M83 936V972", 9.4), ("M257 936V972", 9.4),
    ),
}  # fmt: skip
JOBS = (("Tests", 0.62), ("Linux", 0.5), ("Windows", 0.78), ("Android", 1), ("Docker images", 0.7))
ON_SERVER = ("karali", "tw-builder", "flare-tunnel", "web-tunnel", "one-port", "app-storage")


def pipeline(theme, compact):
    """From a push to the visitors. Lights up box after box, and is complete without that."""
    place, dark, seconds = TALL if compact else WIDE, theme == "dark", 12
    ink, soft = THEMES[theme]["ink"], "#a9a9b8" if dark else "#5d5d6b"
    back, edge = ("#18181d", "#34343d") if dark else ("#ffffff", "#d5d5e0")
    green, pink, blue, orange, violet = (
        ("#4ade80", "#f472b6", "#60a5fa", "#fb923c", "#a78bfa") if dark
        else ("#15803d", "#be185d", "#2563eb", "#c2410c", "#7c3aed")
    )  # fmt: skip
    body, shapes = "", {}

    def write(face, text, size, x, y, fill, anchor="start", tracking=0.0):
        """The same letter is drawn once and used many times, which keeps the file small."""
        placed, width = face.place(text, size, tracking)
        x -= width / 2 if anchor == "middle" else 0
        letters = ""
        for glyph, dx in placed:
            if d := face.outline(glyph, size):
                letters += f'<use href="#{shapes.setdefault(d, f"g{len(shapes)}")}" x="{num(x + dx)}"/>'
        return f'<g fill="{fill}" transform="translate(0 {num(y)})">{letters}</g>'

    motion = (
        "@keyframes lit{0%,17%,to{opacity:0}3%,11%{opacity:1}}"
        "@keyframes go{0%{opacity:1;stroke-dashoffset:.3}8%{opacity:1;stroke-dashoffset:-1}8.01%,to{opacity:0;stroke-dashoffset:-1}}"
    )
    for i, (d, second) in enumerate(place["ways"]):
        body += (
            f'<path d="{d}" fill="none" stroke="{soft}" stroke-width="3" stroke-linecap="round" stroke-dasharray="0 8" marker-end="url(#to)"/>'
            f'<path class="go{i}" d="{d}" pathLength="1" fill="none" stroke="{ink}" stroke-width="4" stroke-linecap="round" '
            'stroke-dasharray=".3 2" stroke-dashoffset=".3" opacity="0"/>'
        )
        motion += f".go{i}{{animation:go {seconds}s linear {second}s infinite}}"

    def box(key, color, title, note, second, inside=""):
        nonlocal body, motion
        x, y, w, h = place[key]
        body += (
            f'<g transform="translate({x} {y})"><rect width="{w}" height="{h}" rx="16" fill="{back}" stroke="{edge}" stroke-width="1.5"/>'
            f'<rect class="lit {key}" width="{w}" height="{h}" rx="16" fill="none" stroke="{color}" stroke-width="2.5" opacity="0"/>'
            + write(EXTRABOLD, title, 18, 16, 30, color, tracking=-0.01)
            + write(MEDIUM, note, 14.5, 16, 52, soft)
            + inside + "</g>"
        )  # fmt: skip
        motion += f".{key}{{animation:lit {seconds}s ease-in-out {second}s infinite}}"

    box("push", ink, "GitHub", "Push to main", 0)
    jobs, start = "", 142
    full = place["build"][2] - start - 16
    for i, (name, part) in enumerate(JOBS):
        y = 84 + i * (40 if compact else 39)
        jobs += write(SEMIBOLD, name, 15.5, 16, y + 5.5, ink)
        jobs += f'<rect x="{start}" y="{y - 6}" width="{full}" height="12" rx="6" fill="{edge}"/>'
        jobs += f'<rect class="job{i}" x="{start}" y="{y - 6}" width="{full}" height="12" rx="6" fill="{green}"/>'
        end = 15 + part * 20
        motion += (
            f"@keyframes job{i}{{0%,3%{{opacity:1;transform:none}}6%{{opacity:0;transform:none}}6.01%{{opacity:0;transform:scaleX(0)}}"
            f"13%{{opacity:1;transform:scaleX(0);animation-timing-function:{EASE_IN_OUT}}}{num(end)}%,to{{opacity:1;transform:none}}}}"
            f".job{i}{{transform-box:fill-box;transform-origin:left;animation:job{i} {seconds}s linear infinite}}"
        )
    box("build", green, "My PC", "Woodpecker, one build image", 1.3, jobs)
    x, top = (276, 46) if compact else (80, 88)
    layers = "".join(layer(x, top + down, "#85859a" if down else pink, back, 42) for down in (30, 15, 0))
    if compact:
        layers += write(MEDIUM, "Only layers that changed are sent", 14.5, 16, 104, soft)
    else:
        layers += write(MEDIUM, "Only new layers", 14.5, 80, 148, soft, "middle")
    box("store", pink, "App Storage", "Releases and images" if compact else "Releases, images", 5.4, layers)
    _, _, w, h = place["run"]
    apps, size = "", 48
    for i, project in enumerate(ON_SERVER):
        step = size + (w - 2 * 20 - 3 * size) / 2
        apps += logo(project, 20 + i % 3 * step, 72 + i // 3 * 62, size, PROJECTS[project][1])
    for i, text in enumerate(("Docker Compose, healthy", "Set up by Ansible")):
        y = h - 46 + i * 25
        apps += (
            f'<path d="M18 {y}l4.5 4.5 8-9" fill="none" stroke="{green}" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"/>'
            + write(MEDIUM, text, 14.5, 39, y + 5, soft)
        )
    box("run", blue, "VPS", "1 core, 2 GB of RAM", 7, apps)
    box("tunnel", orange, "Flare Tunnel", "Cloudflare Tunnel", 8.7)
    box("port", violet, "One Port", "SSH, HTTPS, more", 8.7)
    box("visitors", ink, "Visitors", "Websites, apps, downloads", 10)
    defs = (
        '<marker id="to" viewBox="0 0 10 10" refX="10" refY="5" markerWidth="11" markerHeight="11" markerUnits="userSpaceOnUse" '
        f'orient="auto"><path d="M2 1l5 4-5 4" fill="none" stroke="{soft}" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></marker>'
    )
    defs += "".join(f'<path id="{key}" d="{d}"/>' for d, key in shapes.items())
    return svg(*place["size"], body, motion, defs)


# Footer


def footer(theme):
    width, height, count = 846, 90, 24
    strength = 0.55 if theme == "dark" else 0.42
    # The colors repeat with the wave, so moving by one width ends where it began.
    stops = ((0, BLUE), (0.33, VIOLET), (0.66, PINK), (1, BLUE))
    defs = (
        f'<linearGradient id="w" gradientUnits="userSpaceOnUse" x2="{width}" spreadMethod="repeat">'
        + "".join(f'<stop offset="{at}" stop-color="{color}"/>' for at, color in stops)
        + f'</linearGradient><clipPath id="card"><rect y="-40" width="{width}" height="{height + 40}" rx="28"/></clipPath>'
    )
    body = motion = ""
    for i, (middle, swell, phase, seconds, share) in enumerate(((22, 12, 0, 52, 0.55), (38, 10, 2.1, 40, 0.7), (56, 8, 4, 30, 1))):
        ys = [middle + swell * (sin(a * 2 + phase) * 0.7 + cos(a + phase) * 0.6) for a in (n / count * 2 * pi for n in range(count))]
        step = width / count
        d = f"M0 {num(ys[0])}"
        for n in range(count * 2):  # Catmull-Rom, which stays smooth where the loop closes
            before, here, after, later = (ys[(n + k) % count] for k in (-1, 0, 1, 2))
            x = n * step
            d += (
                f"C{num(x + step / 3)} {num(here + (after - before) / 6)} "
                f"{num(x + step * 2 / 3)} {num(after - (later - here) / 6)} {num(x + step)} {num(after)}"
            )
        body += f'<path class="w{i}" d="{d}V{height}H0z" fill="url(#w)" opacity="{strength * share:.2f}"/>'
        motion += f"@keyframes w{i}{{to{{transform:translateX(-{width}px)}}}}.w{i}{{animation:w{i} {seconds}s linear infinite}}"
    return svg(width, height, f'<g clip-path="url(#card)">{body}</g>', motion, defs)


def main():
    files = {}
    for theme in THEMES:
        files[f"banner-{theme}"] = banner(theme, compact=False)
        files[f"banner-compact-{theme}"] = banner(theme, compact=True)
        for key, (label, icon) in PILLS.items():
            files[f"menu-{key}-{theme}"] = pill(theme, label, icon, main=key == "website")
        for project in PROJECTS:
            files[f"card-{project}-{theme}"] = card(theme, project)
        files[f"pipeline-{theme}"] = pipeline(theme, compact=False)
        files[f"pipeline-compact-{theme}"] = pipeline(theme, compact=True)
        files[f"footer-{theme}"] = footer(theme)
    ASSETS.mkdir(exist_ok=True)
    for name, content in files.items():
        content = content.replace(".5", ".5").replace(".6", ".6").replace(".2", ".2")
        size = len(content.encode())
        assert size < LIMIT, f"{name} is {size} bytes"
        (ASSETS / f"{name}.svg").write_text(content, encoding="utf-8", newline="\n")
        print(f"{size:6} {name}")


if __name__ == "__main__":
    main()
