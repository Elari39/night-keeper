#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""Generate Night Keeper UI artwork via an OpenAI-compatible images endpoint.

Usage:
    set NK_IMAGE_API_KEY=...   (or OPENAI_API_KEY)
    py -3 design/art/gen_ui_art.py [--only ui_bg_title,ui_crest_lantern] [--dry-run]

Never writes API keys into receipts, logs or prompt files.
"""
from __future__ import annotations

import argparse
import base64
import hashlib
import io
import json
import os
import sys
import time
import urllib.error
import urllib.request
from datetime import datetime, timezone
from pathlib import Path

from PIL import Image

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent.parent
PROMPT_DIR = HERE / "ui_prompts"
RAW_DIR = HERE / "ui_raw"
RECEIPT_DIR = HERE / "receipts"

DEFAULT_ENDPOINT = "https://717333.xyz/v1/images/generations"
DEFAULT_MODEL = "gpt-image-2.6-flare"
BROWSER_UA = (
    "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
    "(KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
)

STYLE_BASE = (
    "东方志怪绘本风格，手绘水彩晕染结合厚涂笔触与纸张肌理，深靛蓝与墨青、孔雀青绿夜色为主色，"
    "暖琥珀色灯火与青蓝色灵火点缀，少量朱砂红点睛，色调克制古雅，不霓虹、不赛博。"
)
NO_TEXT = (
    "画面中绝对不能出现任何文字、汉字、字母、数字、牌匾文字、灯笼上的字、符咒文字、印章文字、"
    "签名、Logo、水印、UI界面、按钮、边框或画框。No text, no letters, no numbers, no calligraphy, "
    "no seal script, no logo, no watermark, no UI, no border, no frame."
)

SPECS = [
    {
        "key": "ui_bg_title",
        "aliases": ["title", "bg", "u1"],
        "sizes": ["1536x1024", "1024x1024"],
        "transparent": False,
        "prompt": (
            STYLE_BASE
            + "主题「长夜古渡 · 千灯待晓」：深夜古渡口远景与开阔水面，远处层叠的古典灯楼飞檐与旧石拱桥隐于青蓝薄雾中，"
            "平静的水面上漂浮成排暖金色河灯与倒影，薄雾间点缀星星点点的青蓝色流萤微光，岸边有低矮柳枝剪影。"
            "横向宽银幕式全景视野：即使画布是方形，最重要的景物（灯楼天际线与河灯带）也必须集中在画面中间横向带状安全区（约垂直方向25%到75%），"
            "上下边缘自然延伸为柔和夜空与暗色水面渐变，便于居中裁成16:9横幅。"
            "构图硬性要求：画面左侧三分之一以及左下角是大面积低对比、深暗、安静的深靛色雾气与暗水面留白，供叠加游戏大标题与按钮；"
            "画面右侧中景（水平约60%到90%、垂直约20%到75%）留出一片相对空旷幽暗、细节稀疏的水面与薄雾空间，供放置人物立绘，右侧不要放大建筑或高对比物体。"
            "画面中绝对没有人物、人影、背影、船只人物或动物。"
            + NO_TEXT
        ),
    },
    {
        "key": "ui_crest_lantern",
        "aliases": ["crest", "lantern", "u2"],
        "sizes": ["1024x1024"],
        "transparent": True,
        "prompt": (
            "东方志怪风格的精致游戏纹章徽标图标，手绘鎏金彩绘与绘本厚涂质感，孤立单个主体。"
            "对称正面构图的一盏中式圆角宫灯提灯：顶部是鎏金镂空祥云纹灯盖与小提环，灯身由深朱木色与鎏金骨架围合，"
            "灯罩为温润半透明的暖琥珀色宣纸，内部透出柔和金橙色灯光与一颗小小灯焰，底部垂落一枚精致简洁的中国结与流苏穗，"
            "周围点缀极少量青金色微光与细小金色云纹，但保持轮廓干净。"
            "设计要求：外轮廓粗实清晰、色块概括干净、细节适度简化不碎，缩小到32像素时依然一眼认出是东方提灯。"
            "主体居中并占画面约78%面积，完整入画不裁切，纯透明背景（isolated on transparent background, real alpha channel），"
            "无地面、无阴影、无底座、无背景色块、无棋盘格。灯罩宣纸表面纯净温暖，绝不写福字或任何字。"
            "无人物。" + NO_TEXT
        ),
    },
    {
        "key": "ui_banner_dawn",
        "aliases": ["dawn", "victory", "u3"],
        "sizes": ["1536x1024", "1024x1024"],
        "transparent": False,
        "prompt": (
            STYLE_BASE
            + "主题「长夜将明」超宽幅卷轴纪念插画：长夜尽头，深邃墨蓝与紫黑色的夜空从画面上方中央缓缓裂开一道温暖而明亮的琥珀金晨曦天光，"
            "金色晨光穿透层云洒下柔和光束，远方是青黛色群山剪影与一座亮起点点暖灯的古典灯楼飞檐轮廓，"
            "数十盏细小的暖金色孔明天灯正缓缓升向破晓的天空，天际线处青黛、暖橙与柔金交融。"
            "氛围明亮、释然、有史诗感但不过曝不刺眼，四周仍保留深邃墨蓝夜色基调，与暖金形成华丽对比。"
            "横向超宽横幅构图（按5:1超宽画幅裁切设计）：所有核心景物（晨曦光核、灯楼与远山轮廓、天灯群）集中在画面垂直方向25%到75%的中央横向条带内，"
            "上下只做柔和天空色块延伸，裁成极宽横幅后依然主体完整。"
            "画面中无人物、无人影、无动物。" + NO_TEXT
        ),
    },
    {
        "key": "ui_banner_ribbon",
        "aliases": ["ribbon", "scroll", "u4"],
        "sizes": ["1536x1024", "1024x1024"],
        "transparent": False,
        "prompt": (
            STYLE_BASE
            + "主题「灯行长卷」古典游戏界面装饰底纹横幅：深靛蓝与墨青色的水墨夜雾宣纸底上，贯穿画面左右的是连绵起伏、优雅流动的纤细鎏金灯线云气轨迹，"
            "如同一条蜿蜒的金色灯河；上下边缘带有极克制、低透明感的古典回纹与祥云纹细金线边饰，"
            "云气间零星散落几粒微小的暖琥珀灯火光斑与极淡的青蓝灵火，左右两端略有精致的卷草金纹收尾。"
            "整体对比度偏低、幽暗典雅，作为UI标题背后的氛围底纹：画面中央区域要比四周更暗、更干净、纹理更稀疏，方便叠加浅色大标题文字。"
            "横向超宽横幅构图，装饰主要沿横向延展，按5:1宽横幅裁切构图，上下留柔雾。" + NO_TEXT
        ),
    },
]


def find_spec(token: str):
    t = token.strip().lower()
    for spec in SPECS:
        if spec["key"].lower() == t or t in spec["aliases"]:
            return spec
    return None


def http_post_json(endpoint: str, key: str, payload: dict, timeout: int = 300):
    body = json.dumps(payload).encode("utf-8")
    req = urllib.request.Request(
        endpoint,
        data=body,
        method="POST",
        headers={
            "Authorization": f"Bearer {key}",
            "Content-Type": "application/json",
            "Accept": "application/json",
            "User-Agent": BROWSER_UA,
        },
    )
    try:
        with urllib.request.urlopen(req, timeout=timeout) as resp:
            raw = resp.read()
            return resp.status, raw.decode("utf-8", errors="replace")
    except urllib.error.HTTPError as exc:
        raw = exc.read().decode("utf-8", errors="replace")
        return exc.code, raw


def download_url(url: str, timeout: int = 180) -> bytes:
    req = urllib.request.Request(
        url,
        headers={
            "User-Agent": BROWSER_UA,
            "Accept": "image/png,image/*,*/*;q=0.8",
        },
    )
    with urllib.request.urlopen(req, timeout=timeout) as resp:
        return resp.read()


def generate_one(spec: dict, endpoint: str, model: str, api_key: str, dry_run: bool) -> bool:
    name = spec["key"]
    prompt = spec["prompt"]
    PROMPT_DIR.mkdir(parents=True, exist_ok=True)
    RAW_DIR.mkdir(parents=True, exist_ok=True)
    RECEIPT_DIR.mkdir(parents=True, exist_ok=True)
    (PROMPT_DIR / f"{name}.txt").write_text(prompt, encoding="utf-8")

    if dry_run:
        print(f"[dry-run] {name}: prompt written ({len(prompt)} chars), sizes={spec['sizes']}")
        return True

    attempts_log = []
    queue = []
    for size in spec["sizes"]:
        if spec["transparent"]:
            queue.append({"size": size, "background": "transparent"})
            queue.append({"size": size, "background": None})
        else:
            queue.append({"size": size, "background": None})

    # Track which queue entries were superseded by an earlier success/degradation.
    tried = set()
    start_all = time.time()

    for opts in queue:
        qkey = (opts["size"], opts["background"])
        if qkey in tried:
            continue
        tried.add(qkey)
        payload = {"model": model, "prompt": prompt, "n": 1, "size": opts["size"]}
        if opts["background"]:
            payload["background"] = opts["background"]

        network_retry = 0
        while True:
            t0 = time.time()
            try:
                status, text = http_post_json(endpoint, api_key, payload)
            except Exception as exc:  # network timeout / reset
                network_retry += 1
                attempts_log.append({"size": opts["size"], "background": opts["background"], "network_error": str(exc)[:300]})
                print(f"[{name}] network error ({exc}), retry {network_retry}/2")
                if network_retry > 2:
                    break
                time.sleep(4 if network_retry == 1 else 10)
                continue

            elapsed = round(time.time() - t0, 2)
            low = text.lower()
            print(f"[{name}] size={opts['size']} bg={opts['background']} -> HTTP {status} in {elapsed}s")

            if status == 200:
                try:
                    data = json.loads(text)
                    item = data["data"][0]
                    if item.get("b64_json"):
                        b64 = item["b64_json"]
                        if "," in b64 and b64.startswith("data:"):
                            b64 = b64.split(",", 1)[1]
                        img_bytes = base64.b64decode(b64)
                    elif item.get("url"):
                        img_bytes = download_url(item["url"])
                    else:
                        raise ValueError("response item has neither b64_json nor url")

                    im = Image.open(io.BytesIO(img_bytes))
                    im.load()
                    fmt = im.format
                    sha = hashlib.sha256(img_bytes).hexdigest()
                    raw_path = RAW_DIR / f"{name}_raw.png"
                    # Normalize container to PNG while preserving pixels/mode.
                    if fmt != "PNG":
                        im.save(raw_path, format="PNG")
                        img_bytes = raw_path.read_bytes()
                    else:
                        raw_path.write_bytes(img_bytes)

                    receipt = {
                        "ok": True,
                        "model": model,
                        "endpoint_host": endpoint.split("/")[2],
                        "prompt_file": f"design/art/ui_prompts/{name}.txt",
                        "raw_file": f"design/art/ui_raw/{name}_raw.png",
                        "requested": {k: v for k, v in payload.items() if k != "prompt"},
                        "response_format": fmt,
                        "width": im.width,
                        "height": im.height,
                        "mode": im.mode,
                        "alpha_min": im.getchannel("A").getextrema()[0] if "A" in im.getbands() else 255,
                        "bytes": len(img_bytes),
                        "sha256": sha,
                        "elapsed_seconds": elapsed,
                        "total_elapsed_seconds": round(time.time() - start_all, 2),
                        "attempts": attempts_log,
                        "revised_prompt_present": bool(item.get("revised_prompt")),
                        "timestamp_utc": datetime.now(timezone.utc).isoformat(),
                    }
                    (RECEIPT_DIR / f"ui_{name}.json").write_text(
                        json.dumps(receipt, ensure_ascii=False, indent=2), encoding="utf-8"
                    )
                    err_receipt = RECEIPT_DIR / f"ui_{name}_error.json"
                    if err_receipt.exists():
                        err_receipt.unlink()
                    print(f"[{name}] OK -> {raw_path.name} ({im.width}x{im.height}, {im.mode}, alpha_min={receipt['alpha_min']})")
                    return True
                except Exception as exc:
                    attempts_log.append({"size": opts["size"], "decode_error": str(exc)[:300]})
                    print(f"[{name}] decode/parse failed: {exc}; body head: {text[:300]}")
                    status = 502  # treat like transient failure below

            attempts_log.append({
                "size": opts["size"],
                "background": opts["background"],
                "status": status,
                "body_excerpt": text[:600],
            })

            # Parameter degradation decisions (only on 400 client errors).
            if status == 400:
                if opts["background"] and ("background" in low) and any(
                    k in low for k in ("unsupported", "unknown", "not support", "extra", "unrecognized", "invalid", "forbid")
                ):
                    print(f"[{name}] background param rejected, falling back without it.")
                    break  # next queue item is same size without background
                if any(k in low for k in ("size", "dimension", "resolution", "1k")):
                    # Try next remaining size for the same background preference.
                    remaining = [q for q in queue if q["background"] == opts["background"] and (q["size"], q["background"]) not in tried]
                    if remaining:
                        print(f"[{name}] size {opts['size']} rejected, trying {remaining[0]['size']}")
                        break
                    # Also allow the alternate-background queue for fallback size if transparent failed on size.
                    print(f"[{name}] size {opts['size']} rejected with no same-bg fallback left, checking queue.")
                    break

            # Transient server / rate-limit errors: retry same payload up to 2 times.
            if status == 429 or 500 <= status < 600 or status == 408:
                network_retry += 1
                if network_retry <= 2:
                    wait_s = 5 if status == 429 else 4
                    print(f"[{name}] transient HTTP {status}, retrying in {wait_s}s ({network_retry}/2)")
                    time.sleep(wait_s)
                    continue

            print(f"[{name}] unrecoverable status {status}: {text[:500]}")
            break

    receipt = {
        "ok": False,
        "model": model,
        "attempts": attempts_log,
        "total_elapsed_seconds": round(time.time() - start_all, 2),
        "timestamp_utc": datetime.now(timezone.utc).isoformat(),
    }
    (RECEIPT_DIR / f"ui_{name}_error.json").write_text(
        json.dumps(receipt, ensure_ascii=False, indent=2), encoding="utf-8"
    )
    print(f"[{name}] FAILED after {len(attempts_log)} attempt records (see receipts/ui_{name}_error.json)")
    return False


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--only", default="", help="Comma-separated keys or aliases (default: all 4)")
    parser.add_argument("--dry-run", action="store_true", help="Write prompt files without calling the API")
    parser.add_argument("--endpoint", default=DEFAULT_ENDPOINT)
    parser.add_argument("--model", default=DEFAULT_MODEL)
    args = parser.parse_args()

    selected = []
    if args.only.strip():
        for token in args.only.split(","):
            spec = find_spec(token)
            if not spec:
                print(f"Unknown asset token: {token}", file=sys.stderr)
                return 2
            if spec not in selected:
                selected.append(spec)
    else:
        selected = list(SPECS)

    api_key = os.environ.get("NK_IMAGE_API_KEY") or os.environ.get("OPENAI_API_KEY") or ""
    if not args.dry_run and not api_key:
        print("Missing NK_IMAGE_API_KEY or OPENAI_API_KEY environment variable.", file=sys.stderr)
        return 2

    results = [generate_one(s, args.endpoint, args.model, api_key, args.dry_run) for s in selected]
    failed = [SPECS[i]["key"] for i, ok in enumerate(results) if not ok] if not args.only.strip() else [
        s["key"] for s, ok in zip(selected, results) if not ok
    ]
    if failed:
        print("Failed assets:", ", ".join(failed), file=sys.stderr)
        return 1
    print("All requested assets processed successfully.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
