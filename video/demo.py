#!/usr/bin/env python3
"""RealmBudget demo film: a three minute CLI walkthrough.

Rendered frame by frame with Pillow, following docs/demo-script.md. The world
is the terminal; the frame around it uses the landing page's flat palette and
type. No gradients anywhere: every colour is flat, every fade is a mix toward
the flat ground.

  python3 video/demo.py --stills 2,20,60
  python3 video/demo.py --render
"""
import json
import math
import os
import subprocess
import sys
import wave

import numpy as np
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
FONTS = os.path.join(ROOT, "video", "out", "fonts")
OUT = os.path.join(ROOT, "video", "out", "demo")

W, H = 1920, 1080
FPS = 30
DUR = 168.0

# Flat palette, taken from site/index.html.
C = {
    "void": (7, 5, 13),
    "panel": (14, 11, 26),
    "chrome": (20, 15, 36),
    "well": (9, 7, 18),
    "hair": (40, 32, 64),
    "hair2": (28, 22, 46),
    "paper": (244, 241, 255),
    "muted": (169, 161, 198),
    "faint": (111, 103, 149),
    "cyan": (34, 211, 238),
    "violet": (124, 58, 237),
    "magenta": (232, 121, 249),
    "amber": (251, 191, 36),
    "ink": (9, 7, 18),
}

_fonts = {}


def ensure_fonts():
    """The theme ships woff2; Pillow needs ttf. Convert once if missing."""
    src = os.path.join(ROOT, "site", "assets", "fonts")
    os.makedirs(FONTS, exist_ok=True)
    need = [f for f in os.listdir(src) if f.endswith(".woff2")]
    if all(os.path.exists(os.path.join(FONTS, f[:-6] + ".ttf")) for f in need):
        return
    try:
        from fontTools.ttLib import TTFont
    except ImportError:
        sys.exit("missing ttf fonts; run: pip install fonttools brotli")
    for f in need:
        ft = TTFont(os.path.join(src, f))
        ft.flavor = None
        ft.save(os.path.join(FONTS, f[:-6] + ".ttf"))


def F(name, size):
    key = (name, size)
    if key not in _fonts:
        _fonts[key] = ImageFont.truetype(os.path.join(FONTS, name), size)
    return _fonts[key]


def U(size, weight=700):
    return F({600: "unbounded-latin-600-normal.ttf",
              700: "unbounded-latin-700-normal.ttf",
              900: "unbounded-latin-900-normal.ttf"}[weight], size)


def S(size, weight=400, italic=False):
    if italic:
        return F("instrument-sans-latin-400-italic.ttf", size)
    return F({400: "instrument-sans-latin-400-normal.ttf",
              500: "instrument-sans-latin-500-normal.ttf",
              600: "instrument-sans-latin-600-normal.ttf"}[weight], size)


def M(size, weight=400):
    return F({400: "jetbrains-mono-latin-400-normal.ttf",
              500: "jetbrains-mono-latin-500-normal.ttf",
              700: "jetbrains-mono-latin-700-normal.ttf"}[weight], size)


def mix(a, b, t):
    t = max(0.0, min(1.0, t))
    return tuple(int(round(a[i] + (b[i] - a[i]) * t)) for i in range(3))


def ease(t):
    t = max(0.0, min(1.0, t))
    return 1 - (1 - t) ** 3


def spaced(d, x, y, s, f, fill, tracking=0.16):
    step = tracking * f.size
    for ch in s:
        d.text((x, y), ch, font=f, fill=fill, anchor="lt")
        x += d.textlength(ch, font=f) + step
    return x


def ellipsize(d, s, f, maxw):
    if d.textlength(s, font=f) <= maxw:
        return s
    cut = s
    while cut and d.textlength(cut + "\u2026", font=f) > maxw:
        cut = cut[:-1]
    return cut + "\u2026" if cut else ""


# ---------------------------------------------------------------- background
def make_ground():
    img = Image.new("RGB", (W, H), C["void"])
    d = ImageDraw.Draw(img)
    # A flat dot grid, no mask or gradient.
    for y in range(70, H, 56):
        for x in range(56, W, 56):
            d.rectangle([x, y, x + 2, y + 2], fill=(17, 12, 30))
    return img


GROUND = make_ground()

