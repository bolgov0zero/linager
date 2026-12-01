#!/usr/bin/env python3
"""Puts the strings of the new design (tools/ui_strings.py) into the string catalog of the application (App/Localizable.xcstrings).

A key of ui_strings.py is added, or replaced when it exists; the others are left as they are. Every string has both languages (ru, en):
    python3 ios/tools/merge_strings.py          # merge
    python3 ios/tools/merge_strings.py --unused # list the keys of the catalog that no source file asks for
"""
import json, os, re, subprocess, sys

here = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, here)
from ui_strings import STRINGS  # noqa: E402

catalog = os.path.join(here, "..", "App", "Localizable.xcstrings")
data = json.load(open(catalog, encoding="utf-8"))

if "--unused" in sys.argv:
    src = ""
    for root, _, files in os.walk(os.path.join(here, "..", "App")):
        for f in files:
            if f.endswith(".swift"):
                src += open(os.path.join(root, f), encoding="utf-8").read()
    unused = [k for k in data["strings"] if '"' + k + '"' not in src and not re.search(r'"' + re.escape(k) + r'[."]', src)]
    print("\n".join(sorted(unused)))
    sys.exit(0)

for key, (ru, en) in STRINGS.items():
    data["strings"][key] = {"extractionState": "manual", "localizations": {
        "en": {"stringUnit": {"state": "translated", "value": en}},
        "ru": {"stringUnit": {"state": "translated", "value": ru}}}}
data["strings"] = dict(sorted(data["strings"].items()))
with open(catalog, "w", encoding="utf-8") as f:
    json.dump(data, f, ensure_ascii=False, indent=2)
    f.write("\n")
print(len(STRINGS), "strings merged,", len(data["strings"]), "in the catalog")
