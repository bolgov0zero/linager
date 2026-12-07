#!/usr/bin/env python3
"""Makes the self-contained previews of the mockups of the "Virtual machines" section (Proxmox, Hyper-V).

    python3 docs/design/vm/build.py

model.js               the data and the logic both pages share
desktop.template.html -> desktop.html   (takes app/frontend/src/app.css, the Ubuntu font and the icons of the repository)
ios.template.html     -> ios.html       (takes the styles of docs/design/ios/index.html, the font and the icons)
"""
import base64
import json
import pathlib
import re

here = pathlib.Path(__file__).resolve().parent
design = here.parent
root = design.parents[1]


def font(family, weight, directory, name):
    data = base64.b64encode((root / directory / name).read_bytes()).decode()
    return f'@font-face{{font-family:"{family}";src:url(data:font/ttf;base64,{data}) format("truetype");font-weight:{weight}}}\n'


icons = json.loads((design / 'icons/icons.json').read_text())['icons']


def used_icons(page):
    return json.dumps({k: v for k, v in icons.items() if f"'{k}'" in page})


def build(source, target, marks):
    template = (here / source).read_text()
    model = (here / 'model.js').read_text()
    page = template.replace('/*ICONS*/', 'const ICONS = ' + used_icons(template + model) + ';').replace('/*MODEL*/', model)
    for mark, text in marks.items():
        page = page.replace(mark, text)
    (here / target).write_text(page)
    print(f'{target}: {len(page) // 1024} KB')


app = 'app/frontend/public/fonts'
fonts = (font('Ubuntu', '300 450', app, 'Ubuntu-Regular.ttf') + font('Ubuntu', '451 599', app, 'Ubuntu-Medium.ttf')
         + font('Ubuntu', '600 900', app, 'Ubuntu-Bold.ttf') + font('Ubuntu Mono', '100 900', app, 'UbuntuMono-Regular.ttf'))
app_css = re.sub(r'@font-face\{[^}]*\}\n?', '', (root / 'app/frontend/src/app.css').read_text())
build('desktop.template.html', 'desktop.html', {'/*FONTS*/': fonts, '/*APPCSS*/': app_css})

ios = 'ios/App/Fonts'
ios_fonts = (font('Ubuntu', '400', ios, 'Ubuntu-Regular.ttf') + font('Ubuntu', '500', ios, 'Ubuntu-Medium.ttf')
             + font('Ubuntu', '700', ios, 'Ubuntu-Bold.ttf') + font('Ubuntu Mono', '400 700', ios, 'UbuntuMono-Regular.ttf'))
styles = re.search(r'<style>(.*?)</style>', (design / 'ios/index.html').read_text(), re.S).group(1)
if (here / 'ios.template.html').exists():
    build('ios.template.html', 'ios.html', {'/*CSS*/': ios_fonts + styles})
