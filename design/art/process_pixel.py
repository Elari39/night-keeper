#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""Process raw enemy/hero pixel-style art into runtime sprites under assets/px.

Uses premultiplied alpha ("RGBa") LANCZOS resampling so semi-transparent edges
never pick up black or white fringes, trims to content with a >=6% safety margin,
and cleans nearly-invisible resampling fuzz.

Usage:
    python design/art/process_pixel.py                      # default set + legacy copies
    python design/art/process_pixel.py --only bellpriest,candlepuppet
    python design/art/process_pixel.py --only bellpriest --dry-run
"""
from __future__ import annotations

import argparse
import math
from pathlib import Path

from PIL import Image

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent.parent

# Source name -> (output filename stem, output square size)
SPRITE_SPECS = [
    ("hero_xingli", "hero_xingli", 256),
    ("hero_feiyue", "hero_feiyue", 256),
    ("hero_bailu", "hero_bailu", 256),
    ("hero_qingzhi", "hero_qingzhi", 256),
    ("enemy_crow", "nightcrow", 256),
    ("enemy_imp", "lanternimp", 256),
    ("enemy_warden", "shieldwarden", 256),
    ("enemy_paper", "papereffigy", 256),
    ("bellpriest", "bellpriest", 256),
    ("candlepuppet", "candlepuppet", 256),
    ("xuanming", "xuanming", 384),
]

LEGACY_COPY = {
    "mistling.png": "mistling.png", "barbmoth.png": "barbmoth.png",
    "stoneback.png": "stoneback.png", "gloommaw.png": "gloommaw.png",
    "bg_stage1.png": "bg_stage1.png", "bg_stage2.png": "bg_stage2.png",
    "bg_stage3.png": "bg_stage3.png",
}


def process_sprite(src: Path, out_size: int = 256) -> Image.Image:
    """Premultiplied-alpha resize onto a square canvas with >=6% safety margin."""
    im = Image.open(src).convert("RGBA")
    # Clear invisible alpha fuzz before bbox and premultiplication.
    a = im.getchannel("A").point(lambda v: 0 if v < 18 else v)
    im.putalpha(a)
    bbox = a.getbbox()
    if bbox:
        im = im.crop(bbox)
    side = max(im.size)
    pad = max(1, int(math.ceil(side * 0.06)))
    square = side + pad * 2
    canvas = Image.new("RGBA", (square, square), (0, 0, 0, 0))
    canvas.alpha_composite(im, ((square - im.width) // 2, (square - im.height) // 2))

    # Resample in premultiplied RGBa space to avoid dark/light edge halos.
    pre = canvas.convert("RGBa").resize((out_size, out_size), Image.Resampling.LANCZOS)
    out_im = pre.convert("RGBA")
    alpha = out_im.getchannel("A").point(lambda v: 0 if v < 12 else (255 if v > 242 else v))
    out_im.putalpha(alpha)
    return out_im


def xingli_sprite(portrait: Image.Image, size: int) -> Image.Image:
    """Keep the moon and lantern crisp at battle size, without dithering the alpha."""
    if portrait.getchannel("A").getextrema() != (0, 255):
        raise ValueError("Xingli needs a transparent background and an opaque silhouette")
    grid = size // 2
    small = portrait.convert("RGBa").resize((grid, grid), Image.Resampling.LANCZOS).convert("RGBA")
    mask = small.getchannel("A").point(lambda v: 255 if v >= 110 else 0)
    rgb = small.convert("RGB")
    # Ignore transparent edge colors so they cannot take up palette entries.
    rgb.paste((24, 16, 28), mask=mask.point(lambda a: 255 - a))
    indexed = rgb.quantize(colors=64, method=Image.Quantize.MEDIANCUT, dither=Image.Dither.NONE)
    sprite = indexed.convert("RGB")
    sprite.putalpha(mask)
    return sprite.resize((size, size), Image.Resampling.NEAREST)


def make_review_sheet(images: list[tuple[str, Image.Image]], out_path: Path) -> None:
    """Contact sheet with dark + light halves to expose alpha fringes, plus 48px thumbnails."""
    cell_w, cell_h = 340, 360
    sheet = Image.new("RGBA", (max(1, len(images)) * cell_w, cell_h), (255, 255, 255, 255))
    for i, (label, im) in enumerate(images):
        x0 = i * cell_w
        dark = Image.new("RGBA", (cell_w // 2, cell_h), (16, 22, 40, 255))
        light = Image.new("RGBA", (cell_w - cell_w // 2, cell_h), (140, 145, 156, 255))
        sheet.alpha_composite(dark, (x0, 0))
        sheet.alpha_composite(light, (x0 + cell_w // 2, 0))
        side = min(256, cell_h - 90)
        disp = im.resize((side, side), Image.Resampling.NEAREST)
        thumb = im.resize((48, 48), Image.Resampling.BILINEAR)
        sheet.alpha_composite(disp, (x0 + (cell_w - side) // 2, 12))
        sheet.alpha_composite(thumb, (x0 + cell_w // 2 - 24, 290))
    sheet.convert("RGB").save(out_path, optimize=True)


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--only", default="", help="comma-separated source names (e.g. bellpriest,candlepuppet); skips legacy copies")
    ap.add_argument("--dry-run", action="store_true", help="report what would be written without writing anything")
    ap.add_argument("--no-legacy", action="store_true", help="skip copying legacy/*.png into assets/px")
    ap.add_argument("--raw-dir", default="", help=f"override raw source directory (default: {HERE / 'pixel_raw'})")
    ap.add_argument("--out-dir", default="", help=f"override sprite output directory (default: {ROOT / 'assets' / 'px'})")
    args = ap.parse_args()

    raw_dir = Path(args.raw_dir).resolve() if args.raw_dir else (HERE / "pixel_raw")
    out_dir = Path(args.out_dir).resolve() if args.out_dir else (ROOT / "assets" / "px")
    preview_dir = HERE / "preview"
    # Raw fallback locations for content generated by gen_content_art.py into design/art/raw/.
    raw_fallbacks = {
        "xuanming": HERE / "raw" / "xuanming_raw.png",
    }

    only = {s.strip() for s in args.only.split(",") if s.strip()} if args.only else None
    known = {s for (s, _, _) in SPRITE_SPECS} | {d for (_, d, _) in SPRITE_SPECS}
    if only is not None:
        unknown = only - known
        if unknown:
            raise SystemExit(f"Unknown --only sprite names: {sorted(unknown)}")

    selected = [(src, dst, sz) for (src, dst, sz) in SPRITE_SPECS if only is None or src in only or dst in only]
    review_imgs: list[tuple[str, Image.Image]] = []
    for src_name, dst_name, size in selected:
        src = raw_dir / f"{src_name}.png"
        if not src.exists() and src_name in raw_fallbacks and not args.raw_dir:
            alt = raw_fallbacks[src_name]
            if alt.exists():
                src = alt
        if not src.exists():
            if args.dry_run:
                print(f"[dry-run] would need raw source: {src.name} -> {dst_name}.png (not present yet)")
                continue
            raise SystemExit(f"Missing raw sprite source: {src}")
        if src_name == "hero_xingli":
            portrait = process_sprite(src, 640)
            im = xingli_sprite(portrait, size)
            if not args.dry_run:
                # An explicit output override must never write to the game's assets.
                ui_dir = out_dir if args.out_dir else ROOT / "assets" / "ui"
                ui_dir.mkdir(parents=True, exist_ok=True)
                portrait.save(ui_dir / "ui_xingli.png", optimize=True)
        else:
            im = process_sprite(src, size)
        dst = out_dir / f"{dst_name}.png"
        print(f"{dst_name}.png <- {src_name}.png ({im.size}, premultiplied LANCZOS)")
        if not args.dry_run:
            out_dir.mkdir(parents=True, exist_ok=True)
            im.save(dst, optimize=True)
            review_imgs.append((dst_name, im))

    if not args.dry_run:
        if only is None and not args.no_legacy:
            for src_name, dst_name in LEGACY_COPY.items():
                im = Image.open(HERE / "legacy" / src_name)
                im.save(out_dir / dst_name, optimize=True)
                print(dst_name, im.size, im.mode)
            old_names = ["hero_xingli", "hero_feiyue", "hero_bailu", "hero_qingzhi",
                         "nightcrow", "lanternimp", "shieldwarden", "papereffigy"]
            sheet = Image.new("RGBA", (4 * 280, 2 * 280), (14, 19, 38, 255))
            for i, name in enumerate(old_names):
                im = Image.open(out_dir / f"{name}.png").resize((256, 256), Image.Resampling.NEAREST)
                sheet.alpha_composite(im, ((i % 4) * 280 + 12, (i // 4) * 280 + 12))
            preview_dir.mkdir(parents=True, exist_ok=True)
            sheet.save(preview_dir / "preview_sprites.png", optimize=True)
        if only is not None and review_imgs:
            preview_dir.mkdir(parents=True, exist_ok=True)
            make_review_sheet(review_imgs, preview_dir / "process_only_sheet.png")
            print("review sheet -> design/art/preview/process_only_sheet.png")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
