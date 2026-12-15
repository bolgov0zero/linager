#!/usr/bin/env python3
"""Makes the self-contained mockup index.html of the application with several servers.

It takes the styles of the application (app/frontend/src/app.css), the font, the icons, the marks of the systems and the logo from
the repository, and the shared styles and atoms of the Settings mockup (../settings-redesign/template.html).
Run it after a change of the sources: python3 docs/design/multi-server/build.py
"""
import base64
import json
import pathlib
import re
import urllib.parse

here = pathlib.Path(__file__).resolve().parent
root = here.parents[2]


def font(family, weight, name):
    data = base64.b64encode((root / 'app/frontend/public/fonts' / name).read_bytes()).decode()
    return f'@font-face{{font-family:"{family}";src:url(data:font/ttf;base64,{data}) format("truetype");font-weight:{weight}}}\n'


app_css = re.sub(r'@font-face\{[^}]*\}\n?', '', (root / 'app/frontend/src/app.css').read_text())
fonts = (font('Ubuntu', '300 450', 'Ubuntu-Regular.ttf') + font('Ubuntu', '451 599', 'Ubuntu-Medium.ttf')
         + font('Ubuntu', '600 900', 'Ubuntu-Bold.ttf') + font('Ubuntu Mono', '100 900', 'UbuntuMono-Regular.ttf'))
icons = json.loads((here.parent / 'icons/icons.json').read_text())['icons']

settings = (here.parent / 'settings-redesign/template.html').read_text()
shared_css = settings[settings.index('/*CSS*/\n') + len('/*CSS*/\n'):settings.index('</style>')]
atoms = settings[settings.index('/* ---------- atoms ---------- */'):settings.index('/* ================= the sections')]

glyphs = {m.group(1): json.loads(m.group(2)) for m in re.finditer(r'^  (\w+): ("(?:[^"\\]|\\.)*"),$', (root / 'app/frontend/src/lib/os-glyphs.ts').read_text(), re.M)}
logo = 'data:image/svg+xml,' + urllib.parse.quote((root / 'web/public/icon.svg').read_text())

add = (here.parent / 'add-device/template.html').read_text()
add_css = add[add.index('/* ================= the window "Add device"'):add.index('</style>')]

template = (here / 'template.html').read_text().replace('/*SHARED*/', shared_css).replace('/*ADD*/', add_css).replace('/*ATOMS*/', atoms)
used = {k: v for k, v in icons.items() if f"'{k}'" in template}
missing = sorted(set(re.findall(r"\bic\('([a-z0-9-]+)'", template)) - set(icons))
page = (template.replace('/*CSS*/', fonts + app_css)
        .replace('/*LOGO*/', logo)
        .replace('/*ICONS*/', 'const ICONS = ' + json.dumps(used) + ';\nconst OSG = ' + json.dumps(glyphs) + ';'))
(here / 'index.html').write_text(page)
print(f'index.html: {len(page) // 1024} KB, {len(used)} icons, os marks: {sorted(glyphs)}')
if missing:
    print('MISSING icons:', missing)
