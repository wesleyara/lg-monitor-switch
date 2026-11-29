#!/usr/bin/env python3
"""Gera assets/icon.png (256px) e assets/icon.ico. Requer Pillow.

Uso: python3 scripts/make_icons.py
"""
from pathlib import Path

from PIL import Image, ImageDraw

S = 256
ASSETS = Path(__file__).resolve().parent.parent / "assets"


def draw() -> Image.Image:
    img = Image.new("RGBA", (S, S), (0, 0, 0, 0))
    d = ImageDraw.Draw(img)
    # Monitor ultrawide
    d.rounded_rectangle((12, 40, 244, 170), radius=18, fill=(40, 44, 52, 255))
    d.rounded_rectangle((26, 54, 230, 156), radius=8, fill=(64, 156, 255, 255))
    # Pé
    d.rectangle((116, 170, 140, 200), fill=(40, 44, 52, 255))
    d.rounded_rectangle((76, 196, 180, 214), radius=8, fill=(40, 44, 52, 255))
    # Setas de troca
    w = (255, 255, 255, 255)
    d.line((66, 88, 170, 88), fill=w, width=12)
    d.polygon([(166, 70), (198, 88), (166, 106)], fill=w)
    d.line((86, 124, 190, 124), fill=w, width=12)
    d.polygon([(90, 106), (58, 124), (90, 142)], fill=w)
    return img


def main() -> None:
    ASSETS.mkdir(exist_ok=True)
    img = draw()
    img.save(ASSETS / "icon.png")
    img.save(ASSETS / "icon.ico", sizes=[(16, 16), (24, 24), (32, 32), (48, 48), (64, 64), (256, 256)])


if __name__ == "__main__":
    main()
