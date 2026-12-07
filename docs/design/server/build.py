#!/usr/bin/env python3
"""Makes the self-contained previews of the mockups of the "Server" section (health of the server itself).

    python3 docs/design/server/build.py

desktop.template.html -> desktop.html   (takes app/frontend/src/app.css, the Ubuntu font and the icons of the repository)
ios.template.html     -> ios.html       (takes the styles of docs/design/ios/index.html, the font and the icons)
"""
import base64
import json
import pathlib
import re

here = pathlib.Path(__file__).resolve().parent
design = here.parent
root = design.parents[0].parent


def font(family, weight, directory, name):
    data = base64.b64encode((root / directory / name).read_bytes()).decode()
    return f'@font-face{{font-family:"{family}";src:url(data:font/ttf;base64,{data}) format("truetype");font-weight:{weight}}}\n'


icons = json.loads((design / 'icons/icons.json').read_text())['icons']


def used_icons(page):
    return json.dumps({k: v for k, v in icons.items() if f"'{k}'" in page})


# desktop
fonts = (font('Ubuntu', '300 450', 'app/frontend/public/fonts', 'Ubuntu-Regular.ttf')
         + font('Ubuntu', '451 599', 'app/frontend/public/fonts', 'Ubuntu-Medium.ttf')
         + font('Ubuntu', '600 900', 'app/frontend/public/fonts', 'Ubuntu-Bold.ttf')
         + font('Ubuntu Mono', '100 900', 'app/frontend/public/fonts', 'UbuntuMono-Regular.ttf'))
app_css = re.sub(r'@font-face\{[^}]*\}\n?', '', (root / 'app/frontend/src/app.css').read_text())
page = (here / 'desktop.template.html').read_text()
page = page.replace('/*FONTS*/', fonts).replace('/*APPCSS*/', app_css).replace('/*ICONS*/', 'const ICONS = ' + used_icons(page) + ';')
(here / 'desktop.html').write_text(page)
print(f'desktop.html: {len(page) // 1024} KB')

# iPhone
ios_fonts = (font('Ubuntu', '400', 'ios/App/Fonts', 'Ubuntu-Regular.ttf')
             + font('Ubuntu', '500', 'ios/App/Fonts', 'Ubuntu-Medium.ttf')
             + font('Ubuntu', '700', 'ios/App/Fonts', 'Ubuntu-Bold.ttf')
             + font('Ubuntu Mono', '400 700', 'ios/App/Fonts', 'UbuntuMono-Regular.ttf'))
reference = (design / 'ios/index.html').read_text()
styles = re.search(r'<style>(.*?)</style>', reference, re.S).group(1)
page = (here / 'ios.template.html').read_text()
page = page.replace('/*CSS*/', ios_fonts + styles).replace('/*ICONS*/', 'const ICONS = ' + used_icons(page) + ';')
(here / 'ios.html').write_text(page)
print(f'ios.html: {len(page) // 1024} KB')
