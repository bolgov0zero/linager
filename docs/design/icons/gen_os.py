#!/usr/bin/env python3
"""Makes the marks of the operating systems (Linux, Windows, macOS, Android) of the three applications. They are Linager's own
drawings in the colours of each system, not part of the Lucide set of icons.json. The shapes and the colours are here;
the script writes
    docs/design/icons/os.json                  (read by android/tools/gen.py)
    app/frontend/src/lib/os-glyphs.ts          (the desktop application; the colours are CSS variables of app.css)
    ios/App/Assets.xcassets/os-<name>.imageset (the iPhone application: a light and a dark picture)
Run it after a shape or a colour changed:  python3 docs/design/icons/gen_os.py
"""
import json, os

root = os.path.dirname(os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__)))))

COLORS = {
    "light": {"win": "#0078d4", "apple": "#1d1d1f", "tux": "#22242a", "tuxedge": "#22242a", "droid": "#2a9d5c"},
    "dark": {"win": "#4cc2ff", "apple": "#e8e8ed", "tux": "#2c2f36", "tuxedge": "#9aa0aa", "droid": "#3ddc84"},
}


def square(x, y, s=8.5, r=0.6):
    return (f"M{x + r} {y}H{x + s - r}Q{x + s} {y} {x + s} {y + r}V{y + s - r}Q{x + s} {y + s} {x + s - r} {y + s}"
            f"H{x + r}Q{x} {y + s} {x} {y + s - r}V{y + r}Q{x} {y} {x + r} {y}Z")


def ellipse(cx, cy, rx, ry):
    return f"M{cx - rx} {cy}A{rx} {ry} 0 1 0 {cx + rx} {cy}A{rx} {ry} 0 1 0 {cx - rx} {cy}Z"


def shape(d, fill, stroke=None, width=0):
    out = {"d": d, "fill": fill}
    if stroke:
        out.update(stroke=stroke, width=width)
    return out


# every mark is drawn on a square of 24; a colour is a name of COLORS or a literal
ICONS = {
    # the head of the robot: the two antennae, the dome and the eyes
    "android": [
        shape("M5.6 6.6C5.9 6.1 6.5 5.9 7 6.2L10.1 11.4L8.3 12.5L5.4 7.6C5.2 7.3 5.3 6.9 5.6 6.6Z", "droid"),
        shape("M18.4 6.6C18.1 6.1 17.5 5.9 17 6.2L13.9 11.4L15.7 12.5L18.6 7.6C18.8 7.3 18.7 6.9 18.4 6.6Z", "droid"),
        shape("M2.2 18.8C2.5 13.5 6.8 9.4 12 9.4C17.2 9.4 21.5 13.5 21.8 18.8Z", "droid"),
        shape(ellipse(7.9, 15, 1.2, 1.2), "#ffffff"),
        shape(ellipse(16.1, 15, 1.2, 1.2), "#ffffff"),
    ],
    "windows": [shape(square(x, y), "win") for x, y in ((3, 3), (12.5, 3), (3, 12.5), (12.5, 12.5))],
    "mac": [
        shape("M12 7.3C13.1 7.3 14.4 6.2 16.3 6.3C17.9 6.4 19.3 7.1 20.2 8.4C18.6 9.4 17.8 10.8 17.9 12.6C18 14.6 19.1 16.1 20.9 16.8C20.1 19.1 18.1 22.3 15.9 22.3C14.6 22.3 13.8 21.4 12.2 21.4C10.6 21.4 9.7 22.3 8.4 22.3C5.7 22.3 3 17.8 3 13.9C3 9.4 5.8 6.4 8.7 6.4C10.2 6.4 11 7.3 12 7.3Z", "apple"),
        shape("M11.8 5.8C11.7 3.6 13.6 1.7 15.9 1.6C16.1 3.9 14.1 5.9 11.8 5.8Z", "apple"),
    ],
    "linux": [
        shape("M12 1.6C9 1.6 7.3 3.8 7.3 6.9C7.3 8.7 7.5 9.7 6.8 11C5.4 13.5 3.8 15.5 4.1 18.2C4.3 20 6 21 8 21L16 21C18 21 19.7 20 19.9 18.2C20.2 15.5 18.6 13.5 17.2 11C16.5 9.7 16.7 8.7 16.7 6.9C16.7 3.8 15 1.6 12 1.6Z", "tux", "tuxedge", 0.9),
        shape("M12 9.4C9.5 9.4 7.5 13.4 7.5 16.6C7.5 19.3 9.5 20.7 12 20.7C14.5 20.7 16.5 19.3 16.5 16.6C16.5 13.4 14.5 9.4 12 9.4Z", "#ffffff"),
        shape(ellipse(10.2, 6.1, 1.3, 1.6), "#ffffff"),
        shape(ellipse(13.8, 6.1, 1.3, 1.6), "#ffffff"),
        shape(ellipse(10.5, 6.3, 0.7, 0.7), "#16181c"),
        shape(ellipse(13.5, 6.3, 0.7, 0.7), "#16181c"),
        shape("M9.2 8.9C10.1 7.9 11 7.5 12 7.5C13 7.5 13.9 7.9 14.8 8.9C14 10.1 13 10.8 12 10.8C11 10.8 10 10.1 9.2 8.9Z", "#fcc624", "#d89b00", 0.4),
        shape("M3.1 19.4C4.5 18.7 5.7 17.7 7.1 18.1C8.6 18.6 10 20.3 9.8 21.5C9.6 22.8 7.9 22.7 5.7 22.1C3.6 21.5 2.4 21.5 2.4 20.7C2.4 20.1 2.6 19.7 3.1 19.4Z", "#fcc624", "#d89b00", 0.4),
        shape("M20.9 19.4C19.5 18.7 18.3 17.7 16.9 18.1C15.4 18.6 14 20.3 14.2 21.5C14.4 22.8 16.1 22.7 18.3 22.1C20.4 21.5 21.6 21.5 21.6 20.7C21.6 20.1 21.4 19.7 20.9 19.4Z", "#fcc624", "#d89b00", 0.4),
    ],
}


