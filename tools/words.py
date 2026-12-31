#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""Takes the words on paper and on the web pages from JudoShiai's own files: one for each number, and two of the program's.
Usage: words.py <judoshiai source> > internal/shiai/words.json"""
import json, runpy, sys, io, contextlib, glob, re
quiet = io.StringIO()
with contextlib.redirect_stdout(quiet):
    t = runpy.run_path(__file__.replace("words.py", "texts.py"))
out = {}
for code, _own, _flag in t["LANGS"]:
    use = code if code != "fa" else "en"  # deviation D-64: no Arabic letters in the files
    names = [sys.argv[1] + f"/etc/result-texts-{c}.txt" for c in (use, use[:2], "en")]
    lines = [l.strip() for l in open(next(n for n in names if glob.glob(n)), encoding="utf-8-sig") if not l.startswith("###")]
    f = [] if use == "en" else [x for x in glob.glob(sys.argv[1] + "/common/judoshiai-*.po") if re.search(r"judoshiai-" + (use if "_" in use else use + "_"), x) and (("_CA" in x or "_US" in x) == ("_" in use))]
    po = t["read"](f[0]) if f else {}
    out[code] = {"words": lines[:69], "matches": po.get("Matches", "Matches"), "mobile": po.get("Mobile", "Mobile")}
    assert len(lines) >= 69, (code, len(lines))
json.dump(out, sys.stdout, ensure_ascii=False, separators=(",", ":"))
print()
