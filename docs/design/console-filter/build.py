#!/usr/bin/env python3
"""Makes the self-contained preview of the mockup of the filter of the Console.

    python3 docs/design/console-filter/build.py

template.html -> index.html (takes app/frontend/src/app.css, the font, the icons and the system marks of the repository).
"""
import base64
import json
import pathlib
import re

here = pathlib.Path(__file__).resolve().parent
root = here.parents[2]


def font(family, weight, name):
    data = base64.b64encode((root / 'app/frontend/public/fonts' / name).read_bytes()).decode()
    return f'@font-face{{font-family:"{family}";src:url(data:font/ttf;base64,{data}) format("truetype");font-weight:{weight}}}\n'


fonts = (font('Ubuntu', '300 450', 'Ubuntu-Regular.ttf') + font('Ubuntu', '451 599', 'Ubuntu-Medium.ttf')
         + font('Ubuntu', '600 900', 'Ubuntu-Bold.ttf') + font('Ubuntu Mono', '100 900', 'UbuntuMono-Regular.ttf'))
app_css = re.sub(r'@font-face\{[^}]*\}\n?', '', (root / 'app/frontend/src/app.css').read_text())
icons = json.loads((here.parent / 'icons/icons.json').read_text())['icons']
# Not in the shared set yet: a candidate for the mark of the filter (Lucide "funnel"). Added to icons.json only if it is chosen.
icons['funnel'] = '<path d="M10 20a1 1 0 0 0 .553.895l2 1A1 1 0 0 0 14 21v-7a2 2 0 0 1 .517-1.341L21.74 4.67A1 1 0 0 0 21 3H3a1 1 0 0 0-.742 1.67l7.225 7.989A2 2 0 0 1 10 14z"/>'

# the marks of the systems, from the file the application draws them from
glyphs = {}
for key, lit in re.findall(r'^\s+(linux|windows|mac|android): (".*"),?$', (root / 'app/frontend/src/lib/os-glyphs.ts').read_text(), re.M):
    glyphs[key] = json.loads(lit)

page = (here / 'template.html').read_text()
used = {k: v for k, v in icons.items() if f"'{k}'" in page}
page = (page.replace('/*CSS*/', fonts + app_css)
        .replace('/*ICONS*/', 'const ICONS = ' + json.dumps(used) + '; const OSG = ' + json.dumps(glyphs) + ';'))
(here / 'index.html').write_text(page)
print(f'index.html: {len(page) // 1024} KB, {len(used)} icons, {len(glyphs)} marks')