# ---------------------------------------------------------------- content
# Rows are relative to the shot start. A line is a list of (text, colour)
# segments. A prompt is typed; a line appears.
SHOTS = [
    dict(n="01", label="INTRO", start=0.0, end=13.0, accent="cyan", chain=""),
    dict(n="02", label="CATCH", start=13.0, end=40.0, accent="cyan", chain="local shell",
         caption="It measures gas per call, checks it against a budget, and lints for costly patterns.",
         rows=[
             ("prompt", "cd ~/RealmBudget", 0.6),
             ("prompt", "./scripts/check-env.sh", 1.7),
             ("line", [("go       ", C["faint"]), ("go version go1.25.9 linux/amd64", C["muted"])], 3.0),
             ("line", [("gno      ", C["faint"]), ("gno version: v1.8.1", C["muted"])], 3.15),
             ("line", [("gnokey   ", C["faint"]), ("gnokey version: v1.8.1", C["muted"])], 3.3),
             ("line", [("gnodev   ", C["faint"]), ("present (no version flag)", C["muted"])], 3.45),
             ("blank", None, 3.6),
             ("prompt", "realmbudget lint --config examples/realmbudget.toml", 4.4),
             ("line", [("examples/sample-realm-bad/realm.gno:9: RB005: Render ranges over all package state without paging", C["amber"])], 6.3),
             ("line", [("  fix: limit Render output to a page of the collection", C["muted"])], 6.6),
             ("line", [("lint exit=1", C["magenta"])], 7.2),
             ("blank", None, 7.5),
             ("comment", "# one finding: Render walks every item the collection holds", 8.2),
             ("prompt", "", 10.4),
         ]),
    dict(n="03", label="FIX", start=40.0, end=60.0, accent="cyan", chain="local shell",
         caption="The fix bounds the page at ten items. The same change saved 144,510 gas over 200 items.",
         rows=[
             ("prompt", "diff -u examples/sample-realm-bad/realm.gno examples/sample-realm-good/realm.gno", 0.6),
             ("line", [("--- examples/sample-realm-bad/realm.gno", C["muted"])], 3.0),
             ("line", [("+++ examples/sample-realm-good/realm.gno", C["muted"])], 3.2),
             ("line", [("@@ -1,12 +1,15 @@", C["cyan"])], 3.4),
             ("line", [("-package samplebad", C["magenta"])], 3.6),
             ("line", [("+package samplegood", C["cyan"])], 3.8),
             ("line", [("-for _, item := range items {", C["magenta"])], 4.0),
             ("line", [("+for i, item := range items {", C["cyan"])], 4.2),
             ("line", [("+    if i >= 10 {", C["cyan"])], 4.4),
             ("line", [("+        break", C["cyan"])], 4.6),
             ("line", [("+    }", C["cyan"])], 4.8),
             ("blank", None, 5.0),
             ("prompt", "realmbudget lint --config examples/realmbudget.toml examples/sample-realm-good", 5.6),
             ("line", [("lint exit=0", C["cyan"]), ("  \u00b7  no findings", C["muted"])], 7.6),
             ("prompt", "", 8.2),
         ]),
    dict(n="04", label="BUDGET", start=60.0, end=98.0, accent="magenta", chain="onyx-1 \u00b7 2026-12-05",
         caption="On onyx-1, the board's own Publish is measured against a 20,000,000 gas budget. It passes, and the report is hashed.",
         rows=[
             ("prompt", "realmbudget check --config live.toml --format json", 0.7),
             ("line", [("{", C["faint"])], 2.6),
             ("line", [('  "calls": [', C["muted"])], 2.65),
             ("line", [('    { "func": ', C["muted"]), ('"Publish"', C["paper"]), (', "gas": ', C["muted"]), ("4442361", C["paper"]), (",", C["muted"])], 2.7),
             ("line", [('      "max_gas": ', C["muted"]), ("20000000", C["paper"]), (', "status": ', C["muted"]), ('"pass"', C["cyan"]), (" }", C["muted"])], 2.78),
             ("line", [('  ],', C["muted"])], 2.86),
             ("line", [('  "hash": ', C["muted"]), ('"sha256:0943cbd35ba71c921ccc5356887cad1e12a5ede3a572f6bf8c9fac0115b72725",', C["amber"])], 2.94),
             ("line", [('  "realm": "gno.land/r/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/budgetboard",', C["faint"])], 3.02),
             ("line", [('  "source": ', C["muted"]), ('"testnet"', C["paper"]), (",", C["muted"])], 3.1),
             ("line", [('  "tool_version": ', C["muted"]), ('"0.1.0"', C["paper"])], 3.16),
             ("line", [("}", C["faint"])], 3.22),
             ("blank", None, 3.4),
             ("line", [("check exit=0", C["cyan"]), ("  \u00b7  pass", C["muted"])], 4.1),
             ("prompt", "", 4.8),
         ]),
    dict(n="05", label="PUBLISH", start=98.0, end=126.0, accent="amber", chain="onyx-1 \u00b7 2026-12-05",
         caption="Publishing sends the per-function numbers and the hash, not the full report.",
         rows=[
             ("prompt", "realmbudget publish --config live.toml --report report.json", 0.7),
             ("line", [('("ok" string)', C["cyan"])], 2.7),
             ("blank", None, 3.0),
             ("line", [("GAS USED        ", C["faint"]), ("4,363,399", C["paper"])], 3.4),
             ("line", [("HEIGHT          ", C["faint"]), ("1,643,233", C["paper"])], 3.6),
             ("line", [("STORAGE DELTA   ", C["faint"]), ("2,227 bytes", C["paper"])], 3.8),
             ("line", [("STORAGE FEE     ", C["faint"]), ("222,700ugnot", C["paper"])], 4.0),
             ("line", [("TX HASH         ", C["faint"]), ("n0LISI0kPkgK/zyXsVVIRNbLHN1llW+F3qhY79crOg8=", C["muted"])], 4.2),
             ("blank", None, 4.4),
             ("line", [("published gno.land/r/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/budgetboard", C["muted"])], 4.6),
             ("line", [("  sha256:0943cbd35ba71c921ccc5356887cad1e12a5ede3a572f6bf8c9fac0115b72725", C["amber"])], 4.9),
             ("prompt", "", 5.8),
         ]),
    dict(n="06", label="BOARD", start=126.0, end=156.0, accent="amber", chain="onyx-1 \u00b7 2026-12-05",
         caption="One row per realm and publisher. Anyone can re-hash the report to check it."),
    dict(n="07", label="LINKS", start=156.0, end=DUR, accent="violet", chain=""),
]

