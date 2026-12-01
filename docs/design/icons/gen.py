#!/usr/bin/env python3
"""Makes the icons of both applications from the one file docs/design/icons/icons.json:
    app/frontend/src/lib/icons.ts   (the desktop application: the table ICONS, by the Lucide names)
    ios/App/Icons.xcassets          (the iPhone application: the asset `ic-<name>` for every name of the table "ios",
                                     and `wi-<lucide name>` for every icon a web resource can choose: the list "web")
Run it after the file changed:  python3 docs/design/icons/gen.py
"""
import json, os, shutil

root = os.path.dirname(os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__)))))
data = json.load(open(os.path.join(root, "docs/design/icons/icons.json"), encoding="utf-8"))
icons, ios, stroke, web = data["icons"], data["ios"], data["stroke"], data["web"]

# the desktop application
lines = ["/* Lucide icons (https://lucide.dev), ISC license. Generated from docs/design/icons/icons.json by docs/design/icons/gen.py: do not edit by hand. */",
         "export const ICONS: Record<string, string> = {"]
for name in sorted(icons):
    lines.append(f" {json.dumps(name)}: {json.dumps(icons[name])},")
lines.append("};")
open(os.path.join(root, "app/frontend/src/lib/icons.ts"), "w", encoding="utf-8").write("\n".join(lines) + "\n")

# the iPhone application
out = os.path.join(root, "ios/App/Icons.xcassets")
shutil.rmtree(out, ignore_errors=True)
os.makedirs(out)
json.dump({"info": {"author": "xcode", "version": 1}}, open(os.path.join(out, "Contents.json"), "w"))
assets = {f"ic-{n}": c for n, c in ios.items()}
assets.update({f"wi-{n}": n for n in web})
for name, canon in sorted(assets.items()):
    d = os.path.join(out, f"{name}.imageset")
    os.makedirs(d)
    base = name.split("-", 1)[1]
    inner = icons[canon].replace("currentColor", "#000000")
    svg = ('<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="#000000" '
           f'stroke-width="{stroke}" stroke-linecap="round" stroke-linejoin="round">' + inner + "</svg>\n")
    open(os.path.join(d, f"{base}.svg"), "w").write(svg)
    json.dump({"images": [{"filename": f"{base}.svg", "idiom": "universal"}], "info": {"author": "xcode", "version": 1},
               "properties": {"preserves-vector-representation": True, "template-rendering-intent": "template"}},
              open(os.path.join(d, "Contents.json"), "w"), indent=2)
print(len(icons), "icons for the desktop,", len(ios), "+", len(web), "for the iPhone")
