#!/usr/bin/env python3
"""Makes the self-contained mockup index.html: three directions of the whole Settings window.

It takes the styles of the application (app/frontend/src/app.css), the font and the icons from the repository.
Run it after a change of the sources: python3 docs/design/settings-redesign/build.py
"""
import base64
import json
import pathlib
import re

here = pathlib.Path(__file__).resolve().parent
root = here.parents[2]


def font(weight, name):
    data = base64.b64encode((root / 'app/frontend/public/fonts' / name).read_bytes()).decode()
    return f'@font-face{{font-family:"Ubuntu";src:url(data:font/ttf;base64,{data}) format("truetype");font-weight:{weight}}}\n'


app_css = re.sub(r'@font-face\{[^}]*\}\n?', '', (root / 'app/frontend/src/app.css').read_text())
fonts = font('300 450', 'Ubuntu-Regular.ttf') + font('451 599', 'Ubuntu-Medium.ttf') + font('600 900', 'Ubuntu-Bold.ttf')
icons = json.loads((here.parent / 'icons/icons.json').read_text())['icons']

template = (here / 'template.html').read_text()
used = {k: v for k, v in icons.items() if f"'{k}'" in template}
import urllib.parse
logo = 'data:image/svg+xml,' + urllib.parse.quote((root / 'web/public/icon.svg').read_text())
page = template.replace('/*LOGO*/', logo).replace('/*CSS*/', fonts + app_css).replace('/*ICONS*/', 'const ICONS = ' + json.dumps(used) + ';')
(here / 'index.html').write_text(page)
print(f'index.html: {len(page) // 1024} KB, {len(used)} icons')