# Narration drives the cut: each shot lasts its clip plus a short tail, so no
# shot sits on a frozen screen.
VO_DIR = os.path.join(ROOT, "video", "out", "vo")
VO_OFFSET = [0.9, 0.6, 0.6, 0.6, 0.6, 0.6, 0.8]
VO_TAIL = [1.5, 1.5, 1.5, 1.5, 1.5, 1.5, 2.2]
MIN_DUR = [7.5, 10.0, 9.0, 8.0, 8.0, 9.0, 6.0]


def _vo_durations():
    path = os.path.join(VO_DIR, "durations.json")
    if os.path.exists(path):
        with open(path) as f:
            return json.load(f)
    return [0.0] * len(SHOTS)


VO_DURS = _vo_durations()
_cursor = 0.0
for _i, _s in enumerate(SHOTS):
    _d = max(MIN_DUR[_i], VO_OFFSET[_i] + VO_DURS[_i] + VO_TAIL[_i])
    _s["start"] = _cursor
    _s["end"] = _cursor + _d
    _s["dur"] = _d
    _cursor += _d
DUR = _cursor

REPO = "github.com/Tollcraft/RealmBudget"
BOARD = "onyx.testnets.gno.land/r/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/budgetboard"
HASH = "sha256:0943cbd35ba71c921ccc5356887cad1e12a5ede3a572f6bf8c9fac0115b72725"
ADDR = "g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2"


def prompt_width(d, f):
    return d.textlength("~/RealmBudget $ ", font=f)


# ---------------------------------------------------------------- terminal
PANEL = (180, 140, 1740, 860)
CHROME_H = 52
TX, TY = 220, 228
LINE = 34
CPS = 46.0


