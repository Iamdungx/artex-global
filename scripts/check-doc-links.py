#!/usr/bin/env python3
"""Check that internal links, images and anchors in the repository's markdown resolve.

It walks every tracked `.md` file and checks two things.

1. That relative links to other files in the repository (`[text](path)`) and image references
   (`![alt](path)`, `<img src="path">`) point at a file that exists.
2. That anchor links (`[text](#heading)`, `[text](other.md#heading)`) point at a heading that
   exists in the target `.md`. Anchor slugs follow GitHub's rule (lowercase, keep only
   `\\p{Word}` characters, hyphens and spaces, turn spaces into hyphens, and suffix duplicates
   with `-1`, `-2` in order of appearance), reproduced here with the standard library.

Any broken reference exits 1, so CI and a contributor's local check can use it as is.

What it does not check:
- External URLs (http://, https://, mailto:, tel:, data:). They depend on the network and are
  flaky, so this deterministic gate leaves them out. `check-external-links.py` handles those.
- The `#` fragment of a link to a non-`.md` file (a source line number, say). That is not a
  heading anchor, so only the file's existence is checked.
- The `#` fragment of an image reference. Headings do not apply to images.
- Example links and heading-like comments inside fenced code blocks (``` or ~~~). Those are code
  samples, not references or headings.

Standard library only, no network. Run: `python3 -I scripts/check-doc-links.py`
"""
import os
import re
import subprocess
import sys
import unicodedata
from collections import defaultdict

# [text](path) links that are not images (`![...]`). The path runs to the first whitespace
# (ignoring a "title").
MD_LINK = re.compile(r"(?<!\!)\[[^\]]*\]\(([^)\s]+)")
# ![alt](path) image links.
MD_IMAGE = re.compile(r"!\[[^\]]*\]\(([^)\s]+)")
# <img ... src="path" ...> HTML images.
HTML_IMAGE = re.compile(r"<img[^>]*\bsrc=[\"']([^\"']+)[\"']", re.IGNORECASE)

# Network and non-file schemes. `#` is a same-document reference, so it is not listed here.
EXTERNAL_PREFIXES = ("http://", "https://", "mailto:", "tel:", "data:")

ATX_HEADING = re.compile(r"^(#{1,6})\s+(.*?)\s*#*\s*$")
# Strips inline markdown from heading text, leaving plain text.
MD_INLINE_LINK = re.compile(r"\[([^\]]*)\]\([^)]*\)")


def is_external(target: str) -> bool:
    return target.startswith(EXTERNAL_PREFIXES)


def _is_word_char(ch: str) -> bool:
    """Whether GitHub's anchor slug rule keeps this character.

    Ruby's `\\p{Word}` = Letter (L*) + Mark (M*) + Decimal_Number (Nd) +
    Connector_Punctuation (Pc) + Join_Control (U+200C, U+200D). Hangul, Han,
    underscores and emoji variation selectors (Mn) survive as they are.
    """
    if ch == "_":
        return True
    if ch in ("\u200c", "\u200d"):
        return True
    category = unicodedata.category(ch)
    if category[0] in ("L", "M"):
        return True
    return category in ("Nd", "Pc")


def slugify(text: str) -> str:
    """Turn heading text into a GitHub anchor slug (without duplicate suffixes)."""
    text = text.strip().lower()
    out = []
    for ch in text:
        if ch == " ":
            out.append("-")
        elif ch == "-" or _is_word_char(ch):
            out.append(ch)
    return "".join(out)


def heading_slugs(root: str, md: str) -> set:
    """Build the set of GitHub anchor slugs from every ATX heading in a file.

    Duplicate slugs get `-1`, `-2` suffixes in order of appearance, like GitHub.
    """
    slugs = set()
    counts = defaultdict(int)
    in_fence = False
    with open(os.path.join(root, md), encoding="utf-8", errors="ignore") as fh:
        for line in fh:
            stripped = line.lstrip()
            if stripped.startswith("```") or stripped.startswith("~~~"):
                in_fence = not in_fence
                continue
            if in_fence:
                continue
            match = ATX_HEADING.match(line.rstrip("\n"))
            if not match:
                continue
            raw = match.group(2)
            raw = MD_INLINE_LINK.sub(r"\1", raw)
            raw = raw.replace("`", "").replace("*", "").replace("_", "")
            base = slugify(raw)
            seen = counts[base]
            counts[base] += 1
            slugs.add(base if seen == 0 else f"{base}-{seen}")
    return slugs


def main() -> int:
    root = subprocess.check_output(
        ["git", "rev-parse", "--show-toplevel"], text=True
    ).strip()
    tracked = subprocess.check_output(
        ["git", "ls-files"], cwd=root, text=True
    ).splitlines()
    # A deletion that is not staged yet still shows up in git ls-files; skip it instead of crashing.
    md_files = [f for f in tracked if f.endswith(".md") and os.path.exists(os.path.join(root, f))]

    slug_cache: dict = {}

    def slugs_of(md_path: str) -> set:
        if md_path not in slug_cache:
            slug_cache[md_path] = heading_slugs(root, md_path)
        return slug_cache[md_path]

    checked_files = 0
    checked_anchors = 0
    broken_files = []
    broken_anchors = []
    for md in md_files:
        with open(os.path.join(root, md), encoding="utf-8", errors="ignore") as fh:
            lines = fh.readlines()
        base_dir = os.path.dirname(md)
        in_fence = False
        for lineno, line in enumerate(lines, 1):
            stripped = line.lstrip()
            if stripped.startswith("```") or stripped.startswith("~~~"):
                in_fence = not in_fence
                continue
            if in_fence:
                continue
            for pattern in (MD_LINK, MD_IMAGE, HTML_IMAGE):
                for match in pattern.finditer(line):
                    target = match.group(1).strip()
                    if is_external(target):
                        continue

                    if target.startswith("#"):
                        file_part, anchor = "", target[1:]
                    elif "#" in target:
                        file_part, anchor = target.split("#", 1)
                    else:
                        file_part, anchor = target, ""
                    file_part = file_part.split("?", 1)[0]
                    anchor = anchor.strip()

                    # The .md doc the anchor is checked against. For another file link that is the
                    # file; for a `#anchor` with no file part it is this document.
                    target_md = None
                    if file_part:
                        checked_files += 1
                        resolved = os.path.normpath(
                            os.path.join(root, base_dir, file_part)
                        )
                        if not os.path.exists(resolved):
                            broken_files.append((md, lineno, target))
                            continue
                        if file_part.endswith(".md"):
                            target_md = os.path.normpath(
                                os.path.join(base_dir, file_part)
                            )
                    else:
                        target_md = md

                    # Anchors only make sense on body links (MD_LINK). The `#` fragment of an image
                    # reference is skipped.
                    if anchor and target_md is not None and pattern is MD_LINK:
                        checked_anchors += 1
                        if anchor not in slugs_of(target_md):
                            broken_anchors.append((md, lineno, target, target_md))

    print(
        f"checked {len(md_files)} tracked markdown files · {checked_files} file references · "
        f"{checked_anchors} anchor references"
    )
    if broken_files:
        print(f"{len(broken_files)} broken file references — the target is not in the repository:")
        for md, lineno, target in broken_files:
            print(f"  {md}:{lineno} -> {target}")
    if broken_anchors:
        print(f"{len(broken_anchors)} broken anchor references — the target doc has no such heading:")
        for md, lineno, target, target_md in broken_anchors:
            print(f"  {md}:{lineno} -> {target}  (target: {target_md})")
    if broken_files or broken_anchors:
        return 1
    print("no broken references — every internal link, image and anchor resolves.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
