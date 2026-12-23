#!/usr/bin/env python3
"""Check the statically exported web UI (`web/out`) HTML for leaked Chinese (Han) characters.

The point of this fork is that no Chinese shows up in what the user sees (the "zero Han
characters in out HTML" property set by backlog item B4). Leaving that to manual review means a
contributor who hardcodes a Chinese string, or a translation that goes missing, stays silently
broken until someone notices by eye. This script blocks that regression at the merge gate.

How it checks
-------------
It scans the **raw content** of every `.html` file under `web/out` (rendered markup, inline
scripts, and the React Server Components flight data) and exits 1 if a single Han character
turns up. Raw content matters because text the user sees also rides down in the flight data
(JSON-shaped strings) inside the HTML; stripping tags would miss that path.

Out of scope (honest limits)
----------------------------
This gate only sees the static export. Content the browser paints at runtime in **mock mode**
(`NEXT_PUBLIC_MOCK=1`, the mode the public demo uses) is not covered. `web/src/lib/mock/data.ts`,
`handler.ts` and the hardcoded samples on each page are pulled in by `mockHandle()` after
hydration and rendered into React state, so they live only in the runtime JS bundle, not in the
`out` HTML. Chinese entering that way passes this gate.

That surface is guarded by source review instead. Chinese left in rendered files (`web/src`
`.tsx` and client data) must be one of: a code comment, an i18n fallback that `t.has(...)` makes
unreachable, a backend wire-format token (chat mention labels, the `[模型]` decision-source
sentinel), a branch literal only shown when the locale is `zh`, or a mirror of an agent-brain
prompt that is deliberately not translated to preserve performance. Anything else that would
just show up on screen gets translated.

Allow and detect
----------------
- **Hangul is allowed.** The Han and Hangul blocks do not overlap in Unicode, so detecting only
  the Han blocks lets Hangul through.
- **Only Han characters are detected**: unified ideographs plus extension A (`㐀`–`鿿`),
  compatibility ideographs (`豈`–`﫿`), and supplementary-plane extension B and above
  (`𠀀`–). Kana and full-width punctuation are not Han and stay out of scope, which avoids false
  positives from preserved source blocks and evidence quotes.

Intentional Han for upstream parity
-----------------------------------
The `out` HTML currently has zero Han characters, so the allow list is empty. If preserving
original (Chinese) text on screen ever becomes necessary for performance parity, add that
character to `ALLOWED_HAN` below with a comment saying why. That keeps the gate strict while
letting only the intended exception through.

Standard library only, no network.
Run: `python3 -I scripts/check-web-cjk.py [out dir]`
(defaults to `web/out` in the repository root; CI calls it as
`python3 -I ../scripts/check-web-cjk.py` from the `web` working directory.)
"""
import os
import re
import subprocess
import sys

# Han blocks only. Hangul (AC00–D7A3), kana and full-width punctuation are not included.
# Ranges: extension A + unified ideographs (U+3400–U+9FFF = 㐀–鿿), compatibility ideographs
#         (U+F900–U+FAFF = 豈–﫿), supplementary plane extension B and above (U+20000–U+2FFFF).
HAN = re.compile(r"[㐀-鿿豈-﫿\U00020000-\U0002ffff]")

# Han characters deliberately kept on screen (for example the `中文` label in the language
# switcher). Empty for now: any Han character fails the gate. When adding an exception, write
# the character and the reason together.
# e.g. ALLOWED_HAN = {"中", "文"}  # `中文` label in the language switcher, kept for upstream parity
ALLOWED_HAN: set = set()


def find_out_dir() -> str:
    """Pick the `out` directory to check.

    Uses the path argument when given, otherwise `web/out` under the git repository root.
    """
    if len(sys.argv) > 1:
        return os.path.abspath(sys.argv[1])
    root = subprocess.check_output(
        ["git", "rev-parse", "--show-toplevel"], text=True
    ).strip()
    return os.path.join(root, "web", "out")


def main() -> int:
    out_dir = find_out_dir()
    if not os.path.isdir(out_dir):
        print(
            f"error: no directory to check — {out_dir}\n"
            "Run `npm run build:static` to produce the static export first."
        )
        return 2

    checked = 0
    offenders = []  # (relative path, Han count, preview)
    for dirpath, _dirnames, filenames in os.walk(out_dir):
        for name in filenames:
            if not name.endswith(".html"):
                continue
            checked += 1
            path = os.path.join(dirpath, name)
            with open(path, encoding="utf-8", errors="ignore") as fh:
                text = fh.read()
            found = [ch for ch in HAN.findall(text) if ch not in ALLOWED_HAN]
            if found:
                rel = os.path.relpath(path, out_dir)
                kinds = "".join(sorted(set(found)))
                offenders.append((rel, len(found), kinds))

    print(f"checked {checked} HTML files (target: {out_dir})")
    if offenders:
        print(f"Chinese (Han) leaked into {len(offenders)} files — user-facing HTML has Han characters:")
        for rel, count, kinds in offenders:
            preview = kinds if len(kinds) <= 30 else kinds[:30] + "…"
            print(f"  out/{rel}: {count} Han characters · distinct {preview}")
        print(
            "\nTranslate it, or if the Han is intentional for upstream parity, add it to "
            "ALLOWED_HAN in scripts/check-web-cjk.py with a comment saying why."
        )
        return 1
    if checked == 0:
        print("warning: no HTML was checked — confirm the build succeeded.")
        return 2
    print("no Chinese (Han) leaked — user-facing HTML has no Han characters.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