def draw_shell(d, shot, phase):
    """The app frame: window chrome, title and a chain chip."""
    x0, y0, x1, y1 = PANEL
    d.rounded_rectangle([x0, y0, x1, y1], radius=16, fill=C["panel"], outline=C["hair"], width=1)
    d.rounded_rectangle([x0, y0, x1, y0 + CHROME_H], radius=16, fill=C["chrome"])
    d.rectangle([x0, y0 + CHROME_H - 16, x1, y0 + CHROME_H], fill=C["chrome"])
    d.line([x0, y0 + CHROME_H, x1, y0 + CHROME_H], fill=C["hair"])

    dots = [C["cyan"], C["magenta"], C["amber"]]
    for i, col in enumerate(dots):
        cx = x0 + 30 + i * 22
        d.ellipse([cx - 6, y0 + 20, cx + 6, y0 + 32], fill=col)

    title = "realmbudget \u2014 zsh"
    d.text((x0 + 108, y0 + 15), title, font=M(17, 500), fill=C["muted"], anchor="lt")

    if shot["chain"]:
        f = M(14)
        w = d.textlength(shot["chain"], font=f)
        cx1 = x1 - 26
        cx0 = cx1 - w - 26
        d.rounded_rectangle([cx0, y0 + 14, cx1, y0 + 38], radius=12, fill=C["well"], outline=C["hair2"])
        d.text(((cx0 + cx1) / 2, y0 + 18), shot["chain"], font=f, fill=C["faint"], anchor="mt")


def draw_rows(d, shot, t, accent):
    rows = shot["rows"]
    rel = t - shot["start"]
    y = TY
    cursor_xy = None
    last = None
    for kind, payload, t0 in rows:
        if rel < t0:
            break
        if kind == "blank":
            y += LINE
            last = None
            continue
        if kind == "line":
            x = TX
            for seg, col in payload:
                d.text((x, y), seg, font=M(21), fill=col, anchor="lt")
                x += d.textlength(seg, font=M(21))
            last = None
        elif kind == "comment":
            d.text((TX, y), payload, font=M(21), fill=C["faint"], anchor="lt")
            last = None
        elif kind == "prompt":
            typed = payload
            n = int((rel - t0) * CPS)
            shown = typed[:max(0, n)]
            d.text((TX, y), "~/RealmBudget", font=M(21), fill=C["cyan"], anchor="lt")
            px = TX + d.textlength("~/RealmBudget", font=M(21))
            d.text((px, y), " $ ", font=M(21), fill=C["violet"], anchor="lt")
            px += d.textlength(" $ ", font=M(21))
            d.text((px, y), shown, font=M(21), fill=C["paper"], anchor="lt")
            tx = px + d.textlength(shown, font=M(21))
            if n < len(typed):
                cursor_xy = (tx + 2, y)
            elif typed == "":
                cursor_xy = (px + 2, y)
            last = (px, y) if typed == "" else None
        y += LINE

    if cursor_xy is None and last is not None:
        cursor_xy = last
    if cursor_xy is not None:
        on = (t * 2.0) % 1.0 < 0.55
        if on:
            cx, cy = cursor_xy
            d.rectangle([cx, cy + 2, cx + 12, cy + 25], fill=accent)

    return y


