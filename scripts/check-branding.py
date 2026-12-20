#!/usr/bin/env python3
"""Enforce PiG / Piggy product branding across user-facing Go, TS, JS, and HTML strings.

Usage:
    python3 scripts/check-branding.py

Scans:
- Single-line string literals ("...", '...', `...`) AND multiline backtick (`...`)
  blocks across non-test .go, .ts, .js files under cmd/ and internal/.
- Raw HTML content (outside <!-- ... --> comments) across .html files under cmd/ and internal/.
- Specific exact root/author display literals (`MsgPi`, `MsgByPi`, `row.From`, root workspace name).

Exits 0 cleanly if zero forbidden upstream Pi / p4 / pi-roam / ~/.pi/p4 leaks exist.
Exits 1 with exact file:line diagnostics on any violation.
"""

from __future__ import annotations

import os
import re
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
SCAN_DIRS = ("cmd", "internal")
EXTENSIONS = (".go", ".ts", ".js", ".html")

# Match single-line quoted literals ("..." or '...') or inline backticks (`...`).
STRING_LITERAL_RE = re.compile(r'(["`\'])(?:\\.|(?!\1).)*\1')

# Forbidden patterns inside user-facing text / literals.
FORBIDDEN_PATTERNS: list[tuple[str, re.Pattern[str]]] = [
    ("stale ~/.pi/p4 user path", re.compile(r"~/.pi/p4\b")),
    ("unrebranded 'p4 on ' message", re.compile(r"(?<![/_-])\bp4 on\s")),
    ("unrebranded 'p4: ' prefix", re.compile(r"(?:^|[\s(>\"'`])p4:\s")),
    (
        "unrebranded 'p4 <action>' command/phrase",
        re.compile(r"\bp4 (server|restart|apply|start|starts|stop|status|command|web:)\b"),
    ),
    ("unrebranded 'p4 web:' prefix", re.compile(r"\bp4 web:")),
    ("upstream 'pi-roam' name in UI/message", re.compile(r"\bpi-roam\b(?![/_-])")),
    ("unrebranded '<PisRoot>' or 'PisRoot' CLI symbol", re.compile(r"<\s*PisRoot\s*>|\bPis on this\b")),
    (
        "unrebranded 'Pi' pronoun/product phrase",
        re.compile(
            r"\b(?:"
            r"(?:This|this|Your|your|Our|our|Another|that|A|No) Pi|"
            r"(?:for|from|in|on|to|of|with|about|Open|Continue to|too old for|restart|until|List|stay in this|stays in this|removed from this|Back up this|No terminal of this|owner of this|every app on this) Pi|"
            r"Pi (?:starts|restarts|tries|couldn|didn|can't|may|runs|signs|is|has|will|instance|data|name|server|agent|vault|key|command|Settings)|"
            r"Pi['’]s\b|"
            r"(?:Dieses|dieses|Dein|dein|Ein|eines|einer|für|von|zu|mit|auf diesem) Pi|"
            r"Pi (?:startet|versucht|konnte|darf|hat)"
            r")(?![-a-zA-Z0-9_/])"
        ),
    ),
    ("German possessive 'Pis'", re.compile(r"\bPis\b(?![-a-zA-Z0-9_])")),
]

# Exact standalone display-label literals like `MsgPi: staticMsg("Pi")` or `row.From = "Pi"`.
EXACT_PI_LABEL_RE = re.compile(
    r'(?:MsgPi|MsgByPi|fromPi|row\.From|WorkspaceKindPi\s*,)\s*[:=]?\s*(?:staticMsg\()?\s*"Pi"'
)

# Strictly scoped allowlist: ONLY explicit upstream migration references, internal panics,
# and documented conformance fixtures that must preserve exact historical wording.
ALLOWLIST: dict[str, tuple[re.Pattern[str], ...]] = {
    "internal/cli/cli.go": (re.compile(r"Import portable state from upstream ~/\.pi/p4"),),
    "internal/cli/eat.go": (re.compile(r"~/\.pi/p4"),),
    "internal/loginimport/messages.go": (re.compile(r"Pi / PiG|existing Pi or PiG"),),
    "internal/runtime/p4gui/auth_providers/messages.ts": (re.compile(r"Pi / PiG|existing Pi or PiG"),),
    "internal/i18n/de/catalog_login_import.go": (re.compile(r"Pi-/PiG-|bestehendes Pi oder PiG"),),
    "internal/control/agent_contract.go": (re.compile(r"p4 control:"),),
    "internal/control/contract.go": (re.compile(r"p4 control:"),),
    "internal/control/plugin.go": (re.compile(r"p4 control:"),),
    "internal/hostbridge/conformance.go": (re.compile(r"Pi's page"),),
}


def is_ignored_file(rel: str) -> bool:
    if rel.endswith(("_test.go", ".test.mjs", ".test.ts", "_e2e.mjs")):
        return True
    parts = rel.split(os.sep)
    if "testdata" in parts or "node_modules" in parts:
        return True
    return False


