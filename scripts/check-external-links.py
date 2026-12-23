#!/usr/bin/env python3
"""Check that external links (http, https) in the tracked markdown docs are still alive.

Its sibling `check-doc-links.py` only looks at internal links and anchors and skips external URLs
by design, because they depend on the network and are flaky, so they stay out of the merge gate.
This script is that separate check. The external links the README, the defense guide and the
detections README tell visitors and defenders to follow (the incident-reporting channels, CISA KEV,
OWASP, SigmaHQ, Suricata, MITRE, MISP, the original demo, the GitHub badges) break silently when
they move or close down; this catches that on a schedule and on demand.

Which URLs get checked
- It walks every tracked `.md` but skips URLs inside fenced code blocks (``` or ~~~) and inline
  code spans (`...`). URLs there are command examples, setting values or quoted third-party
  assets, not reference links a reader follows.
- It collects http/https addresses from markdown links and images (`[text](url)`, `![alt](url)`),
  autolinks (`<url>`), and bare URLs left in prose.
- It skips reserved and placeholder hosts: localhost, private and loopback IPs (127., 10.,
  192.168., 169.254., 172.16-31., 0.0.0.0, ::1), RFC 2606/6761 names (example.com/org/net/edu,
  *.example.*, .test, .invalid, .local, .tld), and bare names with no dot (so not an FQDN).

How liveness is checked (the lesson from the maintainer runbook, in code)
Public and government sites reject HEAD requests and default user agents, and redirect several
times, so a naive check reports healthy links as broken. This script therefore checks with a
**browser User-Agent, a GET, and follows redirects**. It sorts the result three ways.
- OK: final status is 2xx or 3xx. The link works.
- RESTRICTED: 401, 403, 405, 429. The host is up; the check method was blocked by server policy
  (bot protection, method rejection, rate limiting). Reported, but not a failure.
- DOWN: 404, 410, 5xx (after retries), DNS/connection/timeout/SSL errors (after retries). Likely
  actually broken.

Network errors, 5xx and 429 are retried after a short delay to tell a blip from a real outage.
Standard library only. The script only GETs reference URLs that the repository's public docs
already point at, to confirm they are alive; it does not scan or probe any target.

Known exceptions (allowlist)
When a URL listed in `scripts/external-links-allowlist.txt` comes back DOWN it is classified
"ALLOWED" and kept out of the strict exit code. That records, transparently, dead links inherited
from upstream-preserved files we do not own and cannot fix, so the periodic strict check does not
stay red forever because of one of them and turns red only when a newly broken link appears.

Run
- Default (report, exit 0): `python3 -I scripts/check-external-links.py`
- Periodic/release check, not the merge gate (red when a newly broken link appears): `--strict`
  (exit 1 if any DOWN is not on the allowlist). RESTRICTED and ALLOWED never fail, even with strict.
- Preview the extracted set without the network: `--list` (prints the target URLs and where they
  came from, no calls).
"""
import argparse
import http.client
import os
import re
import socket
import ssl
import subprocess
import sys
import time
import urllib.error
import urllib.request
from collections import defaultdict
from urllib.parse import urlsplit

# [text](url) body links (not images) and ![alt](url) images. The path runs to whitespace or a
# closing paren.
MD_LINK = re.compile(r"(?<!\!)\[[^\]]*\]\(([^)\s]+)")
MD_IMAGE = re.compile(r"!\[[^\]]*\]\(([^)\s]+)")
# <https://...> autolinks.
AUTOLINK = re.compile(r"<(https?://[^>\s]+)>")
# Bare URLs in prose. Trailing punctuation is stripped afterwards.
BARE_URL = re.compile(r"https?://[^\s)>\]\"'`]+")
# Inline code spans `...` (single backtick). Blanked out before extraction.
INLINE_CODE = re.compile(r"`[^`]*`")
# Punctuation that often trails a URL in prose.
TRAILING_PUNCT = ".,;:!?\"'»)]}>"