# ---------------------------------------------------------------- browser
def draw_browser(d, t, shot):
    rel = t - shot["start"]
    x0, y0, x1, y1 = PANEL
    d.rounded_rectangle([x0, y0, x1, y1], radius=16, fill=C["panel"], outline=C["hair"], width=1)
    d.rounded_rectangle([x0, y0, x1, y0 + CHROME_H], radius=16, fill=C["chrome"])
    d.rectangle([x0, y0 + CHROME_H - 16, x1, y0 + CHROME_H], fill=C["chrome"])
    d.line([x0, y0 + CHROME_H, x1, y0 + CHROME_H], fill=C["hair"])

    # back / forward chevrons, drawn as lines
    for i in range(2):
        cx = x0 + 34 + i * 30
        dirn = -1 if i == 0 else 1
        d.line([cx + 4 * dirn, y0 + 18, cx - 3 * dirn, y0 + 26], fill=C["faint"], width=2)
        d.line([cx - 3 * dirn, y0 + 26, cx + 4 * dirn, y0 + 34], fill=C["faint"], width=2)

    # address pill
    ax0, ax1 = x0 + 96, x1 - 150
    d.rounded_rectangle([ax0, y0 + 12, ax1, y0 + 40], radius=14, fill=C["well"], outline=C["hair2"])
    d.text((ax0 + 18, y0 + 18), "https://" + BOARD, font=M(14), fill=C["muted"], anchor="lt")
    d.line([ax1 - 34, y0 + 27, ax1 - 28, y0 + 33], fill=C["cyan"], width=2)
    d.line([ax1 - 28, y0 + 33, ax1 - 17, y0 + 19], fill=C["cyan"], width=2)

    # page
    px0, px1 = x0 + 44, x1 - 44
    py = y0 + CHROME_H + 42
    d.text((px0, py - 8), "RealmBudget board", font=U(40, 700), fill=C["paper"], anchor="lt")
    py += 56
    d.text((px0, py), "1 entries, page 1 of 1.", font=M(16), fill=C["muted"], anchor="lt")
    py += 34

    # table
    cols = [("Realm", 430), ("Publisher", 300), ("Source", 110), ("Functions", 110), ("Hash", 430)]
    hf = M(14, 700)
    tf = M(16)
    x = px0
    for name, w in cols:
        d.text((x, py), name.upper(), font=hf, fill=C["faint"], anchor="lt")
        x += w
    py += 28
    d.line([px0, py, px1, py], fill=C["hair2"])
    py += 14

    cells = [
        ("gno.land/r/" + ADDR + "/budgetboard", 430),
        (ADDR, 300),
        ("testnet", 110),
        ("1", 110),
        (HASH, 430),
    ]
    x = px0
    for (txt, w), (_, _w) in zip(cells, cols):
        d.text((x, py), ellipsize(d, txt, tf, w - 24), font=tf, fill=C["paper"], anchor="lt")
        x += w
    py += 36
    d.line([px0, py, px1, py], fill=C["hair2"])
    py += 34

    # the selected record, standing in for the row's detail view
    rel2 = max(0.0, rel - 3.0)
    a = ease(rel2 / 0.5)
    bcol = mix(C["void"], C["amber"], a)
    if a > 0:
        d.rounded_rectangle([px0, py, px1, py + 118], radius=12, fill=C["well"], outline=bcol)
        d.text((px0 + 26, py + 18), "HASH", font=M(13, 700), fill=C["faint"], anchor="lt")
        d.text((px0 + 26, py + 42), HASH, font=M(19), fill=bcol, anchor="lt")
        d.text((px0 + 26, py + 78), "REALM   gno.land/r/" + ADDR + "/budgetboard", font=M(14), fill=C["muted"], anchor="lt")
        d.text((px1 - 240, py + 18), "matches the published report", font=S(15, 400, italic=True), fill=C["faint"], anchor="lt")


# ---------------------------------------------------------------- title
def draw_title(d, t):
    a1 = ease((t - 0.15) / 0.7)
    a2 = ease((t - 0.75) / 0.7)
    a3 = ease((t - 1.25) / 0.7)
    a4 = ease((t - 1.85) / 0.7)
    a5 = ease((t - 2.5) / 0.7)

    d.text((180, 116), "GNOME TAVERN HACKATHON \u00b7 2026", font=M(14), fill=mix(C["void"], C["faint"], a1), anchor="lt")
    # a rule that draws in
    d.line([180, 150, 180 + 210 * a1, 150], fill=mix(C["void"], C["violet"], a1), width=2)

    wf = U(112, 900)
    d.text((178, 262 + (1 - a2) * 16), "RealmBudget", font=wf, fill=mix(C["void"], C["paper"], a2), anchor="lt")

    d.text((182, 430 + (1 - a3) * 12), "Gas budgets for Gno realms.", font=S(46, 500), fill=mix(C["void"], C["paper"], a3), anchor="lt")
    d.text((184, 496 + (1 - a3) * 12), "Measure every call. Lint the costly pattern. Publish the proof.", font=S(25), fill=mix(C["void"], C["muted"], a3), anchor="lt")

    chips = [("LINT", "static", C["cyan"]), ("BUDGET", "per call", C["magenta"]), ("PUBLISH", "on chain", C["amber"])]
    cx = 182
    cy = 596 + (1 - a4) * 10
    for i, (name, sub, col) in enumerate(chips):
        ca = ease((t - 1.85 - i * 0.12) / 0.5)
        f = M(15, 700)
        w = 56 + d.textlength(name, font=f) + 14 + d.textlength(sub, font=S(17)) + 26
        c = mix(C["void"], col, ca)
        txt = mix(C["void"], C["paper"], ca)
        d.rounded_rectangle([cx, cy, cx + w, cy + 48], radius=24, fill=mix(C["void"], C["panel"], ca), outline=c)
        d.ellipse([cx + 18, cy + 20, cx + 28, cy + 30], fill=c)
        d.text((cx + 38, cy + 15), name, font=f, fill=txt, anchor="lt")
        d.text((cx + 38 + d.textlength(name, font=f) + 14, cy + 13), sub, font=S(17), fill=mix(C["void"], C["muted"], ca), anchor="lt")
        cx += w + 18

    d.text((184, 722), REPO, font=M(19), fill=mix(C["void"], C["muted"], a5), anchor="lt")
    d.text((184, 758), "Live board  " + BOARD, font=M(16), fill=mix(C["void"], C["faint"], a5), anchor="lt")


