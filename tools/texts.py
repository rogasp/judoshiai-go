#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""Takes the texts the pages need from JudoShiai's own translations.
Usage: texts.py <judoshiai source> > internal/web/page/texts.json"""
import ast, glob, json, re, sys
KEYS = """ID:|Name:|Weight:|Corrected:|Control:|Category:|OK|NOK|WARNING: NO CONTROL|Preferences|Help|Communication node|Own IP addresses|Scale Serial Interface|Scale Correction Table|No manual edit|Automatic send|Password|Print label|No margins|Fit page|SVG Templates|Quit|Manual|About|Scale Correction|In Use|Real|Display|Error|ERROR|Old Password:|New Password:|Wrong password!|Password:|Address of the communication node|IP address:|(Connection OK)|(Connection broken)|Serial Communication|Device|Baudrate|Type|Cancel|Language|Full screen mode|Normal display|Small display|Horizontal display|Mirror tatami order|Red background|Show bracket|Show Tatami|Tatami|Write to file|Font|Prev. winner:|Category starts|Round|Round Robin|Repechage|Semifinal|Bronze|Silver medal match|Final|Contest|Match duration: automatic|Match duration: 2 min (short pin times)|Match duration: 2 min|Match duration: 3 min|Match duration: 4 min|Match duration: 5 min|Golden Score|Hantei: white wins|Hantei: blue wins|Hansoku-make to white|Hansoku-make to blue|Hikiwake|Clear selection|Switch sides|View Log|Show Competitors|Replay Video|Stop clock on Ippon|Confirm New Match|Confirm SVG File|View clocks only|No SOREMADE/IPPON texts|Show competitors|Require judogi control|Display layout 1|Display layout 2|Display layout 3|Display layout 4|Display layout 5|Display customized layout|Custom Layout File|Name format|Name Surname, Country/Club|Surname, Name, Country/Club|Country/Club  Surname, Name|Country  Surname, Name|Club  Surname, Name|Country Surname|Club Surname|Surname, Name|Surname|Country|Club|Contest area|Contest area not chosen|Video server|Set time|Increment time|Decrement time|Increment pin time|Decrement pin time|Set clocks|Clock:|Normal operation|Slave mode|Advertise|Sound|Quick guide|Old|Start Golden Score?|No Limit|Start New Match?|WINNER|Match:|Next:|Points going to blue|Points going to white|White won the voting|Blue won the voting|White has a judogi problem.|Blue has a judogi problem.|REST TIME|CONTROL""".split("|")
LANGS = [("fi","Suomi","finland"),("sv","Svensk","sweden"),("en","English","uk"),("es","Español","spain"),("et","Eesti","estonia"),("uk","Українська","ukraine"),("is","Íslenska","iceland"),("nb","Norsk","norway"),("pl","Polski","poland"),("sk","Slovenčina","slovakia"),("nl","Nederlands","netherlands"),("cs","Čeština","czech"),("de","Deutsch","germany"),("da","Dansk","denmark"),("he","עברית","israel"),("fr","Français","france"),("fa","فارسی","iran"),("en_CA","English","canada"),("fr_CA","Français","quebec"),("en_US","English","USA")]
def read(name):
    out, key, val, at, fuzzy = {}, "", "", None, False
    def keep():
        if key and val and not fuzzy: out[key] = val
    for line in open(name, encoding="utf-8"):
        line = line.strip()
        if line.startswith("#,") and "fuzzy" in line: keep(); key = val = ""; fuzzy = True; at = None
        elif line.startswith("msgid "):
            if at == "val": keep(); fuzzy = False
            key, val, at = ast.literal_eval(line[6:]), "", "key"
        elif line.startswith("msgstr "): val, at = ast.literal_eval(line[7:]), "val"
        elif line.startswith('"') and at == "key": key += ast.literal_eval(line)
        elif line.startswith('"') and at == "val": val += ast.literal_eval(line)
    keep()
    return out
res = []
for code, own, flag in LANGS:
    f = [] if code == "en" else [x for x in glob.glob(sys.argv[1] + "/common/judoshiai-*.po") if re.search(r"judoshiai-" + (code if "_" in code else code + "_") , x) and (("_CA" in x or "_US" in x) == ("_" in code))]
    t = read(f[0]) if f else {}
    res.append({"code": code, "own": own, "flag": flag, "texts": {k: t[k] for k in KEYS if k in t and t[k] != k}})
json.dump(res, sys.stdout, ensure_ascii=False, indent=1)
