"""Post-process raw img-gen outputs into final game art.

Reads design/art/raw/* and writes design/art/legacy/* plus inspection
sheets under design/art/preview/art_*.png.
No network access and no new image-generation requests.
"""
from __future__ import annotations

from pathlib import Path

from PIL import Image, ImageDraw, ImageFilter

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent.parent
RAW = HERE / "raw"
OUT = HERE / "legacy"
PREVIEW = HERE / "preview"

BG_SIZE = (1536, 864)

# Raw art from the provider is 1254x1254 (1K square).  Two stages use a
# top-crop window of 1254x705; stage 3 relocates its own eclipsed-moon patch
# slightly downward before cropping so both eclipse and arena survive 16:9.
BG1_CROP = (0, 300, 1254, 1005)
BG2_CROP = (0, 275, 1254, 980)
BG3_CROP = (0, 260, 1254, 965)

# Stage 3 eclipse relocation (copy-move of the moon's own painted sky patch).
BG3_PATCH_SRC = (652, 133)
BG3_PATCH_DST = (642, 382)
BG3_PATCH_RADIUS = 112
BG3_PATCH_INSET = 12
BG3_PATCH_FEATHER = 10

PORTRAITS = {
    "keeper": (256, 6),
    "mistling": (256, 6),
    "barbmoth": (256, 6),
    "stoneback": (256, 6),
    "gloommaw": (384, 8),
}
ALPHA_TRIM_THRESHOLD = 8
ALPHA_TRIM_PAD = 2


def make_backgrounds() -> None:
    for name, box in (
        ("bg_stage1", BG1_CROP),
        ("bg_stage2", BG2_CROP),
    ):
        im = Image.open(RAW / f"{name}_raw.png").convert("RGB")
        crop = im.crop(box).resize(BG_SIZE, Image.Resampling.LANCZOS)
        crop.save(OUT / f"{name}.png", optimize=True)
        print(f"{name}: {im.size} -> crop {box} -> {crop.size} {crop.mode}")

    im = Image.open(RAW / "bg_stage3_raw.png").convert("RGBA")
    r = BG3_PATCH_RADIUS
    src_cx, src_cy = BG3_PATCH_SRC
    dst_x = BG3_PATCH_DST[0] - r
    dst_y = BG3_PATCH_DST[1] - r
    patch = im.crop((src_cx - r, src_cy - r, src_cx + r, src_cy + r))
    mask = Image.new("L", (2 * r, 2 * r), 0)
    md = ImageDraw.Draw(mask)
    inset = BG3_PATCH_INSET
    md.ellipse((inset, inset, 2 * r - inset - 1, 2 * r - inset - 1), fill=255)
    mask = mask.filter(ImageFilter.GaussianBlur(BG3_PATCH_FEATHER))
    patch.putalpha(mask)
    im.alpha_composite(patch, (dst_x, dst_y))
    crop = im.convert("RGB").crop(BG3_CROP).resize(BG_SIZE, Image.Resampling.LANCZOS)
    crop.save(OUT / "bg_stage3.png", optimize=True)
    print(f"bg_stage3: 1254x1254 -> eclipse relocated -> crop {BG3_CROP} -> {crop.size} {crop.mode}")


def make_portraits() -> None:
    for name, (size, pad) in PORTRAITS.items():
        raw = Image.open(RAW / f"{name}_raw.png").convert("RGBA")
        alpha = raw.getchannel("A")
        trim_mask = alpha.point(lambda v: 255 if v >= ALPHA_TRIM_THRESHOLD else 0)
        bbox = trim_mask.getbbox()
        if bbox is None:
            raise RuntimeError(f"{name}: empty alpha channel")
        x0, y0, x1, y1 = bbox
        x0 = max(0, x0 - ALPHA_TRIM_PAD)
        y0 = max(0, y0 - ALPHA_TRIM_PAD)
        x1 = min(raw.width, x1 + ALPHA_TRIM_PAD)
        y1 = min(raw.height, y1 + ALPHA_TRIM_PAD)
        content = raw.crop((x0, y0, x1, y1))
        avail = size - 2 * pad
        scale = min(avail / content.width, avail / content.height)
        nw = max(1, round(content.width * scale))
        nh = max(1, round(content.height * scale))
        # "RGBa" is Pillow's premultiplied representation; resizing it avoids
        # dark/white fringes from unrelated RGB values under transparent pixels.
        resized = content.convert("RGBa").resize((nw, nh), Image.Resampling.LANCZOS).convert("RGBA")
        canvas = Image.new("RGBA", (size, size), (0, 0, 0, 0))
        ox = (size - nw) // 2
        oy = (size - nh) // 2
        canvas.paste(resized, (ox, oy))
        canvas.save(OUT / f"{name}.png", optimize=True)
        print(
            f"{name}: raw {raw.size} -> trim bbox {(x0, y0, x1, y1)} "
            f"({content.width}x{content.height}) -> {nw}x{nh} at ({ox},{oy}) on {canvas.size} {canvas.mode}"
        )


