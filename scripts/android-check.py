#!/usr/bin/env python3
"""Checks the Android packages under a build folder before they go to Play.

  scripts/android-check.py build/mobile/android-build

For each .apk and .aab found:
- every native library loads on 16 KB pages (Play requires it for new apps);
- none of the Qt Quick Controls or Dialogs libraries is there: the phone
  does not use them, and they come back if the QML import scan reaches the
  desktop's settings (ui/CMakeLists.txt);
- an .aab is signed.
"""
import struct
import sys
import zipfile
from pathlib import Path

PAGE = 16 * 1024
UNWANTED = ("QuickControls2", "QuickDialogs2", "QuickTemplates2")


def load_alignments(elf: bytes):
    """The p_align of each PT_LOAD segment of a 64-bit little-endian ELF."""
    if elf[:4] != b"\x7fELF" or elf[4] != 2 or elf[5] != 1:
        raise ValueError("not a 64-bit little-endian ELF")
    phoff, = struct.unpack_from("<Q", elf, 0x20)
    phentsize, phnum = struct.unpack_from("<HH", elf, 0x36)
    for i in range(phnum):
        off = phoff + i * phentsize
        p_type, = struct.unpack_from("<I", elf, off)
        if p_type == 1:  # PT_LOAD
            p_align, = struct.unpack_from("<Q", elf, off + 0x30)
            yield p_align


def check(package: Path) -> list[str]:
    problems = []
    with zipfile.ZipFile(package) as z:
        names = z.namelist()
        libs = [n for n in names if n.endswith(".so")]
        if not libs:
            problems.append("no native libraries")
        for name in libs:
            base = name.rsplit("/", 1)[-1]
            if any(u in base for u in UNWANTED):
                problems.append(f"{base}: not used on the phone (QML import scan?)")
            try:
                aligns = list(load_alignments(z.read(name)))
            except ValueError as e:
                problems.append(f"{base}: {e}")
                continue
            if not aligns or min(aligns) < PAGE:
                problems.append(f"{base}: LOAD aligned to {min(aligns, default=0):#x}, needs {PAGE:#x}")
        if package.suffix == ".aab":
            if not any(n.startswith("META-INF/") and n.endswith((".RSA", ".EC", ".DSA")) for n in names):
                problems.append("not signed")
        size = sum(i.compress_size for i in z.infolist())
        print(f"{package}: {len(libs)} libraries, {size / 1e6:.1f} MB compressed")
    return problems


def main():
    root = Path(sys.argv[1] if len(sys.argv) > 1 else "build/mobile/android-build")
    packages = sorted(p for p in root.rglob("*") if p.suffix in (".apk", ".aab") and "intermediates" not in p.parts)
    if not packages:
        sys.exit(f"{root}: no .apk or .aab")
    failed = False
    for p in packages:
        for problem in check(p):
            print(f"  {problem}")
            failed = True
    sys.exit(1 if failed else 0)


if __name__ == "__main__":
    main()
