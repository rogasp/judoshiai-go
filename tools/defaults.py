#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""What a new competition starts with in each country, and the first names JudoShiai knows.
The first comes from files the real JudoShiai 4.4.2 filled in by itself: one empty competition opened per
drawing system (drawsystem=0..13 in judoshiai.ini). The second from its names.c.
Usage: defaults.py <judoshiai source> <folder with d0.shi..d13.shi> > internal/shiai/defaults.json"""
import json, re, sqlite3, sys
src, made = sys.argv[1:]
out = {"systems": [], "women": [], "men": []}
for i in range(14):
    c = sqlite3.connect(f"file:{made}/d{i}.shi?mode=ro", uri=True)
    out["systems"].append({"info": c.execute('select item,value from info').fetchall(), "classes": c.execute("select * from catdef").fetchall()})
text = open(f"{src}/judoshiai/names.c", encoding="latin-1").read()
for who in "women", "men":
    body = re.search(rf"\b{who}_names\[NUM_\w+\] = \{{(.*?)\n\}};", text, re.S)[1]
    out[who] = sorted({int(x, 16) for x in re.findall(r"\*/\s*(0x[0-9a-f]{8})", body)})
json.dump(out, sys.stdout, ensure_ascii=False, separators=(",", ":"))