# ---------------------------------------------------------------- outro
def draw_outro(d, t, shot):
    rel = t - shot["start"]
    a1 = ease(rel / 0.8)
    a2 = ease((rel - 0.5) / 0.7)
    a3 = ease((rel - 1.0) / 0.7)
    d.text((180, 250), "RealmBudget", font=U(104, 900), fill=mix(C["void"], C["paper"], a1), anchor="lt")
    d.text((184, 410), "Measure. Lint. Publish.", font=S(42, 500), fill=mix(C["void"], C["muted"], a2), anchor="lt")
    d.line([184, 500, 184 + 520 * a2, 500], fill=mix(C["void"], C["violet"], a2), width=2)
    d.text((184, 560), REPO, font=M(26), fill=mix(C["void"], C["paper"], a3), anchor="lt")
    d.text((184, 606), BOARD, font=M(19), fill=mix(C["void"], C["cyan"], a3), anchor="lt")
    d.text((184, 684), "One row per realm and publisher \u00b7 anyone can re-hash the report", font=S(21), fill=mix(C["void"], C["faint"], a3), anchor="lt")


# ---------------------------------------------------------------- frame
def draw_topbar(d, shot):
    d.text((180, 38), "REALMBUDGET", font=U(19, 700), fill=C["paper"], anchor="lt")
    ax = 180 + d.textlength("REALMBUDGET", font=U(19, 700)) + 26
    d.text((ax, 43), shot["n"] + " \u00b7 " + shot["label"], font=M(14, 700), fill=C[shot["accent"]], anchor="lt")
    d.text((W - 180, 44), "MEASURE \u00b7 LINT \u00b7 PUBLISH", font=M(12), fill=C["faint"], anchor="rt")
    d.line([180, 92, W - 180, 92], fill=C["hair2"])


def draw_caption(d, shot, t):
    if not shot.get("caption"):
        return
    rel = t - shot["start"]
    a = ease((rel - 0.35) / 0.5)
    if a <= 0:
        return
    y = 906 + (1 - a) * 8
    col = C[shot["accent"]]
    d.rectangle([180, y + 3, 184, y + 52], fill=mix(C["void"], col, a))
    f = S(28)
    line = shot["caption"]
    d.text((208, y), line, font=f, fill=mix(C["void"], C["paper"], a * 0.92), anchor="lt")


def draw_progress(d, t):
    d.line([0, H - 6, W, H - 6], fill=C["hair2"])
    x = W * (t / DUR)
    d.rectangle([0, H - 6, x, H - 3], fill=C["violet"])
    for shot in SHOTS[1:-1]:
        sx = W * (shot["start"] / DUR)
        d.line([sx, H - 9, sx, H - 3], fill=C["void"], width=2)


def frame(t):
    img = GROUND.copy()
    d = ImageDraw.Draw(img)

    if t < SHOTS[1]["start"]:
        draw_title(d, t)
    elif t >= SHOTS[-1]["start"]:
        draw_topbar(d, SHOTS[-1])
        draw_outro(d, t, SHOTS[-1])
    else:
        shot = next(s for s in SHOTS if s["start"] <= t < s["end"])
        draw_topbar(d, shot)
        if shot["n"] == "06":
            draw_browser(d, t, shot)
        else:
            draw_shell(d, shot, t)
            draw_rows(d, shot, t, C[shot["accent"]])
        draw_caption(d, shot, t)

    draw_progress(d, t)
    return img


# ---------------------------------------------------------------- audio
def _load_wav(path):
    with wave.open(path) as w:
        a = np.frombuffer(w.readframes(w.getnframes()), dtype=np.int16).astype(np.float32) / 32768
        if w.getnchannels() == 2:
            a = a.reshape(-1, 2).mean(axis=1)
    return a


