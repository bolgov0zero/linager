#!/usr/bin/env python3
"""Makes docs/design/ios/manage.html, one self-contained file, out of template.html and screens.js.

The styles and the icons are taken from the mockup of the application (../index.html), so the new pages look as the rest;
the icons that mockup does not have come from docs/design/icons/icons.json. The font is the local one (no CDN).
Run after a change of the sources: python3 docs/design/ios/manage/build.py
"""
import base64
import json
import pathlib
import re

here = pathlib.Path(__file__).resolve().parent
ios = here.parent
root = here.parents[3]
reference = (ios / 'index.html').read_text()


def font(family, weight, name):
    data = base64.b64encode((root / 'ios/App/Fonts' / name).read_bytes()).decode()
    return f'@font-face{{font-family:"{family}";src:url(data:font/ttf;base64,{data}) format("truetype");font-weight:{weight}}}\n'


fonts = (font('Ubuntu', '400', 'Ubuntu-Regular.ttf') + font('Ubuntu', '500', 'Ubuntu-Medium.ttf')
         + font('Ubuntu', '700', 'Ubuntu-Bold.ttf') + font('Ubuntu Mono', '400 700', 'UbuntuMono-Regular.ttf'))
styles = re.search(r'<style>(.*?)</style>', reference, re.S).group(1)
screens = (here / 'screens.js').read_text()
template = (here / 'template.html').read_text()

# the icons of the reference mockup, then the few of the shared file it lacks
own = reference[reference.index('const I={'):reference.index('const ic=')]
shared = json.loads((ios.parent / 'icons/icons.json').read_text())['icons']
extra = {'up': 'chevron-up', 'down': 'chevron-down'}
icons = own + 'Object.assign(I,' + json.dumps({k: shared[v] for k, v in extra.items()}) + ');'

page = template.replace('/*CSS*/', fonts + styles).replace('/*ICONS*/', icons).replace('/*SCREENS*/', screens)
(ios / 'manage.html').write_text(page)
print(f'manage.html: {len(page) // 1024} KB')
