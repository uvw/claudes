"""Builds site/src/fonts/cell-mono-*.woff, the font the website uses.

Cell Mono is a subset of Iosevka Term. At 20px on a 25px line, one character
fills a 10x25px cell. The box-drawing glyphs are redrawn so their 1px strokes
land on whole pixels, and dashes and arrows move to the same row.

To rebuild it, for a new character or a new Iosevka:

1. Get PkgTTF-Unhinted-IosevkaTerm-VERSION.zip from
   https://github.com/be5invis/Iosevka/releases and check it against the
   release's SHA-256.txt. The committed files come from 34.9.2.
2. Add the character to UNICODES below.
3. Run it with Python 3 and fontTools (pip install fonttools), from the
   repository root:

   python site/hack/fonts.py PkgTTF-Unhinted-IosevkaTerm-34.9.2.zip

The license is in site/src/fonts/OFL.txt.
"""

import io
import math
import sys
import zipfile
from pathlib import Path

from fontTools import subset
from fontTools.pens.ttGlyphPen import TTGlyphPen
from fontTools.ttLib import TTFont

OUT = Path(__file__).parent.parent / "src" / "fonts"

# Iosevka's name for each weight, and the width of its horizontal strokes.
WEIGHTS = {100: ("Thin", 18), 300: ("Light", 56), 400: ("Regular", 70), 700: ("Bold", None)}

UNICODES = [
    *range(0x20, 0x7F),  # ASCII
    *range(0xA0, 0x180),  # accented Latin
    *range(0x2010, 0x2028),  # dashes, quotes, bullets, and the ellipsis
    *range(0x2030, 0x203B),  # primes and angle quotes
    0x20AC,  # euro
    0x2122,  # trademark
    *range(0x2190, 0x219A),  # arrows
    0x2212, 0x2248, 0x2260, 0x2264, 0x2265,  # minus, almost, not equal, at most, at least
    0x2318,  # the Command key, in the search box on a Mac
    *range(0x2500, 0x2580),  # box drawing
    *range(0x2580, 0x25A0),  # blocks
    0x26A0,  # the warning sign release-please puts on breaking changes
    0x2713, 0x2717,  # check and cross
]  # fmt: skip

# Font units: 1000 to the em, so 50 is 1px at 20px. A stroke fills pixel row 12
# and column 5 of its cell. Each arm runs 10 units past the cell, so neighbors
# overlap and leave no seam.
STROKE = 50
ROW, COL = (350, 400), (250, 300)
LEFT, RIGHT, TOP, BOTTOM = -10, 510, 1010, -260
CELL_BOTTOM = -250
ARMS = {
    "─": "LR", "│": "UD", "┌": "RD", "┐": "LD", "└": "RU", "┘": "LU", "├": "UDR", "┤": "UDL",
    "┬": "LRD", "┴": "LRU", "┼": "LRUD", "╴": "L", "╵": "U", "╶": "R", "╷": "D",
}  # fmt: skip
ARCS = {"╭": "RD", "╮": "LD", "╯": "LU", "╰": "RU"}
RADIUS = 225


def rect(pen, x0, y0, x1, y1):
    pen.moveTo((x0, y0))
    pen.lineTo((x0, y1))
    pen.lineTo((x1, y1))
    pen.lineTo((x1, y0))
    pen.closePath()


def quarter_ring(pen, cx, cy, start):
    """A quarter of a ring RADIUS wide around (cx, cy), from the angle start."""
    steps = 4
    step = math.pi / 2 / steps

    def at(radius, angle):
        return round(cx + radius * math.cos(angle)), round(cy + radius * math.sin(angle))

    outer, inner = RADIUS + STROKE / 2, RADIUS - STROKE / 2
    reach = math.cos(step / 2)
    pen.moveTo(at(outer, start + math.pi / 2))
    for i in reversed(range(steps)):
        pen.qCurveTo(at(outer / reach, start + (i + 0.5) * step), at(outer, start + i * step))
    pen.lineTo(at(inner, start))
    for i in range(steps):
        pen.qCurveTo(at(inner / reach, start + (i + 0.5) * step), at(inner, start + (i + 1) * step))
    pen.closePath()


