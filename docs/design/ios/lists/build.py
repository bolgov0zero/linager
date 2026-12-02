#!/usr/bin/env python3
"""Makes docs/design/ios/lists.html, one self-contained file, out of template.html: how the records of the Console and of the
Servers are told apart. The styles and the icons are the ones of the mockup of the application (../index.html), the font is the
local one (no CDN). Run after a change of the source: python3 docs/design/ios/lists/build.py
"""
import base64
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
icons = reference[reference.index('const I={'):reference.index('const ic=')]

page = (here / 'template.html').read_text().replace('/*CSS*/', fonts + styles).replace('/*ICONS*/', icons)
(ios / 'lists.html').write_text(page)
print(f'lists.html: {len(page) // 1024} KB')
