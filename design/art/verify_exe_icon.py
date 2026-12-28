#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""Verify that built Windows exes contain embedded icon resources.

Uses the Windows Shell API (ExtractIconExW via ctypes) plus direct PE .rsrc
parsing, and writes the extracted .ico for visual inspection.

Usage: py -3 design/art/verify_exe_icon.py [exe paths...]
"""
from __future__ import annotations

import ctypes
import struct
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent.parent
RT_ICON = 3
RT_GROUP_ICON = 14


def shell_icon_count(exe_path: Path) -> int:
    # ExtractIconExW with phiconLarge/phiconSmall NULL and nIcons=0 returns
    # total icon count available in the file. This is the API Explorer uses.
    fn = ctypes.windll.shell32.ExtractIconExW
    fn.argtypes = [ctypes.c_wchar_p, ctypes.c_int, ctypes.c_void_p, ctypes.c_void_p, ctypes.c_uint]
    fn.restype = ctypes.c_uint
    return int(fn(str(exe_path), 0, None, None, 0))


def extract_ico_from_pe(exe_path: Path, out_ico: Path) -> int:
    data = exe_path.read_bytes()
    if data[:2] != b"MZ":
        raise ValueError("not a PE file")
    e_lfanew = struct.unpack_from("<I", data, 0x3C)[0]
    if data[e_lfanew : e_lfanew + 4] != b"PE\0\0":
        raise ValueError("missing PE signature")
    coff = e_lfanew + 4
    num_sections = struct.unpack_from("<H", data, coff + 2)[0]
    opt_size = struct.unpack_from("<H", data, coff + 16)[0]
    opt = coff + 20
    magic = struct.unpack_from("<H", data, opt)[0]
    # Data directory index 2 is Resource Table (offset 96 for PE32, 112 for PE32+).
    dd_base = opt + (112 if magic == 0x20B else 96)
    rsrc_rva, rsrc_size = struct.unpack_from("<II", data, dd_base + 2 * 8)

    sec_base = opt + opt_size
    rsrc_file_off = None
    for i in range(num_sections):
        s = sec_base + i * 40
        vsize, vaddr, raw_size, raw_ptr = struct.unpack_from("<IIII", data, s + 8)
        if vaddr <= rsrc_rva < vaddr + max(vsize, raw_size):
            rsrc_file_off = raw_ptr + (rsrc_rva - vaddr)
            break
    if rsrc_file_off is None or rsrc_size == 0:
        raise RuntimeError("no .rsrc section found (icon not linked)")

    rsrc = rsrc_file_off

    def rva_to_file(rva):
        for i in range(num_sections):
            s = sec_base + i * 40
            vsize, vaddr, raw_size, raw_ptr = struct.unpack_from("<IIII", data, s + 8)
            if vaddr <= rva < vaddr + max(vsize, raw_size):
                return raw_ptr + (rva - vaddr)
        raise KeyError(f"rva {rva:#x} not mapped")

    def parse_dir(dir_off):
        _, _, _, _, named, ids = struct.unpack_from("<IIHHHH", data, rsrc + dir_off)
        entries = []
        for i in range(named + ids):
            name_raw, child_raw = struct.unpack_from("<II", data, rsrc + dir_off + 16 + i * 8)
            entries.append((name_raw, child_raw))
        return entries

    def find_entry(dir_off, want_id):
        for name_raw, child_raw in parse_dir(dir_off):
            if not (name_raw & 0x80000000) and name_raw == want_id:
                return bool(child_raw & 0x80000000), child_raw & 0x7FFFFFFF
        raise KeyError(f"resource id {want_id} not found")

    def read_data_entry(lang_dir_off):
        _, c_raw = struct.unpack_from("<II", data, rsrc + lang_dir_off + 16)
        d_off = c_raw & 0x7FFFFFFF
        d_rva, d_sz, _, _ = struct.unpack_from("<IIII", data, rsrc + d_off)
        off = rva_to_file(d_rva)
        return data[off : off + d_sz]

    # Level 1: RT_GROUP_ICON (14) -> first ID -> language -> GRPICONDIR bytes
    _, group_types_off = find_entry(0, RT_GROUP_ICON)
    _, first_name_child = parse_dir(group_types_off)[0]
    grp = read_data_entry(first_name_child & 0x7FFFFFFF)
    reserved, rtype, count = struct.unpack_from("<HHH", grp, 0)
    if reserved != 0 or rtype != 1:
        raise RuntimeError("bad GRPICONDIR header")

    # Level 1: RT_ICON (3) -> every icon ID -> language -> raw image bytes
    _, icon_types_off = find_entry(0, RT_ICON)
    icons_by_id = {}
    for n_raw, c_raw in parse_dir(icon_types_off):
        nid = n_raw & 0xFFFF
        icons_by_id[nid] = read_data_entry(c_raw & 0x7FFFFFFF)

    # Build reconstructed multi-size ICO from GRPICONDIRENTRY entries.
    out = bytearray(struct.pack("<HHH", 0, 1, count))
    blob_offset = 6 + 16 * count
    blobs = []
    for i in range(count):
        b_w, b_h, colors, rsv, planes, bitcnt, size, img_id = struct.unpack_from("<BBBBHHIH", grp, 6 + i * 14)
        payload = icons_by_id[img_id]
        out += struct.pack("<BBBBHHII", b_w, b_h, colors, rsv, planes, bitcnt, len(payload), blob_offset)
        blobs.append(payload)
        blob_offset += len(payload)
    for b in blobs:
        out += b
    out_ico.write_bytes(bytes(out))
    return count


def main() -> int:
    exes = [Path(p) for p in sys.argv[1:]] or [
        ROOT / "build" / "NightKeeper.exe",
    ]
    for exe in exes:
        cnt = shell_icon_count(exe)
        print(f"{exe}: Windows Shell ExtractIconExW icon count = {cnt}")
        if cnt < 1:
            raise SystemExit(f"ERROR: {exe} has no Shell-visible icon!")
    preview = HERE / "preview"
    preview.mkdir(parents=True, exist_ok=True)
    out_ico = preview / "extracted_from_exe.ico"
    n = extract_ico_from_pe(exes[0], out_ico)
    print(f"Reconstructed {n}-size ICO from PE .rsrc -> {out_ico} ({out_ico.stat().st_size} bytes)")
    # Also decode its 32x32 entry into a PNG so we can visually compare.
    from PIL import Image

    im = Image.open(out_ico)
    print("Extracted .ico reports sizes:", im.info.get("sizes") or "parsed by Pillow OK")
    im.convert("RGBA").save(preview / "extracted_exe_icon.png")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
