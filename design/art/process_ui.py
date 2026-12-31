#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""Post-process generated UI raw images into runtime-ready embedded assets.

Reads:  design/art/ui_raw/<name>_raw.png
Writes: assets/ui/*.png and design/art/preview/ui_preview_sheet.png

Run with `py -3` (uses Pillow).
"""
from __future__ import annotations

import argparse
import math
import statistics
from collections import deque
from pathlib import Path

from PIL import Image, ImageDraw, ImageFilter

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent.parent
RAW_DIR = HERE / "ui_raw"
OUT_DIR = ROOT / "assets" / "ui"
PANEL_INK = (28, 21, 34)


def cover_crop(im: Image.Image, tw: int, th: int, anchor_y: float = 0.5) -> Image.Image:
    w, h = im.size
    scale = max(tw / w, th / h)
    nw, nh = max(tw, round(w * scale)), max(th, round(h * scale))
    if im.mode == "RGBA":
        resized = im.convert("RGBa").resize((nw, nh), Image.Resampling.LANCZOS).convert("RGBA")
    else:
        resized = im.convert("RGB").resize((nw, nh), Image.Resampling.LANCZOS)
    x0 = (nw - tw) // 2
    max_y0 = nh - th
    y0 = int(round(max_y0 * max(0.0, min(1.0, anchor_y))))
    return resized.crop((x0, y0, x0 + tw, y0 + th))


def edge_flood_alpha(im: Image.Image, threshold: float = 44.0) -> Image.Image:
    """Fallback background removal: flood-fill background-like pixels from edges."""
    rgba = im.convert("RGBA")
    w, h = rgba.size
    # Downsample slightly for fast BFS mask estimation, then refine on full alpha.
    small_max = 512
    scale = min(1.0, small_max / max(w, h))
    sw, sh = max(1, int(w * scale)), max(1, int(h * scale))
    small = rgba.resize((sw, sh), Image.Resampling.BILINEAR)
    px = small.load()

    border_colors = []
    for x in range(0, sw, max(1, sw // 40)):
        border_colors.append(px[x, 0][:3])
        border_colors.append(px[x, sh - 1][:3])
    for y in range(0, sh, max(1, sh // 40)):
        border_colors.append(px[0, y][:3])
        border_colors.append(px[sw - 1, y][:3])
    bg = (
        statistics.median(c[0] for c in border_colors),
        statistics.median(c[1] for c in border_colors),
        statistics.median(c[2] for c in border_colors),
    )

    def dist2(c):
        return (c[0] - bg[0]) ** 2 + (c[1] - bg[1]) ** 2 + (c[2] - bg[2]) ** 2

    thr2 = threshold * threshold * (scale * 0.85 + 0.15)
    visited = bytearray(sw * sh)
    q = deque()
    for x in range(sw):
        for y in (0, sh - 1):
            if dist2(px[x, y][:3]) <= thr2:
                idx = y * sw + x
                if not visited[idx]:
                    visited[idx] = 1
                    q.append((x, y))
    for y in range(sh):
        for x in (0, sw - 1):
            if dist2(px[x, y][:3]) <= thr2:
                idx = y * sw + x
                if not visited[idx]:
                    visited[idx] = 1
                    q.append((x, y))

    while q:
        x, y = q.popleft()
        for nx, ny in ((x - 1, y), (x + 1, y), (x, y - 1), (x, y + 1)):
            if 0 <= nx < sw and 0 <= ny < sh:
                idx = ny * sw + nx
                if not visited[idx] and dist2(px[nx, ny][:3]) <= thr2:
                    visited[idx] = 1
                    q.append((nx, ny))

    mask_small = Image.new("L", (sw, sh), 255)
    mpx = mask_small.load()
    removed = 0
    for y in range(sh):
        for x in range(sw):
            if visited[y * sw + x]:
                mpx[x, y] = 0
                removed += 1
    print(f"  edge-flood removed {removed / (sw * sh) * 100:.1f}% background pixels (bg={tuple(round(v) for v in bg)})")
    mask = mask_small.resize((w, h), Image.Resampling.BICUBIC).filter(ImageFilter.GaussianBlur(0.9))

    out = rgba.copy()
    orig_a = out.getchannel("A")
    from PIL import ImageChops

    out.putalpha(ImageChops.multiply(orig_a, mask))
    return out


def process_title_bg() -> Path:
    im = Image.open(RAW_DIR / "ui_bg_title_raw.png").convert("RGB")
    # Leave the moon and the spires above the skyline visible in 16:9.
    out = cover_crop(im, 1536, 864, anchor_y=0.23)
    path = OUT_DIR / "ui_bg_title.png"
    out.save(path, format="PNG", optimize=True)
    print(f"ui_bg_title.png: {out.size}")
    return path


def process_crest() -> Path:
    im = Image.open(RAW_DIR / "ui_crest_lantern_raw.png")
    has_alpha = "A" in im.getbands() and im.getchannel("A").getextrema()[0] < 250
    print(f"ui_crest_lantern raw: {im.size} {im.mode}, has_alpha={has_alpha}")
    if has_alpha:
        rgba = im.convert("RGBA")
    else:
        rgba = edge_flood_alpha(im)

    # Clean faint alpha fringe noise.
    a = rgba.getchannel("A").point(lambda v: 0 if v < 16 else (255 if v > 242 else v))
    rgba.putalpha(a)
    bbox = a.point(lambda v: 255 if v >= 10 else 0).getbbox()
    if bbox is None:
        raise RuntimeError("ui_crest_lantern became fully transparent after cleanup!")
    pad = 4
    l = max(0, bbox[0] - pad)
    t = max(0, bbox[1] - pad)
    r = min(rgba.width, bbox[2] + pad)
    b = min(rgba.height, bbox[3] + pad)
    cropped = rgba.crop((l, t, r, b))

    cw, ch = cropped.size
    target = 228
    scale = target / max(cw, ch)
    nw, nh = max(1, round(cw * scale)), max(1, round(ch * scale))
    scaled = cropped.convert("RGBa").resize((nw, nh), Image.Resampling.LANCZOS).convert("RGBA")

    canvas = Image.new("RGBA", (256, 256), (0, 0, 0, 0))
    ox, oy = (256 - nw) // 2, (256 - nh) // 2
    canvas.alpha_composite(scaled, (ox, oy))
    fa = canvas.getchannel("A").point(lambda v: 0 if v < 10 else v)
    canvas.putalpha(fa)

    path = OUT_DIR / "ui_crest_lantern.png"
    canvas.save(path, format="PNG", optimize=True)
    print(f"ui_crest_lantern.png: {canvas.size}, alpha extrema={canvas.getchannel('A').getextrema()}")
    return path


def smoothstep(t: float) -> float:
    t = max(0.0, min(1.0, t))
    return t * t * (3.0 - 2.0 * t)


def process_dawn_banner() -> Path:
    im = Image.open(RAW_DIR / "ui_banner_dawn_raw.png").convert("RGB")
    out = cover_crop(im, 1200, 240, anchor_y=0.47)
    px = out.load()
    w, h = out.size
    blend_h = 44
    side_w = 60
    for y in range(h):
        by = smoothstep((y - (h - blend_h)) / blend_h) if y > h - blend_h else 0.0
        for x in range(w):
            sx = min(x / side_w, (w - 1 - x) / side_w, 1.0)
            edge_k = 0.12 * (1.0 - smoothstep(sx)) if sx < 1.0 else 0.0
            k = 1.0 - (1.0 - by) * (1.0 - edge_k)
            if k > 0.001:
                r, g, b = px[x, y]
                px[x, y] = (
                    int(round(r * (1 - k) + PANEL_INK[0] * k)),
                    int(round(g * (1 - k) + PANEL_INK[1] * k)),
                    int(round(b * (1 - k) + PANEL_INK[2] * k)),
                )
    path = OUT_DIR / "ui_banner_dawn.png"
    out.save(path, format="PNG", optimize=True)
    print(f"ui_banner_dawn.png: {out.size}")
    return path


def process_ribbon_banner() -> Path:
    im = Image.open(RAW_DIR / "ui_banner_ribbon_raw.png").convert("RGB")
    out = cover_crop(im, 1500, 300, anchor_y=0.64).convert("RGBA")
    # Rounded rectangle mask with large outer blur so the banner melts into ink-glass panels.
    mask = Image.new("L", (1500, 300), 0)
    d = ImageDraw.Draw(mask)
    d.rounded_rectangle((36, 24, 1500 - 36, 300 - 24), radius=42, fill=255)
    mask = mask.filter(ImageFilter.GaussianBlur(20))
    out.putalpha(mask)
    path = OUT_DIR / "ui_banner_ribbon.png"
    out.save(path, format="PNG", optimize=True)
    print(f"ui_banner_ribbon.png: {out.size}, alpha corners={[out.getpixel(p)[3] for p in [(0, 0), (750, 0), (0, 150)]]}")
    return path


def make_contact_sheet() -> Path:
    sheet = Image.new("RGB", (1680, 1380), (11, 17, 34))
    draw = ImageDraw.Draw(sheet)

    bg = Image.open(OUT_DIR / "ui_bg_title.png").convert("RGB").resize((800, 450), Image.Resampling.LANCZOS)
    sheet.paste(bg, (20, 20))
    draw.text((20, 478), "ui_bg_title.png (1536x864 -> preview 800x450)", fill=(230, 220, 195))

    dawn = Image.open(OUT_DIR / "ui_banner_dawn.png").convert("RGB").resize((800, 160), Image.Resampling.LANCZOS)
    # Paste on panel ink to verify seamless bottom blend
    sheet.paste(Image.new("RGB", (840, 210), PANEL_INK), (840, 20))
    sheet.paste(dawn, (860, 20))
    draw.text((860, 188), "ui_banner_dawn on panel ink #1C1522", fill=(230, 220, 195))

    rb = Image.open(OUT_DIR / "ui_banner_ribbon.png").convert("RGBA")
    rb_small = rb.resize((800, 160), Image.Resampling.LANCZOS)
    sheet.paste(Image.new("RGB", (840, 200), PANEL_INK), (840, 240))
    sheet.paste(rb_small, (860, 250), rb_small)
    draw.text((860, 420), "ui_banner_ribbon alpha-feathered on #1C1522", fill=(230, 220, 195))

    # Crest inspection on dark ink and light checkerboard at native sizes.
    crest = Image.open(OUT_DIR / "ui_crest_lantern.png").convert("RGBA")
    draw.text((20, 510), "ui_crest_lantern (256x256): large dark view + 72 / 48 / 32 px on dark & checker", fill=(230, 220, 195))

    c_big_bg = Image.new("RGBA", (300, 300), (13, 21, 42, 255))
    c_big = crest.resize((256, 256), Image.Resampling.LANCZOS)
    c_big_bg.alpha_composite(c_big, (22, 22))
    sheet.paste(c_big_bg.convert("RGB"), (20, 540))

    def checker(w, h):
        im = Image.new("RGBA", (w, h), (224, 224, 230, 255))
        d2 = ImageDraw.Draw(im)
        for yy in range(0, h, 10):
            for xx in range(0, w, 10):
                if ((xx // 10) + (yy // 10)) % 2 == 0:
                    d2.rectangle((xx, yy, xx + 9, yy + 9), fill=(178, 182, 194, 255))
        return im

    x_cursor = 360
    for sz in (72, 48, 32):
        dark_tile = Image.new("RGBA", (sz + 24, sz + 24), (13, 21, 42, 255))
        dark_tile.alpha_composite(crest.resize((sz, sz), Image.Resampling.LANCZOS), (12, 12))
        chk = checker(sz + 24, sz + 24)
        chk.alpha_composite(crest.resize((sz, sz), Image.Resampling.LANCZOS), (12, 12))
        sheet.paste(dark_tile.convert("RGB"), (x_cursor, 540))
        sheet.paste(chk.convert("RGB"), (x_cursor, 560 + sz + 16))
        draw.text((x_cursor, 530), f"{sz}px", fill=(230, 220, 195))
        x_cursor += sz + 48

    # Simulate title layout composition with bg + Xingli portrait + UI darkening to preview readability.
    sim = Image.open(OUT_DIR / "ui_bg_title.png").convert("RGB").resize((800, 450), Image.Resampling.LANCZOS)
    ov = Image.new("RGBA", (800, 450), (0, 0, 0, 0))
    od = ImageDraw.Draw(ov)
    for x in range(800):
        a = int(0.78 * 255 * max(0.0, 1.0 - x / 800))
        od.line((x, 0, x, 450), fill=(4, 8, 21, a))
    sim = Image.alpha_composite(sim.convert("RGBA"), ov)
    hero = Image.open(OUT_DIR.parent / "px" / "hero_xingli.png").convert("RGBA").resize((210, 210), Image.Resampling.LANCZOS)
    sim.alpha_composite(hero, (616 - 105, 212 - 105))
    sheet.paste(sim.convert("RGB"), (20, 900))
    draw.text((20, 1356), "Simulated title darkening + hero portrait placement", fill=(230, 220, 195))

    out_path = HERE / "preview" / "ui_preview_sheet.png"
    out_path.parent.mkdir(parents=True, exist_ok=True)
    sheet.save(out_path, format="PNG")
    return out_path


def main() -> int:
    tasks = {
        "ui_bg_title": process_title_bg,
        "ui_crest_lantern": process_crest,
        "ui_banner_dawn": process_dawn_banner,
        "ui_banner_ribbon": process_ribbon_banner,
    }
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--only", help="Comma-separated UI asset names. Skip the full preview sheet.")
    args = parser.parse_args()
    names = list(tasks) if args.only is None else list(dict.fromkeys(k.strip() for k in args.only.split(",")))
    if any(k not in tasks for k in names):
        parser.error("Expected one or more of " + ", ".join(tasks))
    OUT_DIR.mkdir(parents=True, exist_ok=True)
    for name in names:
        tasks[name]()
    if args.only is None:
        print("Contact sheet:", make_contact_sheet())
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