def markup(shapes, paint):
    out = []
    for s in shapes:
        attrs = paint("fill", s["fill"])
        if "stroke" in s:
            attrs += paint("stroke", s["stroke"]) + f' stroke-width="{s["width"]}"'
        out.append(f'<path d="{s["d"]}"{attrs}/>')
    return "".join(out)


def write(path, text):
    full = os.path.join(root, path)
    os.makedirs(os.path.dirname(full), exist_ok=True)
    with open(full, "w", encoding="utf-8") as f:
        f.write(text)


write("docs/design/icons/os.json", json.dumps({"colors": COLORS, "icons": ICONS}, indent=1) + "\n")


def desktop(shapes):
    out = []
    for s in shapes:
        style, plain = [], []
        for attr in ("fill", "stroke"):
            if attr in s:
                c = s[attr]
                (style.append(f"{attr}:var(--os-{c})") if c in COLORS["light"] else plain.append(f'{attr}="{c}"'))
        if "stroke" in s:
            plain.append(f'stroke-width="{s["width"]}"')
        extra = "".join(" " + p for p in plain) + (f' style="{";".join(style)}"' if style else "")
        out.append(f'<path d="{s["d"]}"{extra}/>')
    return "".join(out)


lines = ["/* The marks of the operating systems. Generated by docs/design/icons/gen_os.py: do not edit by hand. */",
         "export const OS_GLYPHS: Record<'linux' | 'windows' | 'mac' | 'android', string> = {"]
for name in sorted(ICONS):
    lines.append(f"  {name}: {json.dumps(desktop(ICONS[name]))},")
lines.append("};")
write("app/frontend/src/lib/os-glyphs.ts", "\n".join(lines) + "\n")

for name, shapes in ICONS.items():
    base = f"ios/App/Assets.xcassets/os-{name}.imageset"
    for look, colors in COLORS.items():
        body = markup(shapes, lambda attr, c: f' {attr}="{colors.get(c, c)}"')
        write(f"{base}/os-{name}-{look}.svg", '<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24">' + body + "</svg>\n")
    contents = {"images": [{"filename": f"os-{name}-light.svg", "idiom": "universal"},
                           {"appearances": [{"appearance": "luminosity", "value": "dark"}], "filename": f"os-{name}-dark.svg", "idiom": "universal"}],
                "info": {"author": "xcode", "version": 1},
                "properties": {"preserves-vector-representation": True, "template-rendering-intent": "original"}}
    write(f"{base}/Contents.json", json.dumps(contents, indent=2) + "\n")
print("marks:", ", ".join(sorted(ICONS)))
