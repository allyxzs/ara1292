#!/usr/bin/env python3
"""Generate assets/print.png and assets/demo.gif (PIL only, offline).

Mirrors the dark petrol-blue dashboard: KPI strip with big numbers,
conversion funnel and goal bars per metric.
"""
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

ROOT = Path(__file__).resolve().parent.parent
ASSETS = ROOT / "assets"
W, H = 1280, 800
BG = (3, 32, 43)
CARD = (8, 52, 66)
TEAL = (45, 212, 191)
CYAN = (14, 165, 183)
TEXT = (230, 255, 251)
MUTED = (159, 216, 220)
YELLOW = (250, 204, 21)

METRICS = [
    ("Reach", 18400, 25000, 73.60),
    ("Profile visits", 3200, 5000, 64.00),
    ("Clicks", 1450, 2000, 72.50),
    ("Calls", 210, 300, 70.00),
    ("Directions", 640, 900, 71.11),
    ("Conversions", 128, 200, 64.00),
]
RATES = ["17.39%", "45.31%", "14.48%", "304.76%", "20.00%"]
KPIS = [("OVERALL SCORE", "69.20"), ("REACH", "18,400"),
        ("PROFILE VISITS", "3,200"), ("CONVERSIONS", "128")]


def font(size, bold=True):
    names = ["DejaVuSans-Bold.ttf" if bold else "DejaVuSans.ttf"]
    for base in ("/usr/share/fonts/truetype/dejavu/", "/usr/share/fonts/"):
        for name in names:
            try:
                return ImageFont.truetype(base + name, size)
            except OSError:
                pass
    return ImageFont.load_default()


def frame(progress=1.0):
    img = Image.new("RGB", (W, H), BG)
    d = ImageDraw.Draw(img)
    d.ellipse([-220, -260, 520, 240], fill=(11, 74, 90))
    d.ellipse([880, 560, 1460, 1020], fill=(6, 48, 62))
    d.rounded_rectangle([48, 36, 238, 82], 23, outline=TEAL, width=2)
    d.text((76, 47), "ARA 1292", font=font(24), fill=TEXT)
    for i, lang in enumerate(("EN", "PT", "ES")):
        x = 1010 + i * 74
        if i == 0:
            d.rounded_rectangle([x, 36, x + 64, 82], 23, fill=TEAL)
            d.text((x + 16, 47), lang, font=font(22), fill=BG)
        else:
            d.text((x + 16, 47), lang, font=font(22), fill=MUTED)
    d.text((48, 104), "Local Marketing Panel", font=font(52), fill=TEXT)
    d.text((48, 170), "Padaria Horizonte (fictional) · 2026-12 · elapsed 55%",
           font=font(24, False), fill=MUTED)
    # KPI strip
    for i, (label, value) in enumerate(KPIS):
        x = 48 + i * 302
        d.rounded_rectangle([x, 216, x + 282, 336], 24, fill=CARD, outline=TEAL, width=1)
        d.text((x + 22, 234), label, font=font(17), fill=MUTED)
        shown = value
        if progress < 1.0:
            try:
                num = float(value.replace(",", ""))
                shown = f"{num * progress:,.0f}" if "," in value or num > 200 else f"{num * progress:.2f}"
            except ValueError:
                pass
        d.text((x + 22, 262), shown, font=font(50), fill=TEAL)
    # Funnel (left)
    d.rounded_rectangle([48, 362, 520, 756], 26, fill=(6, 42, 54), outline=(20, 90, 100))
    d.text((76, 382), "Conversion funnel", font=font(27), fill=TEXT)
    maxv = METRICS[0][1]
    y = 428
    for i, (name, value, _goal, _att) in enumerate(METRICS):
        if i:
            d.text((252, y - 4), "v " + RATES[i - 1], font=font(17), fill=TEAL)
            y += 22
        w = int((180 + 250 * (value / maxv) ** 0.5) * (0.35 + 0.65 * progress))
        x = 284 - w // 2
        d.rounded_rectangle([x, y, x + w, y + 36], 14, fill=TEAL if i % 2 == 0 else CYAN)
        label = f"{name} · {value:,}"
        tw = d.textlength(label, font=font(19))
        d.text((284 - tw / 2, y + 7), label, font=font(19), fill=BG)
        y += 40
    # Goal bars (right)
    d.rounded_rectangle([544, 362, 1232, 756], 26, fill=(6, 42, 54), outline=(20, 90, 100))
    d.text((572, 382), "Goals by metric", font=font(27), fill=TEXT)
    y = 432
    for name, value, goal, att in METRICS:
        d.text((572, y), name, font=font(21), fill=TEXT)
        tag = f"{att:.2f}% of goal"
        d.text((1204 - d.textlength(tag, font=font(20)), y), tag, font=font(20), fill=TEAL)
        d.rounded_rectangle([572, y + 30, 1204, y + 48], 9, fill=(10, 52, 66))
        fill_w = int(632 * min(att, 100) / 100 * progress)
        if fill_w > 18:
            d.rounded_rectangle([572, y + 30, 572 + fill_w, y + 48], 9, fill=TEAL)
        pace_x = 572 + int(632 * 0.55)
        d.line([pace_x, y + 25, pace_x, y + 53], fill=(240, 253, 250), width=3)
        y += 54
    return img


def main():
    ASSETS.mkdir(exist_ok=True)
    frame(1.0).save(ASSETS / "print.png")
    frames = [frame(0.12 + 0.88 * i / 11) for i in range(12)]
    frames += [frame(1.0)] * 4
    frames[0].save(ASSETS / "demo.gif", save_all=True, append_images=frames[1:],
                   duration=140, loop=0)
    print("wrote", ASSETS / "print.png", "and", ASSETS / "demo.gif")


if __name__ == "__main__":
    main()
