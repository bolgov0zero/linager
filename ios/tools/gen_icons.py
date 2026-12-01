#!/usr/bin/env python3
"""Makes the icon set of the application (ios/App/Icons.xcassets) from the icons of the mockup (docs/design/ios/index.html, the object I).

The icons are strokes on a 24 px grid (the paths of Lucide, ISC licence). Run it again after the mockup got a new icon:
    python3 ios/tools/gen_icons.py
"""
import json, os, re, shutil, sys

root = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
src = open(os.path.join(root, "docs/design/ios/index.html"), encoding="utf-8").read()
block = src[src.index("const I={"):]
block = block[:block.index("\n};")]
icons = {}
for m in re.finditer(r"^\s*(\w+):'(.*?)',?\s*$", block, re.M):
    icons[m.group(1)] = m.group(2)
if not icons:
    sys.exit("no icons found")

out = os.path.join(root, "ios/App/Icons.xcassets")
shutil.rmtree(out, ignore_errors=True)
os.makedirs(out)
json.dump({"info": {"author": "xcode", "version": 1}}, open(os.path.join(out, "Contents.json"), "w"))
for name, inner in sorted(icons.items()):
    d = os.path.join(out, f"ic-{name}.imageset")
    os.makedirs(d)
    inner = inner.replace("currentColor", "#000000")
    svg = ('<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="#000000" '
           'stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">' + inner + "</svg>\n")
    open(os.path.join(d, f"{name}.svg"), "w").write(svg)
    json.dump({"images": [{"filename": f"{name}.svg", "idiom": "universal"}],
               "info": {"author": "xcode", "version": 1},
               "properties": {"preserves-vector-representation": True, "template-rendering-intent": "template"}},
              open(os.path.join(d, "Contents.json"), "w"), indent=2)
print(len(icons), "icons")
