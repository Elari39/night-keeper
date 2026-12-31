"""Rebuild the fifth arena offline from the tower and the original stone court."""
from math import cos, sin, pi
from pathlib import Path

from PIL import Image, ImageDraw, ImageFilter

ASSETS = Path(__file__).resolve().parents[2] / "assets"


def build_gate() -> Image.Image:
    # Keep the paving, foreground lamps and playable footprint exactly in place.
    stone = Image.open(ASSETS / "px/bg_stage4.png").convert("RGB")
    sky = Image.open(ASSETS / "ui/ui_bg_title.png").convert("RGB")
    if stone.size != (1536, 864) or sky.size != stone.size:
        raise ValueError("Expected two 1536x864 backgrounds")

    # A high horizon puts the rose window at the end of the causeway. Feather
    # the distant masonry through a bank of mist behind the playable floor.
    land = sky.crop((0, 187, 1536, 613))
    image = stone.copy()
    mask = Image.new("L", land.size, 0)
    pen = ImageDraw.Draw(mask)
    pen.polygon([(0, 0), (1536, 0), (1536, 304), (1320, 277), (1000, 254),
                 (768, 210), (526, 235), (256, 262), (0, 312)], fill=255)
    image.paste(land, (0, 0), mask.filter(ImageFilter.GaussianBlur(23)))
    # A cool flooded floor with a violet edge. Preserve fine contrast in the
    # stonework. Amber lanterns are reflected through short ripple highlights.
    px = image.load()
    for y in range(864):
        for x in range(1536):
            r, g, b = px[x, y]
            u, v = (x - 768) / 740, (y - 486) / 330
            edge = min(1, abs(u * u + v * v - .80) * 1.8)
            wave = sin(y * .28 + sin(.011 * x) * 3 + sin(.032 * x + y * .13))
            tide = max(0, min(1, (y - 175) / 150)) * (1 - edge)
            glint = tide * max(0, wave) ** 5 * (3 + 10 * sin(y * .09) ** 2)
            light = max(0, 1 - abs(x - 1055 - 19 * wave) / 90) ** 2
            light *= max(0, 1 - abs(y - 273) / 150) * (10 + 54 * max(0, wave) ** 4)
            px[x, y] = (
                min(255, round(r * .80 + 7 + light + glint * .22)),
                min(255, round(g * .87 + b * .09 + tide * 15 + light * .63 + glint)),
                min(255, round(b * 1.12 + 14 + tide * 22 + light * .46 + glint)),
            )

    # Inlaid arcs are deliberately broken. Closed circles denote live hazards.
    trim = Image.new("RGBA", image.size)
    pen = ImageDraw.Draw(trim)
    for i in range(12):
        a = i * pi / 6
        for rx, ry, opacity in [(568, 234, 116), (580, 239, 52), (547, 225, 66)]:
            pts = [(768 + rx * cos(a + j * pi / 180), 481 + ry * sin(a + j * pi / 180))
                   for j in range(3, 28)]
            pen.line(pts, fill=(122, 223, 238, opacity), width=2)
        x, y = 768 + 568 * cos(a), 481 + 234 * sin(a)
        pen.polygon([(x - 10, y), (x, y - 5), (x + 10, y), (x, y + 5)],
                    fill=(246, 206, 137, 192))
        pen.line([(x - 20, y), (x + 20, y)], fill=(250, 221, 166, 130), width=1)
    image.paste(trim, (0, 0), trim)
    return image


if __name__ == "__main__":
    build_gate().save(ASSETS / "px/bg_stage5.png", optimize=True)
