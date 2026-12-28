from pathlib import Path
from PIL import Image, ImageDraw

here = Path(__file__).resolve().parent
root = here.parent.parent
raw = here / "pixel_raw"
out = root / "assets" / "px"
out.mkdir(parents=True, exist_ok=True)

names = [
    "hero_xingli", "hero_feiyue", "hero_bailu", "hero_qingzhi",
    "enemy_crow", "enemy_imp", "enemy_warden", "enemy_paper",
]

def process(src):
    im = Image.open(src).convert("RGBA")
    a = im.getchannel("A").point(lambda v: 0 if v < 18 else v)
    im.putalpha(a)
    bbox = a.getbbox()
    if bbox:
        im = im.crop(bbox)
    side = max(im.size)
    pad = int(side * 0.06)
    canvas = Image.new("RGBA", (side + pad * 2, side + pad * 2), (0, 0, 0, 0))
    canvas.alpha_composite(im, ((canvas.width - im.width) // 2, (canvas.height - im.height) // 2))
    out_im = canvas.resize((256, 256), Image.Resampling.LANCZOS)
    # Clean nearly invisible resampling fuzz and snap opaque interiors.
    alpha = out_im.getchannel("A").point(lambda v: 0 if v < 12 else (255 if v > 242 else v))
    out_im.putalpha(alpha)
    return out_im

for name in names:
    src = raw / f"{name}.png"
    dst_name = {
        "enemy_crow": "nightcrow", "enemy_imp": "lanternimp",
        "enemy_warden": "shieldwarden", "enemy_paper": "papereffigy",
    }.get(name, name)
    im = process(src)
    im.save(out / f"{dst_name}.png", optimize=True)
    print(dst_name, im.size)

old = {
    "mistling.png": "mistling.png", "barbmoth.png": "barbmoth.png",
    "stoneback.png": "stoneback.png", "gloommaw.png": "gloommaw.png",
    "bg_stage1.png": "bg_stage1.png", "bg_stage2.png": "bg_stage2.png",
    "bg_stage3.png": "bg_stage3.png",
}
for src_name, dst_name in old.items():
    im = Image.open(here / "legacy" / src_name)
    im.save(out / dst_name, optimize=True)
    print(dst_name, im.size, im.mode)

# Contact sheet over a dark backdrop to check alpha edges before runtime use.
sheet = Image.new("RGBA", (4 * 280, 2 * 280), (14, 19, 38, 255))
for i, name in enumerate(["hero_xingli", "hero_feiyue", "hero_bailu", "hero_qingzhi",
                          "nightcrow", "lanternimp", "shieldwarden", "papereffigy"]):
    im = Image.open(out / f"{name}.png").resize((256, 256), Image.Resampling.NEAREST)
    sheet.alpha_composite(im, ((i % 4) * 280 + 12, (i // 4) * 280 + 12))
preview = here / "preview"
preview.mkdir(parents=True, exist_ok=True)
sheet.save(preview / "preview_sprites.png")