def draw_checker(size: tuple[int, int], cell: int = 16, dark: bool = False) -> Image.Image:
    c1, c2 = ((26, 42, 58), (38, 62, 82)) if dark else ((44, 68, 86), (59, 88, 108))
    im = Image.new("RGBA", size, c1 + (255,))
    d = ImageDraw.Draw(im)
    for y in range(0, size[1], cell):
        for x in range(0, size[0], cell):
            if ((x // cell) + (y // cell)) % 2 == 0:
                d.rectangle((x, y, x + cell - 1, y + cell - 1), fill=c2 + (255,))
    return im


def make_previews() -> None:
    # 1) 8-art contact sheet (no text; top: three stages, bottom: five portraits).
    W, H = 1920, 880
    sheet = Image.new("RGB", (W, H), (10, 18, 28))
    margin, gap = 48, 24
    bg_w = (W - 2 * margin - 2 * gap) // 3
    bg_h = round(bg_w * 9 / 16)
    top_y = 48
    for i, name in enumerate(("bg_stage1", "bg_stage2", "bg_stage3")):
        im = Image.open(OUT / f"{name}.png").convert("RGB").resize((bg_w, bg_h), Image.Resampling.LANCZOS)
        x = margin + i * (bg_w + gap)
        sheet.paste(im, (x, top_y))
        ImageDraw.Draw(sheet).rectangle((x - 1, top_y - 1, x + bg_w, top_y + bg_h), outline=(58, 92, 108), width=1)

    bottom_y = top_y + bg_h + 28
    portrait_h = H - bottom_y - 40
    col_gap = 22
    col_w = (W - 2 * margin - 4 * col_gap) // 5
    for i, name in enumerate(("keeper", "mistling", "barbmoth", "stoneback", "gloommaw")):
        x = margin + i * (col_w + col_gap)
        panel = draw_checker((col_w, portrait_h), cell=18, dark=True)
        im = Image.open(OUT / f"{name}.png").convert("RGBA")
        inner = min(col_w - 36, portrait_h - 36)
        thumb = im.convert("RGBa").resize((inner, inner), Image.Resampling.LANCZOS).convert("RGBA")
        panel.alpha_composite(thumb, ((col_w - inner) // 2, (portrait_h - inner) // 2))
        sheet.paste(panel.convert("RGB"), (x, bottom_y))
        ImageDraw.Draw(sheet).rectangle((x - 1, bottom_y - 1, x + col_w, bottom_y + portrait_h), outline=(58, 92, 108), width=1)
    sheet.save(PREVIEW / "art_contact_sheet.png", optimize=True)

    # 2) Checkerboard proof sheet for final transparent art (alpha actually composited).
    panel = 440
    for name in PORTRAITS:
        im = Image.open(OUT / f"{name}.png").convert("RGBA")
        p = draw_checker((panel, panel), cell=20, dark=True)
        inner = panel - 28
        thumb = im.convert("RGBa").resize((inner, inner), Image.Resampling.LANCZOS).convert("RGBA")
        p.alpha_composite(thumb, ((panel - inner) // 2, (panel - inner) // 2))
        p.convert("RGB").save(PREVIEW / f"art_{name}_checker.png", optimize=True)

    # 3) Readability strip: each final portrait on dark and on a stage crop at 64px and 96px.
    sizes = (64, 96)
    cell_w, cell_h = 220, 150
    strip = Image.new("RGB", (cell_w * 2 * len(PORTRAITS), cell_h * 2), (12, 20, 30))
    stage = Image.open(OUT / "bg_stage2.png").convert("RGB")
    for row, (size, bg_mode) in enumerate(((64, "dark"), (96, "stage"), (64, "stage"), (96, "dark"))):
        for col, name in enumerate(PORTRAITS):
            x0 = col * cell_w * 2 + row % 2 * cell_w
            y0 = row * cell_h
            if bg_mode == "stage":
                tile = stage.crop((600 + col * 40, 300, 600 + col * 40 + cell_w, 300 + cell_h))
            else:
                tile = Image.new("RGB", (cell_w, cell_h), (18, 30, 44))
            im = Image.open(OUT / f"{name}.png").convert("RGBA")
            im = im.convert("RGBa").resize((size, size), Image.Resampling.LANCZOS).convert("RGBA")
            rgba = tile.convert("RGBA")
            rgba.alpha_composite(im, ((cell_w - size) // 2, (cell_h - size) // 2))
            strip.paste(rgba.convert("RGB"), (x0, y0))
    strip.save(PREVIEW / "art_small_sizes.png", optimize=True)


if __name__ == "__main__":
    OUT.mkdir(parents=True, exist_ok=True)
    PREVIEW.mkdir(parents=True, exist_ok=True)
    make_backgrounds()
    make_portraits()
    make_previews()
    print("done")