# Private, loopback and link-local IPv4 ranges (172.16-31. has its own pattern).
PRIVATE_IPV4 = re.compile(r"^(127\.|10\.|192\.168\.|169\.254\.|0\.0\.0\.0$)")
PRIVATE_IPV4_172 = re.compile(r"^172\.(1[6-9]|2\d|3[01])\.")

BROWSER_UA = (
    "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) "
    "AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0 Safari/537.36"
)

# Status codes where the host is up but the check method was blocked (not broken).
RESTRICTED_CODES = {401, 403, 405, 429}

ALLOWLIST_PATH = os.path.join("scripts", "external-links-allowlist.txt")


def load_allowlist(root: str) -> set:
    """Read the known-DOWN URLs we cannot fix (empty set when the file is absent).

    One URL per line. Text after `#` is a comment; blank and comment-only lines are ignored.
    """
    path = os.path.join(root, ALLOWLIST_PATH)
    allow = set()
    if not os.path.exists(path):
        return allow
    with open(path, encoding="utf-8") as fh:
        for line in fh:
            line = line.split("#", 1)[0].strip()
            if line:
                allow.add(line)
    return allow


def strip_code(line: str) -> str:
    """Blank inline code spans on a line outside a fence (URLs there are not references)."""
    return INLINE_CODE.sub(" ", line)


def is_checkable(url: str) -> bool:
    """Filter out reserved and placeholder hosts, keeping only external URLs worth checking."""
    parts = urlsplit(url)
    if parts.scheme not in ("http", "https"):
        return False
    host = parts.hostname
    if not host:
        return False
    host = host.lower()
    if host == "localhost" or host.endswith(".localhost"):
        return False
    if host == "::1":
        return False
    if PRIVATE_IPV4.match(host) or PRIVATE_IPV4_172.match(host):
        return False
    if host in ("example.com", "example.org", "example.net", "example.edu"):
        return False
    if host.endswith((".example.com", ".example.org", ".example.net", ".example")):
        return False
    if host.endswith((".test", ".invalid", ".local", ".localdomain", ".tld")):
        return False
    if "." not in host:  # a bare name, not an FQDN (e.g. target)
        return False
    return True


def extract(root: str, md_files: list) -> dict:
    """Build a dict of checkable external URL -> [(file, line), ...] from the tracked .md files."""
    found = defaultdict(list)
    for md in md_files:
        with open(os.path.join(root, md), encoding="utf-8", errors="ignore") as fh:
            lines = fh.readlines()
        in_fence = False
        for lineno, raw in enumerate(lines, 1):
            stripped = raw.lstrip()
            if stripped.startswith("```") or stripped.startswith("~~~"):
                in_fence = not in_fence
                continue
            if in_fence:
                continue
            line = strip_code(raw)
            candidates = []
            for pattern in (MD_LINK, MD_IMAGE, AUTOLINK):
                candidates.extend(m.group(1) for m in pattern.finditer(line))
            for m in BARE_URL.finditer(line):
                candidates.append(m.group(0).rstrip(TRAILING_PUNCT))
            for url in candidates:
                url = url.strip().rstrip(TRAILING_PUNCT)
                if is_checkable(url):
                    where = (md, lineno)
                    if where not in found[url]:
                        found[url].append(where)
    return found