def box_glyph(char):
    pen = TTGlyphPen(None)
    if char in ARMS:
        arms = ARMS[char]
        if "L" in arms:
            rect(pen, LEFT, ROW[0], COL[1], ROW[1])
        if "R" in arms:
            rect(pen, COL[0], ROW[0], RIGHT, ROW[1])
        if "U" in arms:
            rect(pen, COL[0], ROW[0], COL[1], TOP)
        if "D" in arms:
            rect(pen, COL[0], BOTTOM, COL[1], ROW[1])
    elif char in ARCS:
        arms = ARCS[char]
        x, y = sum(COL) / 2, sum(ROW) / 2
        cx = x + RADIUS if "R" in arms else x - RADIUS
        cy = y - RADIUS if "D" in arms else y + RADIUS
        start = {"RD": math.pi / 2, "LD": 0, "LU": -math.pi / 2, "RU": math.pi}[arms]
        quarter_ring(pen, cx, cy, start)
        if "D" in arms:
            rect(pen, COL[0], BOTTOM, COL[1], cy)
        else:
            rect(pen, COL[0], cy, COL[1], TOP)
        if cx < 0 or cx > 500:
            raise ValueError("The arc reaches past its cell")
    elif char == "╌":
        rect(pen, 0, ROW[0], 150, ROW[1])
        rect(pen, 250, ROW[0], 400, ROW[1])
    elif char == "╎":
        for i in range(5):
            y = CELL_BOTTOM + i * 250
            rect(pen, COL[0], y + 100, COL[1], y + 250)
    return pen.glyph()


def build(archive, value):
    name, stroke = WEIGHTS[value]
    member = next(n for n in archive.namelist() if n.endswith(f"/IosevkaTerm-{name}.ttf") or n == f"IosevkaTerm-{name}.ttf")
    font = TTFont(io.BytesIO(archive.read(member)))

    options = subset.Options()
    options.layout_features = ["calt", "ccmp"]  # calt joins --> and |-->
    options.name_IDs = ["*"]  # the copyright and the license travel with the font
    options.glyph_names = True
    options.hinting = False
    subsetter = subset.Subsetter(options)
    subsetter.populate(unicodes=UNICODES)
    subsetter.subset(font)

    glyf, cmap, hmtx = font["glyf"], font.getBestCmap(), font["hmtx"]
    missing = [f"U+{c:04X}" for c in UNICODES if c not in cmap]
    if missing:
        print(f"Iosevka {name} has no {' '.join(missing)}")

    # Text weights only: the thin one sets headings, and never meets a line.
    if value in (300, 400):
        for char in [*ARMS, *ARCS, "╌", "╎"]:
            glyph = cmap[ord(char)]
            glyf[glyph] = box_glyph(char)
            glyf[glyph].recalcBounds(glyf)
            hmtx[glyph] = (500, glyf[glyph].xMin)
        middle = 340  # where Iosevka centers its dashes and arrows
        low, high = middle - stroke / 2, middle + stroke / 2
        # The light weight's dashes are close to a pixel, so they become exactly
        # one and join the lines. The regular weight keeps its heavier ones.
        center = sum(ROW) / 2
        edges = ROW if value == 300 else (center - stroke / 2, center + stroke / 2)
        plain = {cmap[ord(c)] for c in "-+<>=~–—←→"}
        for glyph in font.getGlyphOrder():
            joined = ".join-" in glyph and "copyright" not in glyph
            shape = glyf[glyph]
            if not (glyph in plain or joined) or shape.numberOfContours <= 0:
                continue
            for i, (x, y) in enumerate(shape.coordinates):
                if abs(y - low) < 4:
                    y = edges[0]
                elif abs(y - high) < 4:
                    y = edges[1]
                else:
                    y += center - middle
                shape.coordinates[i] = (x, round(y))
            shape.recalcBounds(glyf)

    # Browsers accept the overlap bit only on a glyph's first point.
    for glyph in font.getGlyphOrder():
        if glyf[glyph].numberOfContours > 0:
            glyf[glyph].expand(glyf)
            for i in range(len(glyf[glyph].flags)):
                glyf[glyph].flags[i] &= 1

    # The cell's edges, so a baseline sits on a whole pixel at 20px.
    font["hhea"].ascent, font["hhea"].descent, font["hhea"].lineGap = 1000, CELL_BOTTOM, 0
    os2 = font["OS/2"]
    os2.sTypoAscender, os2.sTypoDescender, os2.sTypoLineGap = 1000, CELL_BOTTOM, 0
    os2.usWinAscent, os2.usWinDescent, os2.usWeightClass = 1000, 300, value
    for record in font["name"].names:
        if record.nameID in (1, 16):
            record.string = "Cell Mono"
        elif record.nameID == 4:
            record.string = f"Cell Mono {name}"
        elif record.nameID == 6:
            record.string = f"CellMono-{name}"

    # The same input gives the same bytes.
    font["head"].modified = font["head"].created
    font.recalcTimestamp = False
    font.flavor = "woff"
    path = OUT / f"cell-mono-{value}.woff"
    font.save(path)
    print(f"{path.name}: {path.stat().st_size} bytes, {len(font.getGlyphOrder())} glyphs")


def main():
    if len(sys.argv) != 2:
        sys.exit(__doc__)
    with zipfile.ZipFile(sys.argv[1]) as archive:
        for value in WEIGHTS:
            build(archive, value)


main()
