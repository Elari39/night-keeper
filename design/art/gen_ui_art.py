#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""Generate Night Keeper UI artwork via an OpenAI-compatible images endpoint.

Endpoint / model / key are NEVER hardcoded to a specific vendor host:
  --endpoint / NK_IMAGE_API_ENDPOINT / DRAWING_API_URL   (process env first, then Windows HKCU Environment)
  --model / DRAWING_API_MODEL                            (whitelist: gpt-image-2.6-flare [default], gpt-image-2.6-sunburst)
  NK_IMAGE_API_KEY / DRAWING_API_KEY / OPENAI_API_KEY    (bearer key; NEVER printed or written to receipts/prompts)

Billing & safety rules:
  1. Network timeouts / connection resets / HTTP 429 / 5xx have ZERO automatic retries by default
     (--network-retries defaults to 0; passing a positive N explicitly opts into N bounded retries).
  2. HTTP 30x redirects on POST are NEVER auto-followed (prevents re-POSTing body to a redirect target).
  3. HTTP 400 parameter rejection (unsupported background or size) keeps a single explicit fallback.
  4. Once the server returns HTTP 200, a subsequent download/decode failure NEVER re-sends the paid POST.
  5. Existing raw images with a successful receipt are skipped unless --force is passed.

Usage:
    py -3 design/art/gen_ui_art.py --endpoint https://example.com/v1 --dry-run
    py -3 design/art/gen_ui_art.py --only ui_crest_lantern            # uses DRAWING_API_URL etc. env vars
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
import urllib.parse
import urllib.request
from datetime import datetime, timezone
from pathlib import Path

from PIL import Image

if sys.platform == "win32":
    import winreg
else:
    winreg = None

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent.parent
PROMPT_DIR = HERE / "ui_prompts"
RAW_DIR = HERE / "ui_raw"
RECEIPT_DIR = HERE / "receipts"

DEFAULT_ENDPOINT = ""  # Intentionally empty: endpoint must be supplied explicitly via flag or env.
ALLOWED_MODELS = {"gpt-image-2.6-flare", "gpt-image-2.6-sunburst"}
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


def lookup_setting(names: list[str]) -> str:
    for name in names:
        val = (os.environ.get(name) or "").strip()
        if val:
            return val
    if winreg is not None:
        for name in names:
            try:
                with winreg.OpenKey(winreg.HKEY_CURRENT_USER, "Environment") as key:
                    v, _ = winreg.QueryValueEx(key, name)
                    if isinstance(v, str) and v.strip():
                        return v.strip()
            except OSError:
                pass
    return ""


def sanitize(text: str, api_key: str = "") -> str:
    t = str(text)
    if api_key:
        t = t.replace(api_key, "***REDACTED***")
    return t[:300]


def endpoint_host(endpoint: str) -> str:
    try:
        return urllib.parse.urlparse(endpoint).netloc or "unknown-host"
    except Exception:
        return "unknown-host"


def normalize_endpoint(raw_url: str) -> str:
    """Accept a full generations URL, a `/v1` base URL, `/v1/` or a bare origin."""
    u = raw_url.strip().rstrip("/")
    low_path = urllib.parse.urlsplit(u).path.lower()
    if low_path == "" or low_path == "/v1":
        return u + "/images/generations" if low_path == "/v1" else u + "/v1/images/generations"
    return u


class _NoRedirectHandler(urllib.request.HTTPRedirectHandler):
    """Never silently re-POST prompts/credentials to a redirect target."""

    def redirect_request(self, req, fp, code, msg, headers, newurl):
        return None


_OPENER = urllib.request.build_opener(_NoRedirectHandler())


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
    with _OPENER.open(req, timeout=timeout) as resp:
        raw = resp.read()
        return resp.status, raw.decode("utf-8", errors="replace")


def download_url_once(url: str, timeout: int = 180) -> bytes:
    req = urllib.request.Request(
        url,
        headers={
            "User-Agent": BROWSER_UA,
            "Accept": "image/png,image/*,*/*;q=0.8",
        },
    )
    with _OPENER.open(req, timeout=timeout) as resp:
        return resp.read()


def receipt_file(name: str) -> Path:
    return RECEIPT_DIR / f"ui_{name}.json"


def should_skip(name: str, force: bool) -> bool:
    if force:
        return False
    raw_path = RAW_DIR / f"{name}_raw.png"
    rp = receipt_file(name)
    if not raw_path.exists():
        return False
    if rp.exists():
        try:
            r = json.loads(rp.read_text(encoding="utf-8"))
            if r.get("ok"):
                return True
        except Exception:
            pass
    # Any substantial raw PNG is treated as an already-paid result.
    return raw_path.stat().st_size > 10_000


