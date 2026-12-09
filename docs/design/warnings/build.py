#!/usr/bin/env python3
"""Makes the self-contained preview of the mockup of the Settings section "Warnings".

    python3 docs/design/warnings/build.py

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

page = (here / 'template.html').read_text()
used = {k: v for k, v in icons.items() if f"'{k}'" in page}
page = (page.replace('/*CSS*/', fonts + app_css)
        .replace('/*ICONS*/', 'const ICONS = ' + json.dumps(used) + ';'))
(here / 'index.html').write_text(page)
print(f'index.html: {len(page) // 1024} KB, {len(used)} icons')
