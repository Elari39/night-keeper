#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""Subset Noto Sans SC / Noto Serif SC variable fonts for Night Keeper UI.

Keeps the variable `wght` axis so DirectWrite (via Mygo ui.RegisterFont) can
instantiate exact weights (400..800) from a single compact TTF per family.

Requires fontTools on sys.path (see README instructions in assets/fonts/).
"""
from __future__ import annotations

import argparse
import sys
from pathlib import Path

from fontTools import subset
from fontTools.ttLib import TTFont

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent.parent
OUT_DIR = ROOT / "assets" / "fonts"

SOURCES = [
    {
        "src": "NotoSansSC-VF.ttf",
        "dst": "nk-sans.ttf",
        "label": "Noto Sans SC",
        "role": "UI body, labels, buttons, HUD and numbers (正文 / 控件 / 数字)",
    },
    {
        "src": "NotoSerifSC-VF.ttf",
        "dst": "nk-serif.ttf",
        "label": "Noto Serif SC",
        "role": "Display titles and headings (标题展示字)",
    },
]


def collect_codepoints() -> set[int]:
    cps: set[int] = set()

    # 1. Every rune used anywhere in project Go source files (code + string literals + comments).
    project_cps: set[int] = set()
    for go_file in sorted(ROOT.glob("*.go")):
        text = go_file.read_text(encoding="utf-8")
        for ch in text:
            o = ord(ch)
            if o >= 32 and ch not in ("\r", "\n", "\t"):
                project_cps.add(o)
                cps.add(o)

    # 2. Printable ASCII + Latin-1 supplements + general punctuation + arrows + CJK punctuation + fullwidth forms.
    ranges = [
        range(0x20, 0x7F),
        range(0xA0, 0x100),
        range(0x2000, 0x2070),
        range(0x2190, 0x21A0),
        range(0x2200, 0x2230),
        range(0x25A0, 0x26C0),  # geometric shapes / misc symbols used in UI markers
        range(0x3000, 0x3040),
        range(0xFF00, 0xFFF0),
    ]
    for r in ranges:
        cps.update(r)
    cps.update(ord(c) for c in "「」『』【】《》〈〉〔〕—–…·×°±→←↑↓①②③④⑤⑥⑦⑧⑨⑩")

    # 3. Deterministic full GB2312 Hanzi buffer: level-1 (3755 common) + level-2
    # (3008 less-common but valid UI characters such as 枭). Prevents tofu when a
    # new enemy/item name uses a level-2 character that is not yet in .go sources.
    for lead in range(0xB0, 0xF8):
        for trail in range(0xA1, 0xFF):
            try:
                ch = bytes((lead, trail)).decode("gb2312")
                if len(ch) == 1:
                    cps.add(ord(ch))
            except UnicodeDecodeError:
                continue

    return cps, project_cps


def subset_one(src_path: Path, dst_path: Path, text_chars: str) -> None:
    font = TTFont(str(src_path), recalcTimestamp=False)
    opts = subset.Options()
    opts.hinting = True
    opts.retain_gids = False
    opts.notdef_outline = True
    opts.recommended_glyphs = True
    opts.name_IDs = [0, 1, 2, 3, 4, 5, 6, 13, 14, 16, 17]
    opts.name_languages = ["*"]
    opts.name_legacy = True
    opts.glyph_names = False
    # Do NOT instantiate/pin wght: fontTools subset keeps `fvar` by default.

    sub = subset.Subsetter(options=opts)
    sub.populate(text=text_chars)
    sub.subset(font)
    font.flavor = None  # uncompressed TTF for DirectWrite in-memory loader
    dst_path.parent.mkdir(parents=True, exist_ok=True)
    font.save(str(dst_path))
    font.close()


def write_license_and_readme(font_path: Path, meta: dict, size_kb: float, glyph_count: int) -> tuple[str, str]:
    ttf = TTFont(str(font_path))
    name = ttf["name"]
    copyright_text = name.getDebugName(0) or ""
    license_text = name.getDebugName(13) or "SIL Open Font License 1.1"
    license_url = name.getDebugName(14) or "https://openfontlicense.org"
    wght_axis = None
    if "fvar" in ttf:
        for a in ttf["fvar"].axes:
            if a.axisTag == "wght":
                wght_axis = (a.minValue, a.defaultValue, a.maxValue)
    ttf.close()

    ofl_block = (
        f"{copyright_text}\n\n"
        f"{license_text}\n\n"
        f"License URL: {license_url}\n"
    )
    meta["_ofl_text"] = ofl_block

    info = (
        f"## {meta['label']} (`assets/fonts/{meta['dst']}`)\n"
        f"- 用途：{meta['role']}\n"
        f"- 子集后大小：{size_kb:.0f} KB，字形数：{glyph_count}，保留 `wght` 可变字重轴"
        + (f"（范围 {wght_axis[0]:.0f}–{wght_axis[2]:.0f}）\n" if wght_axis else "\n")
    )
    return ofl_block, info


def check_fonts() -> int:
    """Read-only check: embedded subset fonts still cover every CJK/ASCII char used in .go files.

    Requires only fontTools (no original Noto VF files, writes nothing to disk),
    so CI can run it after checkout. Also verifies the `wght` variable axis.
    """
    _, project_cps = collect_codepoints()
    explicit = set(ord(c) for c in "，。；：、！？（）【】《》「」『』—–…·×÷°±→←↑↓①②③④⑤⑥⑦⑧⑨⑩")

    def required(cp: int) -> bool:
        return (
            32 <= cp <= 0x7E
            or 0x2E80 <= cp <= 0x9FFF
            or 0x3000 <= cp <= 0x303F
            or 0xFF00 <= cp <= 0xFFEF
            or cp in explicit
        )

    need = sorted(cp for cp in project_cps if required(cp))
    failed = False
    for item in SOURCES:
        dst = OUT_DIR / item["dst"]
        if not dst.exists():
            print(f"ERROR: missing embedded font {dst}", file=sys.stderr)
            failed = True
            continue
        font = TTFont(str(dst))
        has_wght = "fvar" in font and any(a.axisTag == "wght" for a in font["fvar"].axes)
        cmap = font.getBestCmap() or {}
        font.close()
        missing = [cp for cp in need if cp not in cmap]
        if not has_wght:
            print(f"ERROR: {dst.name} is missing wght variable axis", file=sys.stderr)
            failed = True
        if missing:
            failed = True
            preview = ", ".join(f"U+{cp:04X}({chr(cp)})" for cp in missing[:30])
            print(
                f"ERROR: {dst.name} missing {len(missing)} project characters: {preview}. "
                f"Run design/art/build_fonts.py to regenerate subsets.",
                file=sys.stderr,
            )
        print(f"  check {dst.name}: wght={has_wght}, project_chars_checked={len(need)}, missing={len(missing)}")
    return 1 if failed else 0


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--src-dir", default="C:/Windows/Fonts")
    parser.add_argument(
        "--check",
        action="store_true",
        help="Read-only check that committed subset fonts cover current Go source characters (no writes)",
    )
    args = parser.parse_args()
    if args.check:
        return check_fonts()
    src_dir = Path(args.src_dir)
    OUT_DIR.mkdir(parents=True, exist_ok=True)

    cps, project_cps = collect_codepoints()
    # Characters absent from source font cmap are skipped harmlessly by subsetter, but report them.
    chars = "".join(chr(cp) for cp in sorted(cps))
    text_all = "".join(chr(cp) for cp in sorted(cps))

    license_blocks: list[str] = []
    infos: list[str] = []

    for item in SOURCES:
        src = src_dir / item["src"]
        if not src.exists():
            print(f"Source font not found: {src}", file=sys.stderr)
            return 1
        dst = OUT_DIR / item["dst"]
        print(f"Subsetting {src.name} -> {dst.name} ({len(cps)} candidate codepoints)...")
        subset_one(src, dst, text_all)

        check = TTFont(str(dst))
        cmap = check.getBestCmap() or {}
        has_wght = "fvar" in check and any(a.axisTag == "wght" for a in check["fvar"].axes)
        missing_project = [cp for cp in sorted(project_cps) if cp not in cmap]
        size_kb = dst.stat().st_size / 1024
        glyphs = len(check.getGlyphOrder())
        check.close()

        if not has_wght:
            print(f"ERROR: {dst.name} lost variable fvar/wght axis!", file=sys.stderr)
            return 1
        if missing_project:
            # Some font-only emoji/control glyphs may not exist in Noto; report clearly.
            print(
                f"NOTE: {len(missing_project)} codepoints from .go files not in font cmap: "
                + ", ".join(f"U+{cp:04X}({chr(cp)})" for cp in missing_project[:20])
            )
        print(f"  OK: {size_kb:.0f} KB, glyphs={glyphs}, wght_axis={has_wght}, missing_project_chars={len(missing_project)}")
        meta = dict(item)
        block, info = write_license_and_readme(dst, meta, size_kb, glyphs)
        license_blocks.append(block)
        infos.append(info)

    (OUT_DIR / "OFL.txt").write_text(
        "Fonts in this directory are subsets of Noto Sans SC and Noto Serif SC.\n"
        "They are licensed under the SIL Open Font License, Version 1.1.\n\n"
        + "\n\n----------------------------------------\n\n".join(license_blocks),
        encoding="utf-8",
    )

    readme = (
        "# 内嵌界面字体说明（Night Keeper UI Fonts）\n\n"
        "本目录中的 `.ttf` 文件由 Windows 系统自带的思源黑体 / 思源宋体可变字体（Noto Sans SC / Noto Serif SC）子集化生成，"
        "保留 `wght` 可变字重轴，随程序 `go:embed` 打包，并通过 Mygo 的 `ui.RegisterFont` 在启动时注册为 `NK Sans` 与 `NK Serif`。\n\n"
        "这样做的好处：\n"
        "- 跨机器、跨系统区域设置字宽与字形一致，不再依赖 `system-ui`（Segoe UI）回退拼字导致的字重/宽度不一致。\n"
        "- 子集化后体积小，但仍覆盖项目所有 `.go` 文案字符、ASCII、常用标点/箭头/符号及 GB2312 一、二级汉字（6763 字），运行期动态字符串不会出现豆腐块。\n"
        "- 若字体文件缺失或注册失败，程序会自动回退到系统字体（`Microsoft YaHei` / `SimSun`），不会崩溃。\n\n"
        "## 文件与许可\n\n"
        + "\n".join(infos)
        + "\n两份字体均采用 **SIL Open Font License 1.1**，完整版权与许可证文本见同目录 [`OFL.txt`](./OFL.txt)。\n\n"
        "## 重新生成子集\n\n"
        "```powershell\n"
        "# 1. 在临时目录安装 fontTools（不污染全局 Python）\n"
        "$ftDir = Join-Path $env:TEMP \"nk_fonttools\"\n"
        "py -3 -m pip install --target $ftDir fonttools -i https://pypi.org/simple\n"
        "# 2. 指定 PYTHONPATH 运行构建脚本\n"
        "$env:PYTHONPATH = $ftDir\n"
        "py -3 design/art/build_fonts.py\n"
        "Remove-Item Env:\\PYTHONPATH\n"
        "```\n"
    )
    (OUT_DIR / "README.md").write_text(readme, encoding="utf-8")
    print("Wrote OFL.txt and README.md in assets/fonts/")
    return 0


if __name__ == "__main__":
    sys.exit(main())
