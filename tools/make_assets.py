#!/usr/bin/env python3
"""Generate print.png and demo.gif for ARA 1464 (PIL only, deterministic).

The artwork mirrors the real dark glass/magenta UI: constellation shell
web hero, sliders on the left, big-number stat cards below.
"""
import math
import os

from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ASSETS = os.path.join(ROOT, "assets")
BG = (11, 6, 20)
ACCENT = (232, 121, 249)
LIGHT = (253, 244, 255)
MUTED = (216, 180, 232)
CARD = (30, 18, 48)
LINE = (120, 60, 140)

F = "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
FB = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf"


def font(size, bold=False):
    return ImageFont.truetype(FB if bold else F, size)


def radius(alt, lo=92, hi=260):
    t = (math.log(alt) - math.log(160)) / (math.log(36000) - math.log(160))
    return lo + t * (hi - lo)


def draw_web(d, cx, cy, planes, sats, alt, phase=0.0, scale=1.0):
    for i in range(70):
        x = cx - 270 * scale + ((i * 137) % 540) * scale
        y = cy - 270 * scale + ((i * 251) % 540) * scale
        d.ellipse([x, y, x + 2, y + 2], fill=(120, 80, 140))
    for ref in (350, 550, 1200):
        r = radius(ref) * scale
        d.ellipse([cx - r, cy - r, cx + r, cy + r], outline=(90, 45, 105), width=1)
        d.text((cx + r * 0.7071 + 5, cy - r * 0.7071), f"{ref} km", font=font(int(13 * scale)), fill=MUTED)
    r = radius(alt) * scale
    for p in range(min(planes, 72)):
        ang = p * math.pi / min(planes, 72)
        d.line([cx + r * math.cos(ang), cy + r * math.sin(ang),
                cx - r * math.cos(ang), cy - r * math.sin(ang)], fill=(110, 55, 130), width=1)
    d.ellipse([cx - r, cy - r, cx + r, cy + r], outline=ACCENT, width=max(2, int(3 * scale)))
    drawn = 0
    for p in range(planes):
        if drawn >= 360:
            break
        base = p * math.pi / planes + phase
        for k in range(sats):
            if drawn >= 360:
                break
            ang = base + k * 2 * math.pi / sats
            x, y = cx + r * math.cos(ang), cy + r * math.sin(ang)
            d.ellipse([x - 3, y - 3, x + 3, y + 3], fill=LIGHT)
            drawn += 1
    er = 74 * scale
    d.ellipse([cx - er, cy - er, cx + er, cy + er], fill=(30, 16, 51), outline=ACCENT, width=2)
    d.text((cx, cy - 12 * scale), "ARA 1464", font=font(int(19 * scale), True), fill=LIGHT, anchor="mm")
    d.text((cx, cy + 14 * scale), f"{planes} x {sats} = {planes * sats}",
           font=font(int(14 * scale)), fill=MUTED, anchor="mm")


def slider(d, x, y, w, label, value, frac):
    d.text((x, y), label, font=font(16), fill=MUTED)
    d.text((x + w, y), value, font=font(17, True), fill=LIGHT, anchor="ra")
    d.rounded_rectangle([x, y + 28, x + w, y + 36], 4, fill=(60, 40, 80))
    d.rounded_rectangle([x, y + 28, x + w * frac, y + 36], 4, fill=ACCENT)
    kx = x + w * frac
    d.ellipse([kx - 9, y + 23, kx + 9, y + 41], fill=LIGHT, outline=ACCENT, width=2)


def stat_card(d, x, y, w, value, label):
    d.rounded_rectangle([x, y, x + w, y + 96], 16, fill=CARD, outline=LINE, width=1)
    d.text((x + 16, y + 14), value, font=font(30, True), fill=LIGHT)
    d.text((x + 16, y + 58), label, font=font(14), fill=MUTED)


def frame(planes=24, sats=22, alt=550, phase=0.0):
    img = Image.new("RGB", (1280, 800), BG)
    d = ImageDraw.Draw(img)
    d.ellipse([900, -260, 1500, 300], fill=(46, 16, 64))
    d.ellipse([-260, 560, 320, 1040], fill=(32, 14, 58))
    d.ellipse([36, 30, 92, 86], fill=(162, 28, 175), outline=ACCENT, width=2)
    d.text((108, 32), "Mega-Constellations Lab", font=font(34, True), fill=LIGHT)
    d.text((108, 74), "Plan a satellite shell and read its footprint on the sky",
           font=font(17), fill=MUTED)
    for i, code in enumerate(("EN", "PT", "ES")):
        x = 1080 + i * 62
        fill = ACCENT if i == 0 else CARD
        d.rounded_rectangle([x, 36, x + 52, 70], 17, fill=fill, outline=LINE)
        d.text((x + 26, 53), code, font=font(15, True),
               fill=(42, 6, 51) if i == 0 else LIGHT, anchor="mm")
    # controls card
    d.rounded_rectangle([36, 120, 436, 540], 22, fill=CARD, outline=LINE)
    slider(d, 62, 146, 348, "Orbital planes", str(planes), planes / 72)
    slider(d, 62, 226, 348, "Satellites per plane", str(sats), sats / 60)
    slider(d, 62, 306, 348, "Altitude (km)", f"{alt:,}", (alt - 300) / 1700)
    slider(d, 62, 386, 348, "Inclination (deg)", "53", 53 / 98)
    slider(d, 62, 466, 348, "Minimum elevation (deg)", "25", 20 / 55)
    # web card
    d.rounded_rectangle([456, 120, 1244, 540], 22, fill=CARD, outline=LINE)
    draw_web(d, 850, 330, planes, sats, alt, phase=phase, scale=0.72)
    # stat cards (demo numbers)
    stats = [("528", "satellites in the shell"), ("95.5 min", "orbital period"),
             ("941 km", "footprint radius"), ("94.3%", "coverage estimate"),
             ("7.5 ms", "light round trip"), ("74.3/100", "sky impact score")]
    for i, (v, k) in enumerate(stats):
        stat_card(d, 36 + i * 206, 564, 192, v, k)
    d.text((36, 700), "Simplified educational estimates — not a substitute for professional orbital analysis.",
           font=font(16), fill=MUTED)
    d.text((36, 738), "ARA 1464 · 127.0.0.1:14640 · local and private", font=font(15), fill=MUTED)
    return img


def main():
    os.makedirs(ASSETS, exist_ok=True)
    frame().save(os.path.join(ASSETS, "print.png"))
    frames = []
    for i in range(24):
        planes = 24 + (i if i < 12 else 24 - i)  # 24 -> 36 -> 24
        img = frame(planes=planes, phase=i * 0.05).resize((854, 534), Image.LANCZOS)
        frames.append(img)
    frames[0].save(os.path.join(ASSETS, "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=110, loop=0)
    print("wrote assets/print.png and assets/demo.gif")


if __name__ == "__main__":
    main()
