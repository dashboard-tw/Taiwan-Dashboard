# 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
# Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
# SPDX-License-Identifier: AGPL-3.0-only

# 產生合作夥伴徽章 SVG，文字轉成外框
import sys, os, re
from fontTools.ttLib import TTFont
from fontTools.varLib import instancer
from fontTools.pens.svgPathPen import SVGPathPen
from fontTools.pens.transformPen import TransformPen
from fontTools.pens.boundsPen import BoundsPen

# python scripts/badges/generate.py NotoSansTC-VF.ttf frontend/public/badges/partners
VF, out = sys.argv[1], sys.argv[2]
os.makedirs(out, exist_ok=True)
F = {}


def font(w):
    if w not in F:
        F[w] = instancer.instantiateVariableFont(TTFont(VF), {'wght': w})
    return F[w]


def width(s, w, size, track=0):
    f = font(w); gs = f.getGlyphSet(); cm = f.getBestCmap(); k = size / f['head'].unitsPerEm
    return sum(gs[cm[ord(c)]].width * k for c in s) + track * (len(s) - 1)


def text(s, w, size, x, base, fill, track=0):
    f = font(w); gs = f.getGlyphSet(); cm = f.getBestCmap(); k = size / f['head'].unitsPerEm
    pen = SVGPathPen(gs)
    for c in s:
        g = cm[ord(c)]
        gs[g].draw(TransformPen(pen, (k, 0, 0, -k, x, base)))
        x += gs[g].width * k + track
    return f'<path fill="{fill}" d="{pen.getCommands()}"/>'


RINGS = [('M272.9 41.7A215 215 0 0 1 395.6 419.5', '#2f7ce0'), ('M368.3 439.3A215 215 0 0 1 92.5 395.6', '#22b8a6'),
         ('M72.7 368.3A215 215 0 0 1 72.7 143.7', '#f5b638'), ('M92.5 116.4A215 215 0 0 1 239.1 41.7', '#f06a5a')]
POLY = '138.849,24.063 133.389,14.317 124.214,12 119.199,9.905 112.913,2 101.611,4.19 91.103,13.111 75.103,18.508 68.881,25.968 61.706,41.524 49.58,52.127 43.706,63.619 16.246,110.508 7.326,134.794 6.468,150.286 2.151,163.016 9.484,179.968 14.214,201.016 26.246,214.762 37.389,223.302 46.151,243.429 46.532,253.556 56.278,258 59.96,224.254 69.865,202.762 78.5,195.682 97.262,164.921 112.914,102.373 112.659,93.651 129.294,62.762 128.373,34.095'


def logo(x, y, size, island, mono=None):
    s = size / 512
    r = ''.join(f'<path d="{d}" fill="none" stroke="{mono or c}" stroke-width="56"/>' for d, c in RINGS)
    return (f'<g transform="translate({x} {y}) scale({s:.5f})">{r}'
            f'<polygon transform="translate(160.12 83.20) scale(1.36)" fill="{island}" points="{POLY}"/></g>')


def vcenter(s, w, size, H):
    f = font(w); gs = f.getGlyphSet(); cm = f.getBestCmap(); k = size / f['head'].unitsPerEm
    lo, hi = 1e9, -1e9
    for c in s:
        bp = BoundsPen(gs); gs[cm[ord(c)]].draw(bp)
        if bp.bounds:
            lo = min(lo, bp.bounds[1]); hi = max(hi, bp.bounds[3])
    return H / 2 + (hi + lo) / 2 * k


LABELS = {'ops': ('營運協力', '#6a3fb0'), 'data': ('資料協力', '#1f5fb8'), 'tech': ('技術協力', '#8a5a00')}
NAVY = '#0d1b2e'
H = 28
lw = width('臺灣儀表板', 700, 12.5)
PAD, LOGO, GAP = 8, 18, 7
L = PAD + LOGO + GAP + lw + PAD
NB = vcenter('臺灣儀表板', 700, 12.5, 28)

for key, (lab, acc) in LABELS.items():
    rw = width(lab, 500, 12, 1)
    W = 180
    LX = L + (W - L - rw) / 2
    LB = vcenter(lab, 500, 12, 28)
    title = f'{lab}｜臺灣儀表板 dashboard.tw'
    for theme in ('light', 'dark', 'black', 'white'):
        cid = f'c-{key}-{theme}'
        if theme in ('light', 'dark'):
            left = NAVY if theme == 'light' else '#1b2d47'
            b = (f'<clipPath id="{cid}"><rect width="{W}" height="{H}" rx="5"/></clipPath><g clip-path="url(#{cid})">'
                 f'<rect width="{L:.2f}" height="{H}" fill="{left}"/><rect x="{L:.2f}" width="{W-L:.2f}" height="{H}" fill="{acc}"/></g>')
            b += logo(PAD, 5, LOGO, '#ffffff') + text('臺灣儀表板', 700, 12.5, PAD + LOGO + GAP, NB, '#ffffff')
            b += text(lab, 500, 12, LX, LB, '#ffffff', 1)
        else:
            ink = '#000000' if theme == 'black' else '#ffffff'
            b = f'<rect x=".6" y=".6" width="{W-1.2}" height="{H-1.2}" rx="4.4" fill="none" stroke="{ink}" stroke-width="1.2"/>'
            b += f'<path d="M{L:.2f} 1v26" stroke="{ink}" stroke-width="1.2"/>'
            b += logo(PAD, 5, LOGO, ink, ink) + text('臺灣儀表板', 700, 12.5, PAD + LOGO + GAP, NB, ink)
            b += text(lab, 500, 12, LX, LB, ink, 1)
        svg = (f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {W} {H}" role="img" aria-label="{title}">'
               f'<title>{title}</title>{b}</svg>\n')
        svg = re.sub(r' d="[^"]*"', lambda m: re.sub(r'(\d+\.\d{2})\d+', r'\1', m.group(0)), svg)
        open(f'{out}/dashboard-tw-{key}-{theme}.svg', 'w', encoding='utf-8', newline='\n').write(svg)
SUP = '我支持臺灣儀表板'
sw = width(SUP, 700, 12.5)
SW = round(5 + LOGO + 6 + sw + 12)
SB = vcenter(SUP, 700, 12.5, H)
st = '我支持臺灣儀表板 dashboard.tw'
for theme, ink, fill, island, mono in (('light', NAVY, '#ffffff', NAVY, None), ('dark', '#ffffff', 'none', '#ffffff', None),
                                        ('black', '#000000', 'none', '#000000', '#000000'), ('white', '#ffffff', 'none', '#ffffff', '#ffffff')):
    b = f'<rect x=".6" y=".6" width="{SW-1.2}" height="{H-1.2}" rx="{(H-1.2)/2}" fill="{fill}" stroke="{ink}" stroke-width="1.2"/>'
    b += logo(5, 5, LOGO, island, mono) + text(SUP, 700, 12.5, 5 + LOGO + 6, SB, ink)
    svg = (f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {SW} {H}" role="img" aria-label="{st}">'
           f'<title>{st}</title>{b}</svg>\n')
    svg = re.sub(r' d="[^"]*"', lambda m: re.sub(r'(\d+\.\d{2})\d+', r'\1', m.group(0)), svg)
    open(f'{out}/dashboard-tw-supporter-{theme}.svg', 'w', encoding='utf-8', newline='\n').write(svg)
print('ok', SW)