def is_allowed(rel: str, text: str, line: str) -> bool:
    rules = ALLOWLIST.get(rel.replace(os.sep, "/"))
    if not rules:
        return False
    return any(r.search(text) or r.search(line) for r in rules)


def strip_backtick_toggle(line: str, in_backtick: bool) -> tuple[bool, list[str]]:
    """Extract segments inside unescaped backtick blocks across lines."""
    segments: list[str] = []
    cur: list[str] = []
    i = 0
    n = len(line)
    in_dq = False
    in_sq = False
    while i < n:
        ch = line[i]
        if in_backtick:
            if ch == "\\" and i + 1 < n:
                cur.append(line[i : i + 2])
                i += 2
                continue
            if ch == "`":
                segments.append("".join(cur))
                cur = []
                in_backtick = False
                i += 1
                continue
            cur.append(ch)
            i += 1
        else:
            if ch == "\\" and (in_dq or in_sq) and i + 1 < n:
                i += 2
                continue
            if ch == '"' and not in_sq:
                in_dq = not in_dq
            elif ch == "'" and not in_dq:
                in_sq = not in_sq
            elif ch == "/" and not in_dq and not in_sq and i + 1 < n and line[i + 1] == "/":
                break
            elif ch == "`" and not in_dq and not in_sq:
                in_backtick = True
                cur = []
            i += 1
    if in_backtick and cur:
        segments.append("".join(cur))
    return in_backtick, segments


def scan_text(rel: str, text: str, line: str, lineno: int, violations: list[str]) -> bool:
    if not text:
        return False
    if text.startswith(("/api/", "/_p4/", "/plugins/", "apps/p4", "pi.", "p4.", "p4__")):
        return False
    for label, pat in FORBIDDEN_PATTERNS:
        if pat.search(text) and not is_allowed(rel, text, line):
            violations.append(f"{rel}:{lineno}: [{label}] {text[:140]!r}")
            return True
    return False


def main() -> int:
    violations: list[str] = []
    scanned = 0

    for scan_dir in SCAN_DIRS:
        base = os.path.join(ROOT, scan_dir)
        if not os.path.isdir(base):
            continue
        for dirpath, _, filenames in os.walk(base):
            for fn in sorted(filenames):
                if not fn.endswith(EXTENSIONS):
                    continue
                full = os.path.join(dirpath, fn)
                rel = os.path.relpath(full, ROOT)
                if is_ignored_file(rel):
                    continue
                scanned += 1
                is_html = fn.endswith(".html")
                in_backtick = False
                in_block_comment = False

                with open(full, "r", encoding="utf-8", errors="replace") as fh:
                    for lineno, raw_line in enumerate(fh, 1):
                        stripped = raw_line.strip()

                        if is_html:
                            if stripped.startswith("<!--"):
                                continue
                            # Scan visible HTML text & title/attribute strings across whole line
                            text_only = re.sub(r"<[^>]+>", " ", raw_line).strip()
                            if re.fullmatch(r"Pi|P4|p4", text_only or "") and not is_allowed(rel, text_only, raw_line):
                                violations.append(f"{rel}:{lineno}: [standalone HTML 'Pi'/'p4' text] {stripped[:120]}")
                                continue
                            scan_text(rel, text_only or raw_line.strip(), raw_line, lineno, violations)
                            continue

                        if not in_backtick:
                            if in_block_comment:
                                if "*/" in stripped:
                                    in_block_comment = False
                                continue
                            if stripped.startswith("/*"):
                                if "*/" not in stripped:
                                    in_block_comment = True
                                continue
                            if stripped.startswith("//"):
                                continue

                        # 1. Exact display-label check (e.g., MsgPi: staticMsg("Pi"))
                        if EXACT_PI_LABEL_RE.search(raw_line) and not is_allowed(rel, raw_line, raw_line):
                            violations.append(f"{rel}:{lineno}: [exact 'Pi' display label] {stripped[:120]}")
                            continue

                        # 2. Track multiline backtick blocks (Go raw strings & JS/TS template strings)
                        prev_in_backtick = in_backtick
                        in_backtick, bt_segments = strip_backtick_toggle(raw_line, in_backtick)
                        found_bt = False
                        for seg in bt_segments:
                            if scan_text(rel, seg, raw_line, lineno, violations):
                                found_bt = True
                                break
                        if found_bt or prev_in_backtick:
                            continue

                        # 3. Single-line quoted string literals
                        for m in STRING_LITERAL_RE.finditer(raw_line):
                            lit = m.group(0)
                            if scan_text(rel, lit[1:-1], raw_line, lineno, violations):
                                break

    if violations:
        print(f"branding-check FAIL ({len(violations)} violation(s) across {scanned} files):", file=sys.stderr)
        for v in violations:
            print(f"  {v}", file=sys.stderr)
        return 1

    print(f"branding-check PASS ({scanned} files scanned, 0 Pi/p4 branding leaks)")
    return 0


if __name__ == "__main__":
    sys.exit(main())
