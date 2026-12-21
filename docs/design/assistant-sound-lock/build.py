#!/usr/bin/env python3
"""Makes the self-contained mockup docs/design/assistant-sound-lock/index.html: the buttons of sound and of the lock of the local keyboard and mouse in the
bar of the Assistant and of the remote desktop (RDP), the desktop application and the iPhone.

It takes the styles of the application (app/frontend/src/app.css), the font and the icons from the repository.
Run it after a change of the template: python3 docs/design/assistant-sound-lock/build.py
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

template = (here / 'template.html').read_text()
used = {k: v for k, v in icons.items() if f"'{k}'" in template}
# two glyphs of Lucide that icons.json does not have yet (they are drawn in the template); they join icons.json when the buttons are built
extra = {'volume-2', 'volume-x'}
missing = sorted(set(re.findall(r"\bic\('([a-z0-9-]+)'", template)) - set(icons) - extra)
if missing:
    raise SystemExit(f'icons not in icons.json: {missing}')
page = template.replace('/*CSS*/', fonts + app_css).replace('/*ICONS*/', 'const ICONS = ' + json.dumps(used) + ';')
(here / 'index.html').write_text(page)
print(f'index.html: {len(page) // 1024} KB, {len(used)} icons')
