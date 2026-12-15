#!/usr/bin/env python3
"""Makes the self-contained mockup index.html: several Linager servers in the phone application (switching, adding, forgetting).

The screens repeat the iPhone application as it is (ios/App: Theme, Shell, Screens, UI), the switcher is written into them.
The font, the icons, the marks of the systems and the logo come from the repository. Run it after a change of the template:
    python3 docs/design/mobile-servers/build.py
"""
import base64
import json
import pathlib

here = pathlib.Path(__file__).resolve().parent
root = here.parents[2]


def font(family, weight, name):
    data = base64.b64encode((root / 'app/frontend/public/fonts' / name).read_bytes()).decode()
    return f'@font-face{{font-family:"{family}";src:url(data:font/ttf;base64,{data}) format("truetype");font-weight:{weight}}}\n'


fonts = font('Ubuntu', '300 450', 'Ubuntu-Regular.ttf') + font('Ubuntu', '451 599', 'Ubuntu-Medium.ttf') + font('Ubuntu', '600 900', 'Ubuntu-Bold.ttf') + font('Ubuntu Mono', '100 900', 'UbuntuMono-Regular.ttf')
icons = json.loads((here.parent / 'icons/icons.json').read_text())['icons']
os_marks = json.loads((here.parent / 'icons/os.json').read_text())
logo = 'data:image/svg+xml;base64,' + base64.b64encode((root / 'web/public/icon.svg').read_bytes()).decode()
template = (here / 'template.html').read_text()
used = {k: v for k, v in icons.items() if f"'{k}'" in template}
page = (template.replace('/*FONTS*/', fonts).replace('/*ICONS*/', 'const ICONS = ' + json.dumps(used) + ';')
        .replace('/*OS*/', 'const OS = ' + json.dumps(os_marks['icons']) + ';').replace('/*OSCOLORS*/', ''.join(
            f':root[data-theme={t}]{{' + ''.join(f'--os-{k}:{v};' for k, v in os_marks['colors'][t].items()) + '}\n' for t in ('dark', 'light')))
        .replace('/*LOGO*/', logo))
(here / 'index.html').write_text(page)
print(f'index.html: {len(page) // 1024} KB, {len(used)} icons')
