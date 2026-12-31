#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""Process raw enemy art and Batch C smooth cel-shaded hero/weapon art.

Enemy sprites keep the legacy premultiplied LANCZOS `process_sprite` path.
Heroes and held weapons are ALL smooth cel-shaded (Q2 decision: no 64-color
quantization, no binary alpha mask, no NEAREST upscaling; premultiplied `RGBa`
LANCZOS with continuous anti-aliased alpha).

Safety rules:
  - Heroes are never rebuilt from legacy pixel_raw/hero_*.png by default.
  - `--batch-c` stages outputs under design/art/preview/batch_c/ by default so
    contact sheets can be inspected first. Pass `--write-assets` explicitly to
    write into assets/px and assets/ui (never combined with custom out dirs).
  - No hardcoded machine-specific paths; everything resolves from script paths.

Usage (from repo root, use `py -3` so Pillow is available):
    py -3 design/art/process_pixel.py --batch-c
    py -3 design/art/process_pixel.py --batch-c --only xingli,blade --out-dir build/batch_c_tmp
    py -3 design/art/process_pixel.py --batch-c --write-assets
    py -3 design/art/process_pixel.py --only bellpriest,candlepuppet   # legacy enemies only
"""
from __future__ import annotations

import argparse
import json
import math
from collections import deque
from pathlib import Path

from PIL import Image, ImageDraw

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent.parent

# Enemy-only legacy list: hero sprites moved to the smooth Batch C pipeline so a
# default enemy run can never overwrite smooth heroes with old pixel raws.
SPRITE_SPECS = [
    ("enemy_crow", "nightcrow", 256),
    ("enemy_imp", "lanternimp", 256),
    ("enemy_warden", "shieldwarden", 256),
    ("enemy_paper", "papereffigy", 256),
    ("bellpriest", "bellpriest", 256),
    ("candlepuppet", "candlepuppet", 256),
    ("xuanming", "xuanming", 384),
    ("tide_warden", "tide_warden", 384),
]

LEGACY_COPY = {
    "mistling.png": "mistling.png", "barbmoth.png": "barbmoth.png",
    "stoneback.png": "stoneback.png", "gloommaw.png": "gloommaw.png",
    "bg_stage1.png": "bg_stage1.png", "bg_stage2.png": "bg_stage2.png",
    "bg_stage3.png": "bg_stage3.png",
}

# Batch C slugs in heroKind / weaponKind order.
HERO_SLUGS = ["xingli", "feiyue", "bailu", "qingzhi"]
WEAPON_SLUGS = ["blade", "greatsword", "bow", "crossbow", "staff", "chakram"]

# Avatar square crop boxes in 640x640 master coordinates (top-left x, y, right x, y).
# Measured on final smooth portraits so face occupies ~55-62% of avatar height.
AVATAR_CROPS: dict[str, tuple[int, int, int, int]] = {
    "xingli": (290, 50, 512, 272),
    "feiyue": (300, 86, 524, 310),
    "bailu": (225, 72, 449, 296),
    "qingzhi": (262, 84, 502, 324),
}

# Per-weapon normalisation config for process_weapon():
#   grip: (gx, gy) palm/grip pixel in raw PNG (measured on raw; None = auto initial)
#   rot_deg: counter-clockwise rotation (deg) so weapon points +X (bow: limbs vertical, string left)
#   span_target: main-axis content span in pixels on the 256x256 output canvas
#   axis: "x" for horizontal weapons (reach along +X), "y" for bow (limb span along Y)
WEAPON_BATCH_C: dict[str, dict] = {
    "blade":      {"grip": (180, 614), "rot_deg": -3.3, "span_target": 128, "axis": "x", "center_grip": False},
    "greatsword": {"grip": (170, 605), "rot_deg": 0.0, "span_target": 132, "axis": "x", "center_grip": False},
    "bow":        {"grip": (1165, 1024), "rot_deg": 0.0, "span_target": 196, "axis": "y", "center_grip": False},
    "crossbow":   {"grip": (760, 1020), "rot_deg": 0.0, "span_target": 170, "axis": "x", "center_grip": False},
    "staff":      {"grip": (360, 618), "rot_deg": 0.0, "span_target": 156, "axis": "x", "center_grip": False},
    "chakram":    {"grip": (625, 620), "rot_deg": 0.0, "span_target": 156, "axis": "x", "center_grip": True},
}

# Battle display span (screen logical px on the 106px hero) for drawHeldWeapon:
# tip-to-tail span for horizontal weapons, total limb height for bow, diameter for chakram.
WEAPON_DISPLAY_SPAN = {
    "blade": 52.0,
    "greatsword": 68.0,
    "bow": 56.0,
    "crossbow": 48.0,
    "staff": 62.0,
    "chakram": 30.0,
}


def clean_alpha(im: Image.Image, min_a: int = 6) -> Image.Image:
    """Zero alpha below min_a and clear RGB where alpha==0 (no halos/dust)."""
    out = im.convert("RGBA")
    lut = [0 if v < min_a else v for v in range(256)]
    a = out.getchannel("A").point(lut)
    out.putalpha(a)
    clear = Image.new("RGBA", out.size, (0, 0, 0, 0))
    clear.alpha_composite(out)
    return clear


def premul_resize(im: Image.Image, size: tuple[int, int], min_a: int = 6) -> Image.Image:
    pre = im.convert("RGBa").resize(size, Image.Resampling.LANCZOS)
    return clean_alpha(pre.convert("RGBA"), min_a=min_a)


def drop_small_alpha_islands(im: Image.Image, min_alpha: int = 16, min_area: int = 48, keep_ratio: float = 0.0018) -> Image.Image:
    """Remove detached tiny alpha blobs (floating specks/dust) via 4-connected BFS."""
    rgba = im.convert("RGBA")
    w, h = rgba.size
    a = bytearray(rgba.getchannel("A").tobytes())
    tbl = bytes(0 if v < min_alpha else v for v in range(256))
    a = bytearray(bytes(a).translate(tbl))
    visited = bytearray(w * h)
    comps: list[tuple[int, list[int]]] = []
    max_area = 0
    for start in range(w * h):
        if a[start] == 0 or visited[start]:
            continue
        visited[start] = 1
        q = deque([start])
        idxs: list[int] = []
        while q:
            cur = q.popleft()
            idxs.append(cur)
            x = cur % w
            if x + 1 < w:
                nb = cur + 1
                if a[nb] and not visited[nb]:
                    visited[nb] = 1
                    q.append(nb)
            if x > 0:
                nb = cur - 1
                if a[nb] and not visited[nb]:
                    visited[nb] = 1
                    q.append(nb)
            if cur + w < w * h:
                nb = cur + w
                if a[nb] and not visited[nb]:
                    visited[nb] = 1
                    q.append(nb)
            if cur - w >= 0:
                nb = cur - w
                if a[nb] and not visited[nb]:
                    visited[nb] = 1
                    q.append(nb)
        area = len(idxs)
        if area > max_area:
            max_area = area
        # Cap stored index lists for big components after threshold check later.
        comps.append((area, idxs))
    limit = max(min_area, int(max_area * keep_ratio))
    cleared = 0
    for area, idxs in comps:
        if area < limit:
            for idx in idxs:
                a[idx] = 0
            cleared += 1
    out = rgba.copy()
    out.putalpha(Image.frombytes("L", (w, h), bytes(a)))
    return clean_alpha(out, min_a=min_alpha)


def process_sprite(src: Path, out_size: int = 256) -> Image.Image:
    """Premultiplied-alpha resize onto a square canvas with >=6% safety margin (enemies)."""
    im = Image.open(src).convert("RGBA")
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

    pre = canvas.convert("RGBa").resize((out_size, out_size), Image.Resampling.LANCZOS)
    out_im = pre.convert("RGBA")
    alpha = out_im.getchannel("A").point(lambda v: 0 if v < 12 else (255 if v > 242 else v))
    out_im.putalpha(alpha)
    return out_im


def measure_anchor_rows(im: Image.Image, alpha_thr: int = 150, min_px: int = 4) -> tuple[float, float]:
    """Return (footV = bottom edge of last solid foot row / H, headTop = first solid row / H)."""
    w, h = im.size
    a = im.getchannel("A").tobytes()
    solid_rows = []
    for y in range(h):
        row = a[y * w:(y + 1) * w]
        cnt = 0
        for v in row:
            if v >= alpha_thr:
                cnt += 1
                if cnt >= min_px:
                    solid_rows.append(y)
                    break
    if not solid_rows:
        return 0.92, 0.06
    return solid_rows[-1] + 1, solid_rows[0]


def build_smooth_portrait(src: Path, canvas_size: int = 640, foot_v: float = 0.92,
                          fill_h: float = 0.84, max_w_frac: float = 0.80) -> tuple[Image.Image, dict]:
    """Align smooth portrait onto square canvas with foot baseline at foot_v*H.

    Never stretches (uniform scale only); preserves continuous anti-aliased alpha.
    """
    im = Image.open(src).convert("RGBA")
    im = drop_small_alpha_islands(im, min_alpha=16, min_area=64, keep_ratio=0.0018)
    # Solid-content bbox (alpha>=48) ignores faint proxy matte haze while crop keeps
    # the full anti-aliased alpha fringe around it.
    solid = im.getchannel("A").point(lambda v: 255 if v >= 48 else 0)
    sb = solid.getbbox() or im.getchannel("A").getbbox()
    if not sb:
        raise ValueError(f"Empty alpha silhouette in {src}")
    bbox = (max(0, sb[0] - 3), max(0, sb[1] - 3), min(im.width, sb[2] + 3), min(im.height, sb[3] + 3))
    im = im.crop(bbox)
    cw, ch = im.size
    scale = min((canvas_size * fill_h) / ch, (canvas_size * max_w_frac) / cw)
    nw = max(1, round(cw * scale))
    nh = max(1, round(ch * scale))
    scaled = premul_resize(im, (nw, nh), min_a=5)
    canvas = Image.new("RGBA", (canvas_size, canvas_size), (0, 0, 0, 0))
    x0 = (canvas_size - nw) // 2
    y0 = int(round(canvas_size * foot_v)) - nh
    canvas.alpha_composite(scaled, (x0, y0))
    canvas = clean_alpha(canvas, min_a=4)
    foot_px, head_px = measure_anchor_rows(canvas)
    meta = {
        "canvas": canvas_size,
        "bbox": list(canvas.getchannel("A").getbbox() or (0, 0, 0, 0)),
        "footV": round(foot_px / canvas_size, 4),
        "headTop": round(head_px / canvas_size, 4),
    }
    return canvas, meta


def smooth_hero_tiers(portrait640: Image.Image, slug: str) -> dict[str, Image.Image]:
    """Derive 256 smooth battle sprite and 192 chest avatar from the 640 master."""
    sprite256 = premul_resize(portrait640, (256, 256), min_a=5)
    box = AVATAR_CROPS[slug]
    bw = box[2] - box[0]
    bh = box[3] - box[1]
    side = min(bw, bh)
    cx, cy = (box[0] + box[2]) // 2, (box[1] + box[3]) // 2
    half = side // 2
    crop = portrait640.crop((cx - half, cy - half, cx - half + side, cy - half + side))
    avatar192 = premul_resize(crop, (192, 192), min_a=5)
    return {f"ui_{slug}.png": portrait640, f"hero_{slug}.png": sprite256, f"avatar_{slug}.png": avatar192}


def process_weapon(src: Path, slug: str) -> tuple[Image.Image, dict]:
    """Normalize a weapon sprite to 256x256 with grip at (128,128) and blade/shot along +X.

    Bow uses axis='y' (limbs vertical +-Y, string on -X, shoot direction +X).
    Rotations run in premultiplied RGBa space so rotated edges never gain dark halos.
    """
    cfg = WEAPON_BATCH_C[slug]
    im = Image.open(src).convert("RGBA")
    im = drop_small_alpha_islands(im, min_alpha=16, min_area=48, keep_ratio=0.0018)
    im = clean_alpha(im, min_a=10)
    W0, H0 = im.size
    sb = im.getchannel("A").point(lambda v: 255 if v >= 40 else 0).getbbox()
    if not sb:
        raise ValueError(f"Empty weapon alpha in {src}")
    pad = 8
    cb = (max(0, sb[0] - pad), max(0, sb[1] - pad), min(W0, sb[2] + pad), min(H0, sb[3] + pad))
    im = im.crop(cb)
    W, H = im.size
    bbox = (cb[0], cb[1], cb[2], cb[3])
    grip = cfg["grip"]
    if grip is None:
        gx = (bbox[0] + bbox[2]) * 0.5
        gy = (bbox[1] + bbox[3]) * 0.5
        if cfg["axis"] == "x" and not cfg.get("center_grip"):
            gx = bbox[0] + (bbox[2] - bbox[0]) * 0.30
        # Convert crop-local coords back into full-image coords for uniform math below.
        gx, gy = gx - cb[0], gy - cb[1]
    else:
        gx, gy = float(grip[0]) - cb[0], float(grip[1]) - cb[1]

    # Square around grip so rotation pivot is exact center (no translation drift).
    half = int(math.ceil(max(abs(gx), W - gx, abs(gy), H - gy))) + 4
    S = half * 2
    sq = Image.new("RGBA", (S, S), (0, 0, 0, 0))
    sq.alpha_composite(im, (S // 2 - int(round(gx)), S // 2 - int(round(gy))))
    pre = sq.convert("RGBa").rotate(float(cfg["rot_deg"]), resample=Image.Resampling.BICUBIC)
    rot_im = clean_alpha(pre.convert("RGBA"), min_a=6)
    rb = rot_im.getchannel("A").getbbox()
    if not rb:
        raise ValueError(f"Empty rotated weapon {slug}")
    # Grip offset relative to square center maps to (cx - (cx - cx), ...) exactly:
    # place im so original grip lands at (cx0, cy0) integer pixel.
    gx_in_sq = S // 2
    gy_in_sq = S // 2
    cropped = rot_im.crop(rb)
    cw, ch = cropped.size
    span_target = float(cfg["span_target"])
    if cfg["axis"] == "y":
        scale = min(span_target / ch, 222.0 / cw)
    else:
        scale = min(span_target / cw, 222.0 / ch)
    nw, nh = max(1, round(cw * scale)), max(1, round(ch * scale))
    scaled = premul_resize(cropped, (nw, nh), min_a=5)
    gxr = (gx_in_sq - rb[0]) * scale
    gyr = (gy_in_sq - rb[1]) * scale
    out = Image.new("RGBA", (256, 256), (0, 0, 0, 0))
    ox = int(round(128 - gxr))
    oy = int(round(128 - gyr))
    out.alpha_composite(scaled, (ox, oy))
    out = clean_alpha(out, min_a=5)
    ob = out.getchannel("A").getbbox() or (0, 0, 0, 0)
    span_px = (ob[3] - ob[1]) if cfg["axis"] == "y" else (ob[2] - ob[0])
    meta = {
        "gripCanvas": [128, 128],
        "bbox256": list(ob),
        "spanPx": span_px,
        "tipForwardPx": (ob[2] - 128) if cfg["axis"] == "x" else 0,
        "tailBackPx": (128 - ob[0]) if cfg["axis"] == "x" else 0,
        "verticalHalfPx": max(128 - ob[1], ob[3] - 128),
        "displaySpan": WEAPON_DISPLAY_SPAN[slug],
        "drawBoxPx": round(WEAPON_DISPLAY_SPAN[slug] * 256.0 / max(1, span_px), 2),
        "rot_deg": cfg["rot_deg"],
        "srcGrip": list(grip) if grip is not None else None,
    }
    return out, meta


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
        disp = premul_resize(im, (side, side), min_a=1)
        thumb = premul_resize(im, (48, 48), min_a=1)
        sheet.alpha_composite(disp, (x0 + (cell_w - side) // 2, 12))
        sheet.alpha_composite(thumb, (x0 + cell_w // 2 - 24, 290))
    sheet.convert("RGB").save(out_path, optimize=True)


def make_batch_c_hero_sheet(heroes: dict[str, dict[str, Image.Image]], out_path: Path) -> None:
    """Review sheet: 640 portrait on dark+light halves, 188 setup size, 106 battle sprite, 48 thumb, 192 avatar.

    Also renders battle sprites on a light wooden floor swatch to check dark outlines.
    """
    slugs = [s for s in HERO_SLUGS if s in heroes]
    row_h = 760
    sheet = Image.new("RGBA", (max(1, len(slugs)) * 400, row_h), (20, 24, 36, 255))
    d = ImageDraw.Draw(sheet)
    for i, s in enumerate(slugs):
        tier = heroes[s]
        x0 = i * 400
        # Top band: dark vs light halves for 300px portrait preview.
        sheet.alpha_composite(Image.new("RGBA", (200, 340), (14, 19, 38, 255)), (x0, 0))
        sheet.alpha_composite(Image.new("RGBA", (200, 340), (150, 154, 164, 255)), (x0 + 200, 0))
        sheet.alpha_composite(premul_resize(tier[f"ui_{s}.png"], (320, 320), min_a=1), (x0 + 40, 10))
        # 188 setup frame preview on dark panel
        sheet.alpha_composite(Image.new("RGBA", (160, 200), (28, 21, 34, 255)), (x0 + 10, 350))
        sheet.alpha_composite(premul_resize(tier[f"ui_{s}.png"], (188, 188), min_a=1), (x0 - 4, 356))
        # 192 avatar on dark and light backgrounds (circle and square)
        sheet.alpha_composite(Image.new("RGBA", (80, 100), (28, 21, 34, 255)), (x0 + 210, 350))
        sheet.alpha_composite(premul_resize(tier[f"avatar_{s}.png"], (64, 64), min_a=1), (x0 + 218, 356))
        sheet.alpha_composite(Image.new("RGBA", (80, 100), (160, 164, 170, 255)), (x0 + 300, 350))
        sheet.alpha_composite(premul_resize(tier[f"avatar_{s}.png"], (64, 64), min_a=1), (x0 + 308, 356))
        # Battle 106px and 48px on stage-2 wood (#8A6A4E) and stage-5 dark stone (#202A3C)
        sheet.alpha_composite(Image.new("RGBA", (380, 190), (138, 106, 78, 255)), (x0 + 10, 550))
        sheet.alpha_composite(Image.new("RGBA", (190, 190), (32, 42, 60, 255)), (x0 + 190, 550))
        sheet.alpha_composite(premul_resize(tier[f"hero_{s}.png"], (106, 106), min_a=1), (x0 + 47, 585))
        sheet.alpha_composite(premul_resize(tier[f"hero_{s}.png"], (48, 48), min_a=1), (x0 + 145, 628))
        sheet.alpha_composite(premul_resize(tier[f"hero_{s}.png"], (106, 106), min_a=1), (x0 + 232, 585))
        sheet.alpha_composite(premul_resize(tier[f"hero_{s}.png"], (48, 48), min_a=1), (x0 + 332, 628))
        d.text((x0 + 12, 752 - 12), f"{s}: 106px / 48px on wood & dark stone", fill=(230, 230, 240, 255))
    out_path.parent.mkdir(parents=True, exist_ok=True)
    sheet.convert("RGB").save(out_path, optimize=True)


def make_batch_c_weapon_sheet(weapons: dict[str, Image.Image], out_path: Path) -> None:
    cell_w, cell_h = 280, 330
    sheet = Image.new("RGBA", (len(WEAPON_SLUGS) * cell_w, cell_h), (18, 22, 36, 255))
    d = ImageDraw.Draw(sheet)
    for i, s in enumerate(WEAPON_SLUGS):
        if s not in weapons:
            continue
        x0 = i * cell_w
        sheet.alpha_composite(Image.new("RGBA", (140, 280), (16, 22, 40, 255)), (x0, 0))
        sheet.alpha_composite(Image.new("RGBA", (140, 280), (148, 152, 162, 255)), (x0 + 140, 0))
        im = weapons[s]
        # Show 256 canvas scaled to 200px plus exact battle draw box thumbnail at bottom.
        prev = premul_resize(im, (200, 200), min_a=1)
        sheet.alpha_composite(prev, (x0 + 40, 8))
        # Grip crosshair on preview
        gx, gy = x0 + 40 + 100, 8 + 100
        d.line([(gx - 10, gy), (gx + 10, gy)], fill=(255, 80, 80, 255), width=1)
        d.line([(gx, gy - 10), (gx, gy + 10)], fill=(255, 80, 80, 255), width=1)
        # Simulated hand at (140, 200): draw weapon rotated +25 deg at its battle box size.
        bb = im.getchannel("A").getbbox()
        span_px = (bb[3] - bb[1]) if WEAPON_BATCH_C[s]["axis"] == "y" else (bb[2] - bb[0])
        draw_box = round(WEAPON_DISPLAY_SPAN[s] * 256.0 / max(1, span_px), 1)
        disp = int(round(draw_box))
        wprev = premul_resize(im, (disp, disp), min_a=1)
        wrot = wprev.rotate(-25, resample=Image.Resampling.BICUBIC, expand=True)
        sheet.alpha_composite(wrot, (x0 + 115 - wrot.width // 2, 240 - wrot.height // 2))
        d.ellipse((x0 + 115 - 4, 240 - 4, x0 + 115 + 4, 240 + 4), fill=(255, 220, 90, 255))
        d.text((x0 + 8, 290), f"{s} span_box={draw_box:.0f}px", fill=(240, 230, 200, 255))
    out_path.parent.mkdir(parents=True, exist_ok=True)
    sheet.convert("RGB").save(out_path, optimize=True)


def run_batch_c(args: argparse.Namespace) -> int:
    if args.write_assets and (args.out_dir or args.ui_out_dir):
        raise SystemExit("--write-assets cannot be combined with --out-dir / --ui-out-dir overrides")

    raw_dir = Path(args.raw_dir).resolve() if args.raw_dir else (HERE / "pixel_raw")
    hero_raw_dir = Path(args.hero_raw_dir).resolve() if args.hero_raw_dir else (HERE / "smooth_raw" if not args.raw_dir else raw_dir)
    if args.write_assets:
        px_dir = ROOT / "assets" / "px"
        ui_dir = ROOT / "assets" / "ui"
    elif args.out_dir:
        px_dir = Path(args.out_dir).resolve()
        ui_dir = Path(args.ui_out_dir).resolve() if args.ui_out_dir else px_dir
    else:
        stage = HERE / "preview" / "batch_c"
        px_dir, ui_dir = stage, stage
    preview_dir = Path(args.preview_dir).resolve() if args.preview_dir else (HERE / "preview" / "batch_c")
    # Keep metadata and contact sheets in design/art/preview/batch_c so assets/px
    # only contains embedded PNG sprites (never stray JSON inside go:embed dirs).
    meta_path = preview_dir / "batch_c_meta.json"

    only = {s.strip() for s in args.only.split(",") if s.strip()} if args.only else None
    valid = set(HERO_SLUGS) | set(WEAPON_SLUGS)
    if only is not None and (only - valid):
        raise SystemExit(f"Unknown --batch-c --only slugs: {sorted(only - valid)} (valid: {sorted(valid)})")

    hero_items = [s for s in HERO_SLUGS if only is None or s in only]
    weapon_items = [s for s in WEAPON_SLUGS if only is None or s in only]

    all_meta: dict = {}
    if meta_path.exists():
        try:
            all_meta = json.loads(meta_path.read_text(encoding="utf-8"))
        except Exception:
            all_meta = {}

    heroes_out: dict[str, dict[str, Image.Image]] = {}
    weapons_out: dict[str, Image.Image] = {}
    planned: list[tuple[Path, Image.Image]] = []

    for slug in hero_items:
        raw = hero_raw_dir / f"hero_{slug}.png"
        if not raw.exists():
            msg = f"Missing smooth hero raw: {raw}"
            if args.dry_run:
                print(f"[dry-run] {msg}")
                continue
            raise SystemExit(msg)
        portrait640, meta = build_smooth_portrait(raw, 640, foot_v=0.92)
        tiers = smooth_hero_tiers(portrait640, slug)
        heroes_out[slug] = tiers
        all_meta[f"hero_{slug}"] = {**meta, "avatarBox640": list(AVATAR_CROPS[slug])}
        for fname, im in tiers.items():
            target_dir = ui_dir if fname.startswith("ui_") or fname.startswith("avatar_") else px_dir
            planned.append((target_dir / fname, im))
        print(f"smooth hero {slug}: footV={meta['footV']} headTop={meta['headTop']} -> ui_640, hero_256, avatar_192")

    for slug in weapon_items:
        raw = raw_dir / f"weapon_{slug}.png"
        if not raw.exists():
            msg = f"Missing weapon raw: {raw}"
            if args.dry_run:
                print(f"[dry-run] {msg}")
                continue
            raise SystemExit(msg)
        im, wmeta = process_weapon(raw, slug)
        weapons_out[slug] = im
        all_meta[f"weapon_{slug}"] = wmeta
        planned.append((px_dir / f"weapon_{slug}.png", im))
        print(f"smooth weapon {slug}: spanPx={wmeta['spanPx']} drawBoxPx={wmeta['drawBoxPx']} tip={wmeta['tipForwardPx']} -> weapon_{slug}.png")

    if args.dry_run:
        print(f"[dry-run] {len(planned)} outputs planned (no files written)")
        return 0

    for path, im in planned:
        path.parent.mkdir(parents=True, exist_ok=True)
        im.save(path, format="PNG", optimize=True)
    px_dir.mkdir(parents=True, exist_ok=True)
    preview_dir.mkdir(parents=True, exist_ok=True)
    meta_path.write_text(json.dumps(all_meta, ensure_ascii=False, indent=2), encoding="utf-8")

    # Contact sheets go to design/art/preview (or --preview-dir) for ViewImage review.
    preview_dir.mkdir(parents=True, exist_ok=True)
    if heroes_out:
        # Merge with staged outputs (or installed assets/) so partial --only runs
        # on a clean checkout still build the full 4-hero contact sheet.
        full_heroes = dict(heroes_out)
        for s in HERO_SLUGS:
            if s in full_heroes:
                continue
            ui_src = ui_dir / f"ui_{s}.png"
            px_src = px_dir / f"hero_{s}.png"
            av_src = ui_dir / f"avatar_{s}.png"
            if not (ui_src.exists() and px_src.exists() and av_src.exists()):
                ui_src = ROOT / "assets" / "ui" / f"ui_{s}.png"
                px_src = ROOT / "assets" / "px" / f"hero_{s}.png"
                av_src = ROOT / "assets" / "ui" / f"avatar_{s}.png"
            if ui_src.exists() and px_src.exists() and av_src.exists():
                full_heroes[s] = {
                    f"ui_{s}.png": Image.open(ui_src).convert("RGBA"),
                    f"hero_{s}.png": Image.open(px_src).convert("RGBA"),
                    f"avatar_{s}.png": Image.open(av_src).convert("RGBA"),
                }
        make_batch_c_hero_sheet(full_heroes, preview_dir / "heroes_sheet.png")
    if weapons_out:
        full_weapons = dict(weapons_out)
        for s in WEAPON_SLUGS:
            if s in full_weapons:
                continue
            p = px_dir / f"weapon_{s}.png"
            if not p.exists():
                p = ROOT / "assets" / "px" / f"weapon_{s}.png"
            if p.exists():
                full_weapons[s] = Image.open(p).convert("RGBA")
        make_batch_c_weapon_sheet(full_weapons, preview_dir / "weapons_sheet.png")
    print(f"wrote {len(planned)} PNGs + meta ({'ASSETS' if args.write_assets else 'STAGING'}) and sheets in {preview_dir}")
    return 0


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--batch-c", action="store_true", help="run smooth Batch C hero/avatar/weapon pipeline")
    ap.add_argument("--write-assets", action="store_true", help="with --batch-c: write into assets/px and assets/ui (default stages into design/art/preview/batch_c)")
    ap.add_argument("--only", default="", help="comma-separated names (legacy enemy names, or slugs with --batch-c)")
    ap.add_argument("--dry-run", action="store_true", help="report what would be written without writing anything")
    ap.add_argument("--no-legacy", action="store_true", help="skip copying legacy/*.png into assets/px")
    ap.add_argument("--raw-dir", default="", help="override raw source directory (weapons; also heroes unless --hero-raw-dir given)")
    ap.add_argument("--hero-raw-dir", default="", help="override smooth hero raw directory (default: design/art/smooth_raw)")
    ap.add_argument("--out-dir", default="", help="override sprite output directory (redirects ui too unless --ui-out-dir given)")
    ap.add_argument("--ui-out-dir", default="", help="override UI portrait/avatar output directory")
    ap.add_argument("--preview-dir", default="", help="override contact sheet output directory")
    args = ap.parse_args()

    if args.batch_c:
        return run_batch_c(args)
    if args.write_assets:
        raise SystemExit("--write-assets only applies with --batch-c")
    if args.ui_out_dir or args.hero_raw_dir:
        raise SystemExit("--ui-out-dir / --hero-raw-dir only apply with --batch-c")

    raw_dir = Path(args.raw_dir).resolve() if args.raw_dir else (HERE / "pixel_raw")
    out_dir = Path(args.out_dir).resolve() if args.out_dir else (ROOT / "assets" / "px")
    preview_dir = Path(args.preview_dir).resolve() if args.preview_dir else (HERE / "preview")
    raw_fallbacks = {
        "xuanming": HERE / "raw" / "xuanming_raw.png",
        "tide_warden": HERE / "raw" / "tide_warden_raw.png",
    }

    only = {s.strip() for s in args.only.split(",") if s.strip()} if args.only else None
    known = {s for (s, _, _) in SPRITE_SPECS} | {d for (_, d, _) in SPRITE_SPECS}
    if only is not None:
        unknown = only - known
        if unknown:
            raise SystemExit(f"Unknown --only enemy sprite names (heroes use --batch-c): {sorted(unknown)}")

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
        if only is not None and review_imgs:
            preview_dir.mkdir(parents=True, exist_ok=True)
            make_review_sheet(review_imgs, preview_dir / "process_only_sheet.png")
            print(f"review sheet -> {preview_dir / 'process_only_sheet.png'}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
