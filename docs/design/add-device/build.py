#!/usr/bin/env python3
"""Makes the self-contained mockup index.html of the "Add device" window, in the look of the Settings mockup.

It takes the styles of the application (app/frontend/src/app.css), the font, the icons and the marks of the systems from the repository,
and the shared styles and atoms from ../settings-redesign/template.html.
Run it after a change of the sources: python3 docs/design/add-device/build.py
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

settings = (here.parent / 'settings-redesign/template.html').read_text()
shared_css = settings[settings.index('/*CSS*/\n') + len('/*CSS*/\n'):settings.index('</style>')]
atoms = settings[settings.index('/* ---------- atoms ---------- */'):settings.index('/* ================= the sections')]

glyphs = {m.group(1): json.loads(m.group(2)) for m in re.finditer(r'^  (\w+): ("(?:[^"\\]|\\.)*"),$', (root / 'app/frontend/src/lib/os-glyphs.ts').read_text(), re.M)}

template = (here / 'template.html').read_text().replace('/*SHARED*/', shared_css).replace('/*ATOMS*/', atoms)
used = {k: v for k, v in icons.items() if f"'{k}'" in template}
page = (template.replace('/*CSS*/', fonts + app_css)
        .replace('/*ICONS*/', 'const ICONS = ' + json.dumps(used) + ';\nconst OSG = ' + json.dumps(glyphs) + ';'))
(here / 'index.html').write_text(page)
print(f'index.html: {len(page) // 1024} KB, {len(used)} icons, os marks: {sorted(glyphs)}')
