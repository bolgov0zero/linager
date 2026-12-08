#!/usr/bin/env python3
"""Makes the generated resources of the Android client from the files the other clients use, so that nothing is drawn or written twice:
    docs/design/icons/icons.json   -> assets/icons.json  (the glyphs of the iPhone application, shapes turned into path data)
    ios/App/Localizable.xcstrings  -> assets/strings.json (Russian and English)
    ios/App/Fonts                  -> res/font and assets/UFL.txt (Ubuntu, kept locally with its licence)
    ios/App/Assets.xcassets        -> res/drawable-nodpi (the logo of the screens)
    web/public/icon.svg            -> the adaptive icon of the application, which the system cuts to its own shape
Run it after one of them changed:  python3 android/tools/gen.py
"""
import json, os, re, shutil
import xml.etree.ElementTree as ET

root = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
main = os.path.join(root, "android/app/src/main")
assets, res = os.path.join(main, "assets"), os.path.join(main, "res")
for d in (assets, os.path.join(res, "font"), os.path.join(res, "drawable-nodpi")):
    os.makedirs(d, exist_ok=True)


def num(v):
    return f"{v:g}"


def to_path(el):
    """The path data of one SVG shape: Compose parses paths only."""
    tag, a = el.tag, el.attrib
    f = lambda k, d=0.0: float(a.get(k, d))
    if tag == "path":
        return a["d"]
    if tag in ("circle", "ellipse"):
        cx, cy = f("cx"), f("cy")
        rx = f("r") if tag == "circle" else f("rx")
        ry = f("r") if tag == "circle" else f("ry")
        return (f"M {num(cx - rx)} {num(cy)} a {num(rx)} {num(ry)} 0 1 0 {num(2 * rx)} 0 "
                f"a {num(rx)} {num(ry)} 0 1 0 {num(-2 * rx)} 0 Z")
    if tag == "line":
        return f"M {num(f('x1'))} {num(f('y1'))} L {num(f('x2'))} {num(f('y2'))}"
    if tag in ("polyline", "polygon"):
        n = [float(x) for x in re.split(r"[\s,]+", a["points"].strip())]
        d = "M " + " L ".join(f"{num(n[i])} {num(n[i + 1])}" for i in range(0, len(n), 2))
        return d + (" Z" if tag == "polygon" else "")
    if tag == "rect":
        x, y, w, h = f("x"), f("y"), f("width"), f("height")
        r = min(float(a.get("rx", a.get("ry", 0))), w / 2, h / 2)
        if r <= 0:
            return f"M {num(x)} {num(y)} h {num(w)} v {num(h)} h {num(-w)} Z"
        arc = lambda dx, dy: f"a {num(r)} {num(r)} 0 0 1 {num(dx)} {num(dy)}"
        return (f"M {num(x + r)} {num(y)} h {num(w - 2 * r)} {arc(r, r)} v {num(h - 2 * r)} {arc(-r, r)} "
                f"h {num(2 * r - w)} {arc(-r, -r)} v {num(2 * r - h)} {arc(r, -r)} Z")
    raise SystemExit(f"unknown shape <{tag}>")


# the marks of the operating systems (docs/design/icons/gen_os.py)
shutil.copyfile(os.path.join(root, "docs/design/icons/os.json"), os.path.join(assets, "os.json"))

# icons: the table "ios" by its names, and "wi-<name>" for the icons of the web resources
data = json.load(open(os.path.join(root, "docs/design/icons/icons.json"), encoding="utf-8"))
names = dict(data["ios"])
names.update({f"wi-{n}": n for n in data["web"]})
out = {}
for name, canon in sorted(names.items()):
    svg = ET.fromstring("<svg>" + data["icons"][canon] + "</svg>")
    out[name] = [{"d": to_path(el), "fill": el.get("fill") == "currentColor"} for el in svg.iter() if el is not svg and el.tag != "g"]
json.dump({"stroke": data["stroke"], "icons": out}, open(os.path.join(assets, "icons.json"), "w"), separators=(",", ":"))


# strings: the catalog of the iPhone application, the placeholders turned into the ones of java.util.Formatter
def placeholders(s):
    s = re.sub(r"%(\d+\$)?(lld|ld)", r"%\1d", s)
    return re.sub(r"%(\d+\$)?@", r"%\1s", s)


catalog = json.load(open(os.path.join(root, "ios/App/Localizable.xcstrings"), encoding="utf-8"))["strings"]
strings = {}
for key, entry in catalog.items():
    loc = entry.get("localizations", {})
    value = {lang: loc[lang]["stringUnit"]["value"] for lang in ("en", "ru") if "stringUnit" in loc.get(lang, {})}
    if value:
        strings[key] = {k: placeholders(v) for k, v in value.items()}
