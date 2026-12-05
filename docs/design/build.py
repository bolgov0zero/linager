#!/usr/bin/env python3
"""Makes a self-contained preview of the mockups of the "Metrics" section and of the iPhone menus.

    python3 docs/design/build.py

metrics/template.html      -> metrics/index.html   (takes app/frontend/src/app.css)
ios/menu-v2.template.html  -> ios/menu-v2.html
The font and the icons come from the repository, so a preview opens anywhere.
"""
import base64
import json
import pathlib
import re

here = pathlib.Path(__file__).resolve().parent
root = here.parents[1]


def font(family, weight, name):
    data = base64.b64encode((root / 'app/frontend/public/fonts' / name).read_bytes()).decode()
    return f'@font-face{{font-family:"{family}";src:url(data:font/ttf;base64,{data}) format("truetype");font-weight:{weight}}}\n'


fonts = (font('Ubuntu', '300 450', 'Ubuntu-Regular.ttf') + font('Ubuntu', '451 599', 'Ubuntu-Medium.ttf')
         + font('Ubuntu', '600 900', 'Ubuntu-Bold.ttf') + font('Ubuntu Mono', '100 900', 'UbuntuMono-Regular.ttf'))
app_css = re.sub(r'@font-face\{[^}]*\}\n?', '', (root / 'app/frontend/src/app.css').read_text())
data = json.loads((here / 'icons/icons.json').read_text())

PAGES = (('metrics/template.html', 'metrics/index.html'), ('ios/menu-v2.template.html', 'ios/menu-v2.html'))

for source, target in PAGES:
    page = (here / source).read_text()
    used = {k: v for k, v in data['icons'].items() if f"'{k}'" in page}
    page = (page.replace('/*FONTS*/', fonts)
            .replace('/*APPCSS*/', app_css)
            .replace('/*ICONS*/', 'const ICONS = ' + json.dumps(used) + ';'))
    (here / target).write_text(page)
    print(f'{target}: {len(page) // 1024} KB, {len(used)} icons')