def probe(url: str, timeout: float, retries: int, delay: float):
    """GET the URL with a browser UA and return (verdict, detail).

    Verdict is "OK", "RESTRICTED" or "DOWN". Network errors, 5xx and 429 are retried.
    """
    req = urllib.request.Request(
        url,
        method="GET",
        headers={
            "User-Agent": BROWSER_UA,
            "Accept": "*/*",
            "Accept-Language": "en,ko;q=0.8",
        },
    )
    last = ""
    for attempt in range(retries + 1):
        try:
            with urllib.request.urlopen(req, timeout=timeout) as resp:
                code = resp.getcode()
                if code in RESTRICTED_CODES:
                    return "RESTRICTED", f"HTTP {code}"
                return "OK", f"HTTP {code}"
        except urllib.error.HTTPError as exc:
            code = exc.code
            if code in RESTRICTED_CODES:
                return "RESTRICTED", f"HTTP {code}"
            if code >= 500 or code == 408:
                last = f"HTTP {code}"  # may be transient, retry
            else:
                return "DOWN", f"HTTP {code}"  # 404, 410 and the like are final, no retry
        except (
            urllib.error.URLError,
            http.client.HTTPException,
            ssl.SSLError,
            socket.timeout,
            ConnectionError,
            TimeoutError,
            OSError,
        ) as exc:
            reason = getattr(exc, "reason", exc)
            last = f"{type(exc).__name__}: {reason}"
        if attempt < retries:
            time.sleep(delay * (attempt + 1))
    return "DOWN", last


def main() -> int:
    ap = argparse.ArgumentParser(description="liveness check for external links in the tracked markdown")
    ap.add_argument("--strict", action="store_true",
                    help="exit 1 if anything is DOWN (for the periodic/release check)")
    ap.add_argument("--list", action="store_true",
                    help="print the target URLs and where they came from, no network calls")
    ap.add_argument("--timeout", type=float, default=15.0, help="request timeout in seconds")
    ap.add_argument("--retries", type=int, default=2, help="retries on network errors, 5xx and 429")
    ap.add_argument("--delay", type=float, default=0.5, help="base delay between calls and retries (seconds)")
    args = ap.parse_args()

    root = subprocess.check_output(
        ["git", "rev-parse", "--show-toplevel"], text=True
    ).strip()
    tracked = subprocess.check_output(["git", "ls-files"], cwd=root, text=True).splitlines()
    # A deletion that is not staged yet still shows up in git ls-files; skip it instead of crashing.
    md_files = [f for f in tracked if f.endswith(".md") and os.path.exists(os.path.join(root, f))]

    allow = load_allowlist(root)
    found = extract(root, md_files)
    urls = sorted(found)
    print(f"collected {len(urls)} external URLs to check from {len(md_files)} tracked markdown files")

    if args.list:
        for url in urls:
            where = ", ".join(f"{f}:{ln}" for f, ln in found[url])
            tag = " [allowlist]" if url in allow else ""
            print(f"  {url}{tag}  ({where})")
        return 0

    results = {"OK": [], "RESTRICTED": [], "ALLOWED": [], "DOWN": []}
    for i, url in enumerate(urls):
        if i:
            time.sleep(args.delay)  # small delay between calls
        verdict, detail = probe(url, args.timeout, args.retries, args.delay)
        if verdict == "DOWN" and url in allow:
            verdict = "ALLOWED"  # a known upstream-inherited DOWN we cannot fix
        results[verdict].append((url, detail))
        print(f"  [{verdict:10}] {url} — {detail}")

    print(
        f"\nsummary: OK {len(results['OK'])} · RESTRICTED {len(results['RESTRICTED'])} · "
        f"ALLOWED {len(results['ALLOWED'])} · DOWN {len(results['DOWN'])}"
    )
    if results["RESTRICTED"]:
        print("RESTRICTED (host is up, check method blocked, not a broken link):")
        for url, detail in results["RESTRICTED"]:
            print(f"  {url} — {detail}")
    if results["ALLOWED"]:
        print("ALLOWED (known DOWN on the allowlist — cannot fix, excluded from strict):")
        for url, detail in results["ALLOWED"]:
            where = ", ".join(f"{f}:{ln}" for f, ln in found[url])
            print(f"  {url} — {detail}  (referenced by: {where})")
    if results["DOWN"]:
        print("DOWN (likely broken — needs a look):")
        for url, detail in results["DOWN"]:
            where = ", ".join(f"{f}:{ln}" for f, ln in found[url])
            print(f"  {url} — {detail}  (referenced by: {where})")

    if args.strict and results["DOWN"]:
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