def write_error_receipt(name: str, model: str, endpoint: str, attempts_log: list, start_all: float, extra: dict | None = None):
    receipt = {
        "ok": False,
        "model": model,
        "endpoint_host": endpoint_host(endpoint) if endpoint else "",
        "attempts": attempts_log,
        "total_elapsed_seconds": round(time.time() - start_all, 2),
        "timestamp_utc": datetime.now(timezone.utc).isoformat(),
    }
    if extra:
        receipt.update(extra)
    RECEIPT_DIR.mkdir(parents=True, exist_ok=True)
    (RECEIPT_DIR / f"ui_{name}_error.json").write_text(
        json.dumps(receipt, ensure_ascii=False, indent=2), encoding="utf-8"
    )


def generate_one(
    spec: dict,
    endpoint: str,
    model: str,
    api_key: str,
    dry_run: bool,
    force: bool = False,
    network_retries: int = 0,
) -> bool:
    name = spec["key"]
    prompt = spec["prompt"]
    if not dry_run and should_skip(name, force):
        print(f"[{name}] raw already exists with prior result (skip; pass --force to regenerate)")
        return True

    PROMPT_DIR.mkdir(parents=True, exist_ok=True)
    (PROMPT_DIR / f"{name}.txt").write_text(prompt, encoding="utf-8")
    if dry_run:
        print(f"[dry-run] {name}: prompt written ({len(prompt)} chars), sizes={spec['sizes']}, model={model}")
        return True

    RAW_DIR.mkdir(parents=True, exist_ok=True)
    RECEIPT_DIR.mkdir(parents=True, exist_ok=True)

    attempts_log = []
    queue = []
    for size in spec["sizes"]:
        if spec["transparent"]:
            queue.append({"size": size, "background": "transparent"})
            queue.append({"size": size, "background": None})
        else:
            queue.append({"size": size, "background": None})

    tried = set()
    start_all = time.time()
    max_net_retries = max(0, int(network_retries))

    for opts in queue:
        qkey = (opts["size"], opts["background"])
        if qkey in tried:
            continue
        tried.add(qkey)
        payload = {"model": model, "prompt": prompt, "n": 1, "size": opts["size"]}
        if opts["background"]:
            payload["background"] = opts["background"]

        retry_used = 0
        while True:
            t0 = time.time()
            net_exc = None
            try:
                status, text = http_post_json(endpoint, api_key, payload)
            except urllib.error.HTTPError as exc:
                # Server returned an HTTP status (including unfollowed 3xx): not a timeout.
                try:
                    raw = exc.read().decode("utf-8", errors="replace")
                except Exception:
                    raw = ""
                status, text = exc.code, raw
            except Exception as exc:  # network timeout / reset / URLError
                net_exc = exc
                status, text = 0, ""

            elapsed = round(time.time() - t0, 2)

            # 1) Network timeout / connection failure: NO retry unless explicitly opted in.
            if net_exc is not None:
                msg = sanitize(f"{type(net_exc).__name__}: {net_exc}", api_key)
                attempts_log.append({"size": opts["size"], "background": opts["background"], "network_error": msg, "elapsed_seconds": elapsed})
                if retry_used < max_net_retries:
                    retry_used += 1
                    print(f"[{name}] network error ({msg}); --network-retries retry {retry_used}/{max_net_retries}")
                    time.sleep(min(10, 3 * retry_used))
                    continue
                print(f"[{name}] network failure ({msg}); stopping WITHOUT retry to avoid duplicate billing.")
                write_error_receipt(name, model, endpoint, attempts_log, start_all, {
                    "error_kind": "network_or_timeout",
                    "note": "未自动重试以防重复扣费；请确认服务商是否已受理后再手动决定。",
                })
                return False

            low = text.lower()
            print(f"[{name}] size={opts['size']} bg={opts['background']} -> HTTP {status} in {elapsed}s")

            # 2) HTTP 200 received: generation already paid for. Decode/download failure NEVER re-POSTs.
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
                        img_bytes = download_url_once(item["url"])
                    else:
                        raise ValueError("response item has neither b64_json nor url")

                    im = Image.open(io.BytesIO(img_bytes))
                    im.load()
                    fmt = im.format
                    sha = hashlib.sha256(img_bytes).hexdigest()
                    raw_path = RAW_DIR / f"{name}_raw.png"
                    if fmt != "PNG":
                        im.save(raw_path, format="PNG")
                        img_bytes = raw_path.read_bytes()
                    else:
                        raw_path.write_bytes(img_bytes)

                    receipt = {
                        "ok": True,
                        "model": model,
                        "endpoint_host": endpoint_host(endpoint),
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
                    receipt_file(name).write_text(
                        json.dumps(receipt, ensure_ascii=False, indent=2), encoding="utf-8"
                    )
                    err_receipt = RECEIPT_DIR / f"ui_{name}_error.json"
                    if err_receipt.exists():
                        err_receipt.unlink()
                    print(f"[{name}] OK -> {raw_path.name} ({im.width}x{im.height}, {im.mode}, alpha_min={receipt['alpha_min']})")
                    return True
                except Exception as exc:
                    msg = sanitize(f"{type(exc).__name__}: {exc}", api_key)
                    print(f"[{name}] HTTP 200 but decode/download failed ({msg}); NOT re-sending paid generation POST.")
                    write_error_receipt(name, model, endpoint, attempts_log, start_all, {
                        "error_kind": "post_200_decode_or_download_error",
                        "error": msg,
                        "note": "服务端已返回 200，图片下载或解码失败，绝不重发付费生成请求。",
                    })
                    return False

            # 3) Non-200 status: record sanitized excerpt; only HTTP 400 parameter errors degrade, 408/429/5xx opt-in retry only.
            attempts_log.append({
                "size": opts["size"],
                "background": opts["background"],
                "status": status,
                "body_excerpt": sanitize(text, api_key),
            })

            if status == 400:
                if opts["background"] and ("background" in low) and any(
                    k in low for k in ("unsupported", "unknown", "not support", "extra", "unrecognized", "invalid", "forbid")
                ):
                    print(f"[{name}] HTTP 400 background param rejected, falling back without it once.")
                    break  # next queue item is same size without background
                if any(k in low for k in ("size", "dimension", "resolution", "1k")):
                    remaining = [
                        q for q in queue
                        if q["background"] == opts["background"] and (q["size"], q["background"]) not in tried
                    ]
                    if remaining:
                        print(f"[{name}] HTTP 400 size {opts['size']} rejected, trying {remaining[0]['size']} once.")
                        break

            if (status == 429 or 500 <= status < 600 or status == 408) and retry_used < max_net_retries:
                retry_used += 1
                wait_s = min(15, 4 * retry_used)
                print(f"[{name}] transient HTTP {status}, explicit --network-retries {retry_used}/{max_net_retries} in {wait_s}s")
                time.sleep(wait_s)
                continue

            print(f"[{name}] unrecoverable status {status} (no auto retry); stopping.")
            write_error_receipt(name, model, endpoint, attempts_log, start_all, {
                "error_kind": f"http_{status}", "http_status": status,
            })
            return False

    print(f"[{name}] all parameter fallbacks exhausted; stopped without blind retries.")
    write_error_receipt(name, model, endpoint, attempts_log, start_all, {"error_kind": "param_fallbacks_exhausted"})
    return False


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("--only", default="", help="Comma-separated keys or aliases (default: all 4)")
    parser.add_argument("--dry-run", action="store_true", help="Write prompt files without calling the API")
    parser.add_argument("--endpoint", default="", help="Full images/generations URL or /v1 base (or NK_IMAGE_API_ENDPOINT / DRAWING_API_URL)")
    parser.add_argument("--model", default="", help=f"Model in whitelist {sorted(ALLOWED_MODELS)} (default: DRAWING_API_MODEL or {DEFAULT_MODEL})")
    parser.add_argument("--force", action="store_true", help="Regenerate even when raw image and ok receipt already exist")
    parser.add_argument(
        "--network-retries", type=int, default=0,
        help="Explicit opt-in bounded retries on timeout/429/5xx (default 0 = never auto-retry)",
    )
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

    model = (args.model or "").strip() or lookup_setting(["DRAWING_API_MODEL"]) or DEFAULT_MODEL
    if model not in ALLOWED_MODELS:
        print(f"Model {model!r} not in whitelist {sorted(ALLOWED_MODELS)}; refusing to run.", file=sys.stderr)
        return 2

    if args.dry_run:
        # Dry run writes prompts only; never touches endpoint, key, raw images or receipts.
        results = [generate_one(s, "", model, "", True) for s in selected]
        return 0 if all(results) else 1

    endpoint = (args.endpoint or "").strip() or lookup_setting(["NK_IMAGE_API_ENDPOINT", "DRAWING_API_URL"])
    if not endpoint:
        print(
            "Missing image API endpoint: pass --endpoint, or set NK_IMAGE_API_ENDPOINT / DRAWING_API_URL "
            "(no default endpoint is hardcoded).",
            file=sys.stderr,
        )
        return 2
    endpoint = normalize_endpoint(endpoint)
    parsed = urllib.parse.urlsplit(endpoint)
    if parsed.scheme not in ("https", "http") or not parsed.netloc:
        print("Endpoint must be a valid http(s) URL.", file=sys.stderr)
        return 2

    api_key = lookup_setting(["NK_IMAGE_API_KEY", "DRAWING_API_KEY", "OPENAI_API_KEY"])
    if not api_key:
        print("Missing API key: set NK_IMAGE_API_KEY, DRAWING_API_KEY or OPENAI_API_KEY.", file=sys.stderr)
        return 2

    print(f"Using model={model} host={endpoint_host(endpoint)} path={parsed.path} (key hidden)")
    results = [
        generate_one(s, endpoint, model, api_key, False, args.force, args.network_retries)
        for s in selected
    ]
    failed = [s["key"] for s, ok in zip(selected, results) if not ok]
    if failed:
        print("Failed assets:", ", ".join(failed), file=sys.stderr)
        return 1
    print("All requested assets processed successfully.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
