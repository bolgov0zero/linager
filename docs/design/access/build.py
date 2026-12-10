#!/usr/bin/env python3
"""Makes the self-contained mockups: index.html (the window "Role and access") and card.html (the card of a user).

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

# page -> (template, script, styles)
PAGES = {
    'index': ('template.html', 'app.js', ['style.css']),
    'card': ('card.template.html', 'card.js', ['style.css', 'card.css']),
}

for name, (template, source, styles) in PAGES.items():
    script = (here / source).read_text()
    used = {k: v for k, v in icons.items() if f"'{k}'" in script}
    page = ((here / template).read_text()
            .replace('/*CSS*/', fonts + app_css + ''.join((here / x).read_text() for x in styles))
            .replace('/*ICONS*/', 'const ICONS = ' + json.dumps(used) + ';')
            .replace('/*SCRIPT*/', script))
    (here / f'{name}.html').write_text(page)
    print(f'{name}.html: {len(page) // 1024} KB, {len(used)} icons')
