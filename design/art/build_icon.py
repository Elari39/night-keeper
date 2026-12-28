#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""Build Night Keeper application icon (.ico), window PNG and Windows .syso.

Outputs:
  assets/nightkeeper.ico           Multi-size icon (16/24/32/48/64/128/256)
  assets/ui/nightkeeper_icon.png   256x256 PNG used by Mygo Window.SetIcon at runtime
  scripts/windows/nightkeeper.rc   Windres resource script embedding the ICO (relative path)
  icon_windows_amd64.syso          COFF resources linked automatically by `go build`

Run with `py -3 design/art/build_icon.py` (Pillow required; windres on PATH or
WINDRES=... required for .syso).
"""
from __future__ import annotations

import math
import os
import shutil
import subprocess
from pathlib import Path

from PIL import Image, ImageDraw, ImageFilter

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent.parent
CREST_PATH = ROOT / "assets" / "ui" / "ui_crest_lantern.png"
ICO_PATH = ROOT / "assets" / "nightkeeper.ico"
WIN_PNG_PATH = ROOT / "assets" / "ui" / "nightkeeper_icon.png"
RC_PATH = ROOT / "scripts" / "windows" / "nightkeeper.rc"
SYSO_PATH = ROOT / "icon_windows_amd64.syso"
ICO_REL_FROM_RC = Path("../../assets/nightkeeper.ico")


def build_master(size: int = 1024) -> Image.Image:
    s = size
    # 1. Ink-blue vertical gradient tile, clipped to a rounded square.
    tile = Image.new("RGBA", (s, s), (0, 0, 0, 0))
    grad = Image.new("RGBA", (s, s))
    gp = grad.load()
    top = (24, 39, 72)
    bot = (7, 13, 29)
    for y in range(s):
        k = y / max(1, s - 1)
        r = round(top[0] + (bot[0] - top[0]) * k)
        g = round(top[1] + (bot[1] - top[1]) * k)
        b = round(top[2] + (bot[2] - top[2]) * k)
        for x in range(s):
            gp[x, y] = (r, g, b, 255)

    # Soft warm lamplight pool behind the lantern.
    glow_layer = Image.new("RGBA", (s, s), (0, 0, 0, 0))
    gl = glow_layer.load()
    cx, cy = s * 0.5, s * 0.47
    rad = s * 0.42
    for y in range(s):
        for x in range(s):
            d = math.hypot(x - cx, y - cy) / rad
            if d < 1.0:
                a = (1.0 - d) ** 2 * 0.30
                gl[x, y] = (255, 198, 104, round(a * 255))
    grad = Image.alpha_composite(grad, glow_layer)

    mask = Image.new("L", (s, s), 0)
    md = ImageDraw.Draw(mask)
    pad = round(s * 0.012)
    radius = round(s * 0.215)
    md.rounded_rectangle((pad, pad, s - 1 - pad, s - 1 - pad), radius=radius, fill=255)
    tile.paste(grad, (0, 0), mask)

    # 2. Gold rim border + subtle inner hairline.
    draw = ImageDraw.Draw(tile)
    rim_w = max(4, round(s * 0.016))
    draw.rounded_rectangle(
        (pad + rim_w // 2, pad + rim_w // 2, s - 1 - pad - rim_w // 2, s - 1 - pad - rim_w // 2),
        radius=radius - rim_w // 2,
        outline=(232, 188, 108, 225),
        width=rim_w,
    )
    inset2 = round(s * 0.036)
    draw.rounded_rectangle(
        (inset2, inset2, s - 1 - inset2, s - 1 - inset2),
        radius=max(8, round(s * 0.185)),
        outline=(255, 232, 181, 70),
        width=max(2, round(s * 0.004)),
    )

    # 3. Lantern crest from our embedded UI art.
    crest = Image.open(CREST_PATH).convert("RGBA")
    bbox = crest.getchannel("A").getbbox()
    if bbox:
        crest = crest.crop(bbox)
    # Fit lantern inside the tile leaving ~15% headroom so the tassel breathes.
    target_h = int(s * 0.80)
    scale = target_h / crest.height
    tw, th = round(crest.width * scale), target_h
    crest_big = crest.convert("RGBa").resize((tw, th), Image.Resampling.LANCZOS).convert("RGBA")
    px = (s - tw) // 2
    py = round(s * 0.485 - th / 2)
    tile.alpha_composite(crest_big, (px, py))

    # Drop a tiny soft outer ambient shadow outside tile? No: keep exact transparent corners.
    return tile


def find_windres() -> str | None:
    env = os.environ.get("WINDRES")
    if env and Path(env).exists():
        return env
    return shutil.which("windres")


def main() -> int:
    master = build_master(1024)

    # Runtime window icon PNG (Mygo SetIcon scales it to DPI small/big sizes).
    win_png = master.resize((256, 256), Image.Resampling.LANCZOS)
    win_png.save(WIN_PNG_PATH, format="PNG", optimize=True)

    # Multi-size ICO; mild unsharp mask keeps 16/24/32 px legible.
    ico_src = master.resize((256, 256), Image.Resampling.LANCZOS).filter(
        ImageFilter.UnsharpMask(radius=1.1, percent=35, threshold=2)
    )
    sizes = [(16, 16), (24, 24), (32, 32), (48, 48), (64, 64), (128, 128), (256, 256)]
    ico_src.save(ICO_PATH, format="ICO", sizes=sizes)
    print(f"Wrote {ICO_PATH} ({ICO_PATH.stat().st_size} bytes) and {WIN_PNG_PATH}")

    # Resource script + COFF .syso (automatically linked by Go on windows/amd64).
    RC_PATH.parent.mkdir(parents=True, exist_ok=True)
    rc_line = f'1 ICON "{ICO_REL_FROM_RC.as_posix()}"\n'
    RC_PATH.write_text(rc_line, encoding="utf-8")

    windres = find_windres()
    if windres is None:
        print("WARNING: windres not found; .ico and window PNG are generated, but .syso was not built.")
        return 0

    cmd = [
        windres,
        "--input-format=rc",
        "--output-format=coff",
        "-i",
        RC_PATH.name,
        "-o",
        SYSO_PATH.as_posix(),
    ]
    print("Running:", " ".join(cmd))
    # Run from the resource script's directory so the relative icon path stays
    # portable across checkouts and drives.
    res = subprocess.run(cmd, capture_output=True, text=True, cwd=RC_PATH.parent)
    if res.stdout.strip():
        print(res.stdout.strip())
    if res.returncode != 0:
        print("windres stderr:", res.stderr)
        return res.returncode
    print(f"Wrote {SYSO_PATH} ({SYSO_PATH.stat().st_size} bytes)")

    # Visual verification sheet: white title bar (user screenshot style) + dark taskbar.
    make_preview(win_png)
    return 0


def make_preview(win_png: Image.Image) -> None:
    sheet = Image.new("RGB", (1200, 760), (26, 32, 48))
    d = ImageDraw.Draw(sheet)

    # Simulated Windows 11 light title bar.
    d.rounded_rectangle((30, 30, 1170, 124), radius=14, fill=(246, 247, 249))
    icon16 = win_png.resize((16, 16), Image.Resampling.LANCZOS)
    icon20 = win_png.resize((20, 20), Image.Resampling.LANCZOS)
    sheet.paste(icon20, (52, 46), icon20)
    d.text((84, 52), "夜行灯守 · Night Keeper", fill=(30, 30, 34))
    d.text((30, 136), "White title bar preview (16px & 20px icons on light background)", fill=(190, 200, 218))

    # Dark title bar.
    d.rounded_rectangle((30, 180, 1170, 274), radius=14, fill=(32, 32, 36))
    sheet.paste(icon20, (52, 196), icon20)
    d.text((84, 202), "Night Keeper (dark title bar)", fill=(240, 240, 244))
    d.text((30, 286), "Dark title bar preview", fill=(190, 200, 218))

    # Taskbar strip with 32/40px icons.
    d.rounded_rectangle((30, 330, 1170, 418), radius=14, fill=(18, 22, 34))
    icon32 = win_png.resize((32, 32), Image.Resampling.LANCZOS)
    icon40 = win_png.resize((40, 40), Image.Resampling.LANCZOS)
    sheet.paste(icon40, (56, 344), icon40)
    sheet.paste(icon32, (130, 354), icon32)
    d.text((30, 428), "Dark taskbar preview (40px and 32px)", fill=(190, 200, 218))

    # Individual sizes on checkerboard + large master.
    y0 = 470
    d.text((30, y0 - 26), "Native ICO sizes: 16 / 24 / 32 / 48 / 64 / 128 px, plus 256px master", fill=(230, 220, 195))
    x = 40
    for sz in (16, 24, 32, 48, 64, 128):
        im = win_png.resize((sz, sz), Image.Resampling.LANCZOS)
        # Paste on mid-grey so dark tile silhouette is clear.
        bg = Image.new("RGBA", (sz + 20, sz + 20), (96, 104, 120, 255))
        bg.alpha_composite(im, (10, 10))
        sheet.paste(bg.convert("RGB"), (x, y0 + (128 - sz)))
        x += sz + 40
    large = win_png.resize((220, 220), Image.Resampling.LANCZOS)
    sheet.paste(large, (920, y0 - 10), large)

    out = HERE / "preview" / "icon_preview.png"
    out.parent.mkdir(parents=True, exist_ok=True)
    sheet.save(out, format="PNG")
    print("Preview sheet:", out)


if __name__ == "__main__":
    raise SystemExit(main())
