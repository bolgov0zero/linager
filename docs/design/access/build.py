#!/usr/bin/env python3
"""Makes the self-contained mockup index.html out of template.html, style.css and app.js.

It takes the styles of the application (app/frontend/src/app.css), the font and the icons from the repository,
so the preview works anywhere. Run it after a change of the sources: python3 docs/design/access/build.py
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


app_css = re.sub(r'@font-face\{[^}]*\}\n?', '', (root / 'app/frontend/src/app.css').read_text())
fonts = (font('Ubuntu', '300 450', 'Ubuntu-Regular.ttf') + font('Ubuntu', '451 599', 'Ubuntu-Medium.ttf')
         + font('Ubuntu', '600 900', 'Ubuntu-Bold.ttf') + font('Ubuntu Mono', '100 900', 'UbuntuMono-Regular.ttf'))
icons = json.loads((here.parent / 'icons/icons.json').read_text())['icons']
script = (here / 'app.js').read_text()
used = {k: v for k, v in icons.items() if f"'{k}'" in script}
page = ((here / 'template.html').read_text()
        .replace('/*CSS*/', fonts + app_css + (here / 'style.css').read_text())
        .replace('/*ICONS*/', 'const ICONS = ' + json.dumps(used) + ';')
        .replace('/*SCRIPT*/', script))
(here / 'index.html').write_text(page)
print(f'index.html: {len(page) // 1024} KB, {len(used)} icons')