# what only this client says
strings.update(json.load(open(os.path.join(root, "android/tools/strings.json"), encoding="utf-8")))
json.dump(strings, open(os.path.join(assets, "strings.json"), "w"), ensure_ascii=False, sort_keys=True, separators=(",", ":"))

# fonts and pictures
fonts = os.path.join(root, "ios/App/Fonts")
for f in os.listdir(fonts):
    if re.fullmatch(r"Ubuntu(Mono)?-(Regular|Medium|Bold)\.ttf", f):
        shutil.copyfile(os.path.join(fonts, f), os.path.join(res, "font", f.lower().replace("-", "_").replace("ubuntumono", "ubuntu_mono")))
shutil.copyfile(os.path.join(fonts, "UFL.txt"), os.path.join(assets, "UFL.txt"))
pictures = os.path.join(root, "ios/App/Assets.xcassets")
shutil.copyfile(os.path.join(pictures, "Logo.imageset/logo.png"), os.path.join(res, "drawable-nodpi/logo.png"))

# The icon of the application: the pixels of the logo as a vector. The plate under them is a layer of its own that fills the whole square,
# the system rounds it; the pixels stand in the middle, where no shape of a mask cuts them.
logo = ET.parse(os.path.join(root, "web/public/icon.svg")).getroot()
rects = [el.attrib for el in logo.iter() if el.tag.endswith("rect")]
plate, pixels = rects[0], rects[1:]
UNIT = 4.6  # of the 108 of an adaptive icon, for one pixel of the grid of 14
START = (108 - 14 * UNIT) / 2


def layer(colour):
    paths = []
    for r in pixels:
        x, y = START + float(r["x"]) * UNIT, START + float(r["y"]) * UNIT
        w, h = float(r["width"]) * UNIT, float(r["height"]) * UNIT
        paths.append(f'    <path android:fillColor="{colour or r["fill"].upper()}" android:pathData="M{x:g},{y:g} h{w:g} v{h:g} h{-w:g} Z" />')
    return ('<?xml version="1.0" encoding="utf-8"?>\n<!-- made by android/tools/gen.py from web/public/icon.svg -->\n'
            '<vector xmlns:android="http://schemas.android.com/apk/res/android" android:width="108dp" android:height="108dp"\n'
            '    android:viewportWidth="108" android:viewportHeight="108">\n' + "\n".join(paths) + "\n</vector>\n")


def write(name, text):
    path = os.path.join(res, name)
    os.makedirs(os.path.dirname(path), exist_ok=True)
    open(path, "w").write(text)


write("drawable/ic_launcher_foreground.xml", layer(None))
# the themed icons of Android 13 paint this one in their own colour
write("drawable/ic_launcher_monochrome.xml", layer("#FF000000"))
write("values/ic_launcher_background.xml",
      f'<?xml version="1.0" encoding="utf-8"?>\n<resources>\n    <color name="ic_launcher_background">{plate["fill"].upper()}</color>\n</resources>\n')
write("mipmap-anydpi/ic_launcher.xml",
      '<?xml version="1.0" encoding="utf-8"?>\n<adaptive-icon xmlns:android="http://schemas.android.com/apk/res/android">\n'
      '    <background android:drawable="@color/ic_launcher_background" />\n'
      '    <foreground android:drawable="@drawable/ic_launcher_foreground" />\n'
      '    <monochrome android:drawable="@drawable/ic_launcher_monochrome" />\n</adaptive-icon>\n')
# Quick Support (android/qs) draws plain Android views: the few icons it needs are vector drawables of its own, tinted where they are used.
qs = os.path.join(root, "android/qs/src/main/res/drawable")
os.makedirs(qs, exist_ok=True)
for canon in ("bell", "check", "circle-x", "clock", "hand", "layers", "minus", "monitor", "power", "refresh-cw", "smartphone", "triangle-alert"):
    svg = ET.fromstring("<svg>" + data["icons"][canon] + "</svg>")
    paths = [f'    <path android:pathData="{to_path(el)}" android:strokeColor="#FF000000" android:strokeWidth="{data["stroke"]}"\n'
             '        android:strokeLineCap="round" android:strokeLineJoin="round" />' for el in svg.iter() if el is not svg and el.tag != "g"]
    open(os.path.join(qs, "qs_" + canon.replace("-", "_") + ".xml"), "w").write(
        '<?xml version="1.0" encoding="utf-8"?>\n<!-- made by android/tools/gen.py from docs/design/icons/icons.json -->\n'
        '<vector xmlns:android="http://schemas.android.com/apk/res/android" android:width="24dp" android:height="24dp"\n'
        '    android:viewportWidth="24" android:viewportHeight="24">\n' + "\n".join(paths) + "\n</vector>\n")
print(len(out), "icons,", len(strings), "strings")
