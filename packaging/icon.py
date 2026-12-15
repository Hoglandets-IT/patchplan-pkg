"""Renders packaging/icon.svg to packaging/patchplan.ico and packaging/icon.png.

Run: python3 packaging/icon.py (needs: pip install cairosvg pillow).
Each ICO size is rasterized from the SVG directly so small sizes stay sharp.
"""
from io import BytesIO
from pathlib import Path

import cairosvg
from PIL import Image

HERE = Path(__file__).parent
SVG = (HERE / "icon.svg").read_bytes()


def render(px):
    png = cairosvg.svg2png(bytestring=SVG, output_width=px, output_height=px)
    return Image.open(BytesIO(png)).convert("RGBA")


if __name__ == "__main__":
    out = HERE / "patchplan.ico"
    sizes = [16, 24, 32, 48, 64, 128, 256]
    imgs = [render(p) for p in sizes]
    imgs[-1].save(out, sizes=[(p, p) for p in sizes], append_images=imgs[:-1])
    render(512).save(HERE / "icon.png")
    print("wrote", out, "and", HERE / "icon.png")