def _trim(a, thr=0.008, pad=0.1):
    idx = np.where(np.abs(a) > thr)[0]
    if len(idx) == 0:
        return a
    sr = 44100
    return a[max(0, idx[0] - int(pad * sr)): min(len(a), idx[-1] + int(pad * sr))]


def build_audio():
    sr = 44100
    n = int(DUR * sr)
    buf = np.zeros(n, dtype=np.float32)
    rng = np.random.default_rng(7)

    def add(at, samples, gain):
        i = int(at * sr)
        if i < 0 or i >= n:
            return
        seg = samples[: max(0, n - i)]
        buf[i:i + len(seg)] += seg * gain

    # A quiet room tone, so the gaps between lines are not dead.
    rough = rng.normal(0, 1, n // 10 + 1).astype(np.float32)
    rough = np.convolve(rough, np.ones(40, dtype=np.float32) / 40, mode="same")
    buf += np.repeat(rough, 10)[:n] * 0.0035

    clicks = []
    for shot in SHOTS:
        for kind, payload, t0 in shot.get("rows", []):
            at = shot["start"] + t0
            if kind == "prompt":
                for c in range(0, len(payload), 4):
                    clicks.append(at + c / CPS)
            elif kind in ("line", "comment"):
                clicks.append(at)

    click = rng.normal(0, 1, int(0.007 * sr)).astype(np.float32)
    click *= np.exp(-np.linspace(0, 7, len(click)))
    for at in clicks:
        add(at, click, 0.008)

    # Narration, trimmed and held at a steady level.
    for i, shot in enumerate(SHOTS):
        path = os.path.join(VO_DIR, "seg%d.wav" % (i + 1))
        if not os.path.exists(path):
            continue
        a = _trim(_load_wav(path))
        rms = float(np.sqrt((a * a).mean())) or 1.0
        peak = float(np.max(np.abs(a))) or 1.0
        gain = min(0.078 / rms, 0.92 / peak)
        add(shot["start"] + VO_OFFSET[i], a * gain, 1.0)

    # Two soft chimes: the publish and the end card.
    for at in (SHOTS[4]["start"] + 2.2, SHOTS[6]["start"] + 0.3):
        for freq, off in ((660, 0.0), (880, 0.12)):
            tt = np.arange(int(0.5 * sr)) / sr
            s = np.sin(2 * np.pi * freq * tt) * np.exp(-tt * 6)
            add(at + off, s.astype(np.float32), 0.045)

    peak = float(np.max(np.abs(buf))) or 1.0
    buf = buf / peak * 0.9
    pcm = (buf * 32767).astype(np.int16)
    path = os.path.join(OUT, "demo.wav")
    os.makedirs(OUT, exist_ok=True)
    with wave.open(path, "wb") as w:
        w.setnchannels(1)
        w.setsampwidth(2)
        w.setframerate(sr)
        w.writeframes(pcm.tobytes())
    return path


# ---------------------------------------------------------------- main
def main():
    os.makedirs(OUT, exist_ok=True)
    if "--stills" in sys.argv:
        times = [float(x) for x in sys.argv[sys.argv.index("--stills") + 1].split(",")]
        for t in times:
            frame(t).save(os.path.join(OUT, "still_%05.1f.png" % t))
            print("still", t)
        return

    if "--render" not in sys.argv:
        print("usage: demo.py --stills 1,2,3 | --render")
        return

    audio = build_audio()
    total = int(DUR * FPS)
    ff = os.path.expanduser("~/.local/bin/ffmpeg")
    outfile = os.path.join(OUT, "realmbudget-demo.mp4")
    cmd = [
        ff, "-y", "-f", "rawvideo", "-pix_fmt", "rgb24", "-s", "%dx%d" % (W, H),
        "-r", str(FPS), "-i", "-", "-i", audio,
        "-c:v", "libx264", "-preset", "medium", "-crf", "14", "-pix_fmt", "yuv420p",
        "-c:a", "aac", "-b:a", "192k", "-shortest", "-movflags", "+faststart", outfile,
    ]
    proc = subprocess.Popen(cmd, stdin=subprocess.PIPE, stderr=subprocess.DEVNULL)
    for i in range(total):
        proc.stdin.write(frame(i / FPS).tobytes())
        if i % 300 == 0:
            print("frame %d/%d" % (i, total), flush=True)
    proc.stdin.close()
    proc.wait()
    print("wrote", outfile)


if __name__ == "__main__":
    ensure_fonts()
    main()
