"""Makes preview/index.html, which shows the README as GitHub does. Run it with: python scripts/preview.py

GitHub itself turns the Markdown into HTML, through `gh api`, so that the page shows what survives its filter.
"""

import json
import re
import subprocess
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
PREVIEW = ROOT / "preview"

# The parts of GitHub's own style that the README touches, for a profile page.
PAGE = r"""<!DOCTYPE html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>README</title>
<style>
:root { --back: #fff; --ink: #1f2328; --line: #d1d9e0; --link: #0969da }
:root[data-theme=dark] { --back: #0d1117; --ink: #f0f6fc; --line: #3d444d; --link: #4493f8; color-scheme: dark }
body { margin: 0; padding: 16px; background: var(--back); color: var(--ink);
  font: 14px/1.5 -apple-system, BlinkMacSystemFont, "Segoe UI", "Noto Sans", Helvetica, Arial, sans-serif }
main { box-sizing: border-box; max-width: 896px; margin: auto; padding: 24px; border: 1px solid var(--line); border-radius: 6px }
a { color: var(--link) }
img { box-sizing: content-box; max-width: 100%; vertical-align: middle }
p, ul, details { margin: 0 0 16px }
ul { padding-left: 2em }
li + li { margin-top: .25em }
h2 { margin: 24px 0 16px; padding-bottom: .3em; border-bottom: 1px solid var(--line); font-size: 1.5em; line-height: 1.25 }
</style>
<main id="readme"></main>
<script>
const options = new URLSearchParams(location.search)
const theme = options.get('theme') || 'light'
document.documentElement.dataset.theme = theme
const html = __HTML__
// Decide the color scheme here instead of on the device. The width still decides for itself.
document.getElementById('readme').innerHTML = html
  .replaceAll('(prefers-color-scheme: dark)', theme === 'dark' ? '(min-width: 0px)' : '(max-width: 0px)')
  .replaceAll(options.has('motion') ? /\.\.\/assets\//g : /$^/g, 'moving/')
</script>
</html>
"""

INDEX = """<!DOCTYPE html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>README preview</title>
<style>
body { margin: 0; padding: 24px; background: #8b8f98; color: #121218; font: 600 15px/1.4 system-ui, sans-serif }
section { display: flex; gap: 24px; margin-bottom: 40px; overflow-x: auto }
h1 { margin: 0 0 16px; font-size: 20px }
figure { flex: none; margin: 0 }
figcaption { margin-bottom: 8px }
iframe { display: block; border: 0; border-radius: 12px; background: #fff }
</style>
<h1>README preview</h1>
<p><label><input type="checkbox" id="motion"> Always move, even if this device asks for less motion</label></p>
__FRAMES__
<script>
const motion = document.getElementById('motion')
motion.onchange = () => {
  for (const frame of document.querySelectorAll('iframe')) {
    const address = new URL(frame.src)
    address.searchParams.delete('motion')
    if (motion.checked) address.searchParams.set('motion', '1')
    frame.src = address
  }
}
</script>
</html>
"""


def main():
    request = json.dumps({"text": (ROOT / "README.md").read_text(encoding="utf-8"), "mode": "gfm"})
    html = subprocess.run(
        ["gh", "api", "markdown", "--input", "-"], input=request.encode(), capture_output=True, check=True
    ).stdout.decode()
    html = html.replace('"assets/', '"../assets/').replace("user-content-", "")
    # GitHub adds these to the live page, not here. The menu needs them.
    html = re.sub(r"<h2>(.*?)</h2>", lambda m: f'<h2 id="{m[1].lower().replace(" ", "-")}">{m[1]}</h2>', html)
    PREVIEW.mkdir(exist_ok=True)
    page = PAGE.replace("__HTML__", json.dumps(html).replace("</", "<\\/"))
    (PREVIEW / "readme.html").write_text(page, encoding="utf-8", newline="\n")
    frames = ""
    for theme, label in (("light", "Light"), ("dark", "Dark")):
        frames += "<section>"
        for width, device in ((360, "Phone"), (1280, "Desktop")):
            frames += (
                f"<figure><figcaption>{device} {width} px, {label.lower()}</figcaption>"
                f'<iframe title="{device}, {label.lower()}" src="readme.html?theme={theme}" width="{width}" height="900"></iframe></figure>'
            )
        frames += "</section>"
    (PREVIEW / "index.html").write_text(INDEX.replace("__FRAMES__", frames), encoding="utf-8", newline="\n")
    # Copies that ignore the motion setting of the device.
    moving = PREVIEW / "moving"
    moving.mkdir(exist_ok=True)
    for file in (ROOT / "assets").glob("*.svg"):
        drawing = file.read_text(encoding="utf-8")
        drawing = drawing.replace("(prefers-reduced-motion:no-preference)", "all")
        (moving / file.name).write_text(drawing, encoding="utf-8", newline="\n")
    print(PREVIEW / "index.html")


if __name__ == "__main__":
    main()
