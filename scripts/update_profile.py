#!/usr/bin/env python3
"""Fetch live GitHub GraphQL data for aerosstube and regenerate Pixel Diorama profile SVGs."""

import json
import os
import sys
import urllib.request
import xml.etree.ElementTree as ET
from html import escape
from pathlib import Path

USERNAME = os.environ.get("GITHUB_USERNAME", "aerosstube")
TOKEN = os.environ.get("GITHUB_TOKEN", "")
ROOT = Path(__file__).resolve().parent.parent
ASSETS = ROOT / "assets"

FONT_MONO = "ui-monospace,SFMono-Regular,'SF Mono',Menlo,Consolas,monospace"
FONT_SANS = "-apple-system,BlinkMacSystemFont,'Segoe UI',Helvetica,Arial,sans-serif"

BG_OUTER = "#161925"
BG_INNER = "#1d2233"
BG_SLOT = "#121520"
BORDER = "#343d58"
BORDER_HI = "#4a567a"
CREAM = "#f4efe6"
MUTED = "#9aa5be"
DIM = "#75809c"
AMBER = "#f6ae2d"
CYAN = "#38bdf8"
TERRA = "#e86a58"
MINT = "#52b788"
WOOD_TOP = "#6b442a"
WOOD_MID = "#4e301d"
WOOD_DARK = "#2d1a0f"

GRAPHQL_QUERY = """
query($login: String!) {
  user(login: $login) {
    repositories(first: 30, ownerAffiliations: OWNER, isFork: false, privacy: PUBLIC) {
      nodes {
        name
        description
        stargazerCount
        pushedAt
        primaryLanguage { name }
        languages(first: 10, orderBy: {field: SIZE, direction: DESC}) {
          edges { size node { name } }
        }
        releases(first: 10, orderBy: {field: CREATED_AT, direction: DESC}) {
          totalCount
          nodes { tagName isDraft isPrerelease publishedAt }
        }
      }
    }
    contributionsCollection {
      totalCommitContributions
      totalPullRequestContributions
      contributionCalendar {
        totalContributions
        weeks {
          contributionDays { contributionCount weekday }
        }
      }
    }
  }
}
"""


def fetch_github_data():
    if not TOKEN:
        raise RuntimeError("GITHUB_TOKEN is required for GraphQL API")
    payload = json.dumps({"query": GRAPHQL_QUERY, "variables": {"login": USERNAME}}).encode("utf-8")
    req = urllib.request.Request(
        "https://api.github.com/graphql",
        data=payload,
        headers={
            "Authorization": f"Bearer {TOKEN}",
            "Content-Type": "application/json",
            "User-Agent": f"{USERNAME}-profile-updater",
        },
        method="POST",
    )
    with urllib.request.urlopen(req, timeout=20) as resp:
        data = json.loads(resp.read().decode("utf-8"))
    if "errors" in data:
        raise RuntimeError(f"GraphQL errors: {data['errors']}")
    return data["data"]["user"]


def stepped_frame(w: int, h: int, fill: str = BG_OUTER, stroke: str = BORDER, rivets: bool = True) -> str:
    n = 4
    pts = f"{n},1 {w-n},1 {w-n},{n} {w-1},{n} {w-1},{h-n} {w-n},{h-n} {w-n},{h-1} {n},{h-1} {n},{h-n} 1,{h-n} 1,{n} {n},{n}"
    riv = ""
    if rivets:
        for rx, ry in ((8, 8), (w - 11, 8), (8, h - 11), (w - 11, h - 11)):
            riv += f'<rect x="{rx}" y="{ry}" width="3" height="3" fill="{AMBER}" opacity="0.75"/>'
    return f'<polygon points="{pts}" fill="{fill}" stroke="{stroke}" stroke-width="1.5"/>{riv}'


def pixel_star(x: int, y: int, s: int = 2, col: str = AMBER) -> str:
    pattern = [
        "...X...",
        "...X...",
        ".XXXXX.",
        "..XXX..",
        "..X.X..",
        ".X...X.",
    ]
    out = []
    for r, row in enumerate(pattern):
        for c, ch in enumerate(row):
            if ch == "X":
                out.append(f'<rect x="{x + c*s}" y="{y + r*s}" width="{s}" height="{s}" fill="{col}"/>')
    return "".join(out)


def sprite_phencord(ox: int, oy: int, s: int = 3) -> str:
    grid = [
        "....OOOO....",
        "..OOAAAOO...",
        ".OAACCCCAAO.",
        ".OACWWWWCAO.",
        ".OACW..WCAO.",
        ".OACW..WCAO.",
        ".OACWWWWCAO.",
        "..OACCCCAAO.",
        "..OOAAAAOO..",
        "...OOAAOO...",
        "....OOOO....",
        ".....OO.....",
    ]
    cmap = {"O": "#993629", "A": TERRA, "C": AMBER, "W": CREAM}
    out = [f'<rect x="{ox-6}" y="{oy-6}" width="{12*s+12}" height="{12*s+12}" fill="{BG_SLOT}" stroke="{BORDER}" stroke-width="1.5"/>']
    for r, row in enumerate(grid):
        for c, ch in enumerate(row):
            if ch in cmap:
                out.append(f'<rect x="{ox+c*s}" y="{oy+r*s}" width="{s}" height="{s}" fill="{cmap[ch]}"/>')
    return "".join(out)


def sprite_mirix(ox: int, oy: int, s: int = 3) -> str:
    grid = [
        "CCCCCCCCCCCC",
        "CR.Y.M.....C",
        "CCCCCCCCCCCC",
        "C..........C",
        "C.....AA...C",
        "C....AA....C",
        "C...AA.....C",
        "C..YYYY....C",
        "C.YYYYYY...C",
        "C.Y.YY.Y...C",
        "C..........C",
        "CCCCCCCCCCCC",
    ]
    cmap = {"C": CYAN, "R": TERRA, "Y": AMBER, "M": MINT, "A": "#b57445"}
    out = [f'<rect x="{ox-6}" y="{oy-6}" width="{12*s+12}" height="{12*s+12}" fill="{BG_SLOT}" stroke="{BORDER}" stroke-width="1.5"/>']
    for r, row in enumerate(grid):
        for c, ch in enumerate(row):
            if ch in cmap:
                out.append(f'<rect x="{ox+c*s}" y="{oy+r*s}" width="{s}" height="{s}" fill="{cmap[ch]}"/>')
    return "".join(out)


def sprite_kodik(ox: int, oy: int, s: int = 3) -> str:
    grid = [
        "..M......M..",
        "...M....M...",
        ".MMMMMMMMMM.",
        "M..........M",
        "M...WW.....M",
        "M...WWWW...M",
        "M...WWWWW..M",
        "M...WWWW...M",
        "M...WW.....M",
        "M..........M",
        ".MMMMMMMMMM.",
        "..M......M..",
    ]
    cmap = {"M": MINT, "W": CREAM}
    out = [f'<rect x="{ox-6}" y="{oy-6}" width="{12*s+12}" height="{12*s+12}" fill="{BG_SLOT}" stroke="{BORDER}" stroke-width="1.5"/>']
    for r, row in enumerate(grid):
        for c, ch in enumerate(row):
            if ch in cmap:
                out.append(f'<rect x="{ox+c*s}" y="{oy+r*s}" width="{s}" height="{s}" fill="{cmap[ch]}"/>')
    return "".join(out)


def latest_stable_release(repo_node):
    nodes = [r for r in repo_node["releases"]["nodes"] if not r.get("isDraft")]
    stable = [r for r in nodes if not r.get("isPrerelease") and "nightly" not in r["tagName"].lower()]
    chosen = stable[0] if stable else (nodes[0] if nodes else None)
    if not chosen:
        return "", (repo_node.get("pushedAt") or "")[:10]
    tag = chosen["tagName"]
    if len(tag) > 14:
        tag = tag.split("-")[0]
    date_str = (chosen.get("publishedAt") or repo_node.get("pushedAt") or "")[:10]
    return tag, date_str


def build_cart_phencord(version: str, stars: int, date_str: str) -> str:
    w, h = 760, 146
    vw = max(54, int(len(version) * 7.4 + 16)) if version else 0
    v_badge = (
        f'<rect x="192" y="25" width="{vw}" height="21" fill="{BG_SLOT}" stroke="{AMBER}" stroke-width="1.2"/>'
        f'<text x="{192 + vw/2:.0f}" y="39" text-anchor="middle" fill="{AMBER}" font-family="{FONT_MONO}" font-size="11" font-weight="700">{escape(version)}</text>'
    ) if version else ""
    lang_x = 192 + vw + 8 if version else 192
    star_txt = str(stars)
    star_x = 712 - max(0, (len(star_txt) - 1) * 9)
    return f'''<svg xmlns="http://www.w3.org/2000/svg" width="{w}" height="{h}" viewBox="0 0 {w} {h}" fill="none">
  {stepped_frame(w, h - 14, BG_INNER, BORDER_HI, rivets=False)}
  <rect x="86" y="14" width="654" height="4" fill="{TERRA}"/>
  <rect x="10" y="24" width="8" height="3" fill="{BORDER_HI}"/>
  <rect x="10" y="34" width="8" height="3" fill="{BORDER_HI}"/>
  <rect x="10" y="44" width="8" height="3" fill="{BORDER_HI}"/>
  <rect x="10" y="54" width="8" height="3" fill="{BORDER_HI}"/>

  {sprite_phencord(34, 30, 3)}

  <text x="86" y="42" fill="{CREAM}" font-family="{FONT_MONO}" font-size="19" font-weight="800">phencord</text>
  {v_badge}
  <rect x="{lang_x}" y="25" width="46" height="21" fill="#2b191a" stroke="{TERRA}" stroke-width="1.2"/>
  <text x="{lang_x + 23}" y="39" text-anchor="middle" fill="{TERRA}" font-family="{FONT_MONO}" font-size="11" font-weight="700">Rust</text>

  {pixel_star(star_x - 20, 28, 2, AMBER)}
  <text x="{star_x}" y="40" fill="{AMBER}" font-family="{FONT_MONO}" font-size="14" font-weight="800">{star_txt}</text>

  <text x="86" y="70" fill="#d8e0ef" font-family="{FONT_SANS}" font-size="13.5">Native Rust mod loader for Discord Phoenix with 180 built-in Vencord plugins</text>
  <text x="86" y="90" fill="{MUTED}" font-family="{FONT_SANS}" font-size="12.5">Custom .theme.css support and cross-platform GUI installer</text>

  <text x="86" y="116" fill="{DIM}" font-family="{FONT_MONO}" font-size="11">CARTRIDGE 01 · FLAGSHIP</text>
  <text x="740" y="116" text-anchor="end" fill="{MUTED}" font-family="{FONT_MONO}" font-size="11">UPDATED {escape(date_str)}</text>

  <rect x="0" y="{h-12}" width="{w}" height="4" fill="{WOOD_TOP}"/>
  <rect x="0" y="{h-8}" width="{w}" height="4" fill="{WOOD_MID}"/>
  <rect x="0" y="{h-4}" width="{w}" height="4" fill="{WOOD_DARK}"/>
  <rect x="28" y="{h-4}" width="18" height="4" fill="#1a0e08"/>
  <rect x="{w-46}" y="{h-4}" width="18" height="4" fill="#1a0e08"/>
</svg>'''


def build_cart_half(name: str, version: str, lang: str, accent: str, lang_bg: str, desc1: str, desc2: str, stars: int, date_str: str, sprite_fn, slot_num: str) -> str:
    w, h = 374, 150
    badge_x = 84
    badges = ""
    if version:
        vw = int(len(version) * 7.2 + 16)
        badges += (
            f'<rect x="{badge_x}" y="47" width="{vw}" height="20" fill="{BG_SLOT}" stroke="{AMBER}" stroke-width="1.2"/>'
            f'<text x="{badge_x + vw/2:.0f}" y="60.5" text-anchor="middle" fill="{AMBER}" font-family="{FONT_MONO}" font-size="10.5" font-weight="700">{escape(version)}</text>'
        )
        badge_x += vw + 7
    lw = int(len(lang) * 7.2 + 18)
    badges += (
        f'<rect x="{badge_x}" y="47" width="{lw}" height="20" fill="{lang_bg}" stroke="{accent}" stroke-width="1.2"/>'
        f'<text x="{badge_x + lw/2:.0f}" y="60.5" text-anchor="middle" fill="{accent}" font-family="{FONT_MONO}" font-size="10.5" font-weight="700">{escape(lang)}</text>'
    )

    star_svg = ""
    if stars > 0:
        stxt = str(stars)
        sx = 340 - max(0, (len(stxt) - 1) * 9)
        star_svg = pixel_star(sx - 20, 22, 2, AMBER) + f'<text x="{sx}" y="34" fill="{AMBER}" font-family="{FONT_MONO}" font-size="13.5" font-weight="800">{stxt}</text>'

    return f'''<svg xmlns="http://www.w3.org/2000/svg" width="{w}" height="{h}" viewBox="0 0 {w} {h}" fill="none">
  {stepped_frame(w, h - 12, BG_INNER, BORDER_HI, rivets=False)}
  <rect x="16" y="10" width="{w - 32}" height="3.5" fill="{accent}"/>

  {sprite_fn(24, 28, 3)}

  <text x="84" y="37" fill="{CREAM}" font-family="{FONT_MONO}" font-size="16" font-weight="800">{escape(name)}</text>
  {badges}
  {star_svg}

  <text x="18" y="92" fill="#d8e0ef" font-family="{FONT_SANS}" font-size="12.5">{escape(desc1)}</text>
  <text x="18" y="109" fill="{MUTED}" font-family="{FONT_SANS}" font-size="12">{escape(desc2)}</text>

  <text x="18" y="128" fill="{DIM}" font-family="{FONT_MONO}" font-size="10">SLOT {slot_num}</text>
  <text x="{w - 18}" y="128" text-anchor="end" fill="{MUTED}" font-family="{FONT_MONO}" font-size="10.5">{escape(date_str)}</text>

  <rect x="0" y="{h-10}" width="{w}" height="4" fill="{WOOD_TOP}"/>
  <rect x="0" y="{h-6}" width="{w}" height="3" fill="{WOOD_MID}"/>
  <rect x="0" y="{h-3}" width="{w}" height="3" fill="{WOOD_DARK}"/>
</svg>'''


def build_stats_svg(contribs: int, commits: int, prs: int, releases: int, repos_count: int, stars_total: int, weekdays: list, top_langs: list, other_detail: str) -> str:
    w, h = 760, 404
    max_v = max((v for _, v in weekdays), default=1) or 1
    peak_day, peak_val = max(weekdays, key=lambda kv: kv[1])
    base_y = 330

    bar_svg = []
    for i, (d, val) in enumerate(weekdays):
        bx = 52 + i * 60
        is_peak = (val == peak_val and val > 0)
        col = AMBER if is_peak else CYAN
        n_bricks = max(1, round((val / max_v) * 10)) if val > 0 else 0
        bricks = []
        for b in range(n_bricks):
            by = base_y - (b + 1) * 11
            bricks.append(
                f'<rect x="{bx}" y="{by}" width="34" height="9" fill="{col}"/>'
                f'<rect x="{bx}" y="{by}" width="34" height="2" fill="#ffffff" opacity="0.22"/>'
                f'<rect x="{bx}" y="{by+7}" width="34" height="2" fill="#000000" opacity="0.25"/>'
            )
        if n_bricks == 0:
            bricks.append(f'<rect x="{bx}" y="{base_y - 3}" width="34" height="3" fill="#3a435e"/>')
        top_y = base_y - n_bricks * 11

        crown = ""
        val_y = top_y - 8
        if is_peak:
            cx, cy = bx + 5, top_y - 18
            crown = (
                f'<rect x="{cx}" y="{cy+8}" width="24" height="5" fill="{AMBER}"/>'
                f'<rect x="{cx}" y="{cy+2}" width="4" height="6" fill="{AMBER}"/>'
                f'<rect x="{cx+10}" y="{cy}" width="4" height="8" fill="{AMBER}"/>'
                f'<rect x="{cx+20}" y="{cy+2}" width="4" height="6" fill="{AMBER}"/>'
                f'<rect x="{cx+4}" y="{cy+5}" width="6" height="3" fill="{TERRA}"/>'
                f'<rect x="{cx+14}" y="{cy+5}" width="6" height="3" fill="{TERRA}"/>'
                f'<rect x="{cx+11}" y="{cy+9}" width="2" height="2" fill="{CYAN}"/>'
            )
            val_y = top_y - 24

        bar_svg.append(
            f'<g>{"".join(bricks)}{crown}'
            f'<text x="{bx+17}" y="{val_y}" text-anchor="middle" fill="{col if val > 0 else DIM}" font-family="{FONT_MONO}" font-size="12" font-weight="800">{val}</text></g>'
            f'<text x="{bx+17}" y="352" text-anchor="middle" fill="{AMBER if is_peak else MUTED}" font-family="{FONT_MONO}" font-size="11" font-weight="700">{d}</text>'
        )

    # Segmented language bar (width 198 inside 202 box)
    lang_colors = [TERRA, CYAN, MINT]
    bar_x = 520.0
    total_bar_w = 198.0
    seg_rects = []
    legend_rows = []
    for idx, (lname, lpct) in enumerate(top_langs):
        col = lang_colors[idx % len(lang_colors)]
        sw = max(3.0, total_bar_w * (lpct / 100.0))
        if idx == len(top_langs) - 1:
            sw = max(3.0, (520.0 + total_bar_w) - bar_x)
        seg_rects.append(f'<rect x="{bar_x:.1f}" y="188" width="{max(1.0, sw - 1.5):.1f}" height="14" fill="{col}"/>')
        if idx == 0:
            seg_rects.append(f'<rect x="{bar_x:.1f}" y="188" width="{max(1.0, sw - 1.5):.1f}" height="3" fill="#ffffff" opacity="0.2"/>')
        bar_x += sw
        ly = 224 + idx * 28
        legend_rows.append(
            f'<rect x="518" y="{ly}" width="10" height="10" fill="{col}"/>'
            f'<text x="536" y="{ly+9}" fill="{CREAM}" font-family="{FONT_MONO}" font-size="12.5" font-weight="700">{escape(lname)}</text>'
            f'<text x="720" y="{ly+9}" text-anchor="end" fill="{col}" font-family="{FONT_MONO}" font-size="12.5" font-weight="700">{lpct:.1f}%</text>'
        )

    star_word = "star" if stars_total == 1 else "stars"
    repo_word = "repo" if repos_count == 1 else "repos"
    wd_sum = sum(v for _, v in weekdays)

    return f'''<svg xmlns="http://www.w3.org/2000/svg" width="{w}" height="{h}" viewBox="0 0 {w} {h}" fill="none">
  {stepped_frame(w, h, BG_OUTER, BORDER, rivets=True)}

  <rect x="24" y="21" width="10" height="10" fill="{AMBER}"/>
  <rect x="26" y="23" width="6" height="6" fill="{BG_OUTER}"/>
  <rect x="28" y="25" width="2" height="2" fill="{AMBER}"/>
  <text x="44" y="30" fill="{CREAM}" font-family="{FONT_MONO}" font-size="13" font-weight="800">TELEMETRY HUD</text>
  <text x="164" y="30" fill="{DIM}" font-family="{FONT_MONO}" font-size="12">/ 12-MONTH LIVE LOG</text>
  <text x="736" y="30" text-anchor="end" fill="{MUTED}" font-family="{FONT_MONO}" font-size="11.5">AUTO-UPDATED VIA ACTIONS</text>
  <line x1="20" y1="44" x2="740" y2="44" stroke="{BORDER}"/>

  <g transform="translate(24, 58)">
    <rect x="0" y="0" width="168" height="68" fill="{BG_INNER}" stroke="{BORDER_HI}" stroke-width="1.5"/>
    <rect x="2" y="2" width="164" height="3" fill="{AMBER}"/>
    <text x="84" y="38" text-anchor="middle" fill="{AMBER}" font-family="{FONT_MONO}" font-size="26" font-weight="800">{contribs}</text>
    <text x="84" y="56" text-anchor="middle" fill="{MUTED}" font-family="{FONT_MONO}" font-size="10.5" font-weight="700">CONTRIBUTIONS</text>

    <rect x="181" y="0" width="168" height="68" fill="{BG_INNER}" stroke="{BORDER}" stroke-width="1.5"/>
    <text x="265" y="38" text-anchor="middle" fill="{CREAM}" font-family="{FONT_MONO}" font-size="26" font-weight="800">{commits}</text>
    <text x="265" y="56" text-anchor="middle" fill="{MUTED}" font-family="{FONT_MONO}" font-size="10.5" font-weight="700">COMMITS</text>

    <rect x="362" y="0" width="168" height="68" fill="{BG_INNER}" stroke="{BORDER}" stroke-width="1.5"/>
    <text x="446" y="38" text-anchor="middle" fill="{CREAM}" font-family="{FONT_MONO}" font-size="26" font-weight="800">{prs}</text>
    <text x="446" y="56" text-anchor="middle" fill="{MUTED}" font-family="{FONT_MONO}" font-size="10.5" font-weight="700">PULL REQUESTS</text>

    <rect x="543" y="0" width="168" height="68" fill="{BG_INNER}" stroke="{BORDER}" stroke-width="1.5"/>
    <text x="627" y="38" text-anchor="middle" fill="{CREAM}" font-family="{FONT_MONO}" font-size="26" font-weight="800">{releases}</text>
    <text x="627" y="56" text-anchor="middle" fill="{MUTED}" font-family="{FONT_MONO}" font-size="10.5" font-weight="700">RELEASES</text>
  </g>

  <rect x="24" y="142" width="464" height="228" fill="{BG_SLOT}" stroke="{BORDER}" stroke-width="1.5"/>
  <text x="40" y="166" fill="{CREAM}" font-family="{FONT_MONO}" font-size="12.5" font-weight="800">WEEKDAY ACTIVITY</text>
  <text x="472" y="166" text-anchor="end" fill="{AMBER}" font-family="{FONT_MONO}" font-size="11.5" font-weight="700">PEAK: {peak_day} {peak_val}</text>

  <line x1="40" y1="220" x2="472" y2="220" stroke="#232a3e" stroke-dasharray="3 4"/>
  <line x1="40" y1="275" x2="472" y2="275" stroke="#232a3e" stroke-dasharray="3 4"/>
  <line x1="40" y1="330" x2="472" y2="330" stroke="{BORDER}"/>
  {"".join(bar_svg)}

  <rect x="502" y="142" width="234" height="228" fill="{BG_SLOT}" stroke="{BORDER}" stroke-width="1.5"/>
  <text x="518" y="166" fill="{CREAM}" font-family="{FONT_MONO}" font-size="12.5" font-weight="800">LANGUAGE MIX</text>
  <text x="720" y="166" text-anchor="end" fill="{DIM}" font-family="{FONT_MONO}" font-size="11">100%</text>

  <rect x="518" y="186" width="202" height="18" fill="{BG_INNER}" stroke="{BORDER_HI}" stroke-width="1.2"/>
  {"".join(seg_rects)}
  {"".join(legend_rows)}

  <text x="518" y="313" fill="{DIM}" font-family="{FONT_MONO}" font-size="10">{escape(other_detail)}</text>
  <line x1="518" y1="328" x2="720" y2="328" stroke="{BORDER}"/>
  <text x="518" y="352" fill="{MUTED}" font-family="{FONT_MONO}" font-size="11.5">{repos_count} public {repo_word}</text>
  {pixel_star(646, 341, 2, AMBER)}
  <text x="666" y="352" fill="{AMBER}" font-family="{FONT_MONO}" font-size="11.5" font-weight="700">{stars_total} {star_word}</text>

  <text x="24" y="391" fill="{DIM}" font-family="{FONT_MONO}" font-size="10.5">Click any cartridge above to open its repo on GitHub.</text>
  <text x="736" y="391" text-anchor="end" fill="{DIM}" font-family="{FONT_MONO}" font-size="10.5">MON-SUN SUM: {wd_sum}</text>
</svg>'''


def write_validated(path: Path, svg_text: str):
    ET.fromstring(svg_text.encode("utf-8"))
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(svg_text, encoding="utf-8")
    print(f"Updated {path.name} ({len(svg_text)} bytes)")


def main() -> int:
    user = fetch_github_data()
    repos = [r for r in user["repositories"]["nodes"] if r["name"].lower() != USERNAME.lower()]
    by_name = {r["name"]: r for r in repos}

    cc = user["contributionsCollection"]
    cal = cc["contributionCalendar"]
    contribs = int(cal["totalContributions"])
    commits = int(cc["totalCommitContributions"])
    prs = int(cc["totalPullRequestContributions"])
    total_releases = sum(int(r["releases"]["totalCount"]) for r in repos)
    total_stars = sum(int(r["stargazerCount"]) for r in repos)

    # Weekdays: GitHub weekday 0=Sun, 1=Mon .. 6=Sat -> display Mon..Sun
    raw_wd = [0] * 7
    for w in cal["weeks"]:
        for d in w["contributionDays"]:
            raw_wd[int(d["weekday"])] += int(d["contributionCount"])
    weekdays = [
        ("MON", raw_wd[1]), ("TUE", raw_wd[2]), ("WED", raw_wd[3]),
        ("THU", raw_wd[4]), ("FRI", raw_wd[5]), ("SAT", raw_wd[6]), ("SUN", raw_wd[0]),
    ]

    # Languages
    lang_bytes = {}
    for r in repos:
        for edge in r["languages"]["edges"]:
            n = edge["node"]["name"]
            lang_bytes[n] = lang_bytes.get(n, 0) + int(edge["size"])
    tot_b = sum(lang_bytes.values()) or 1
    ranked = sorted(((k, v * 100.0 / tot_b) for k, v in lang_bytes.items()), key=lambda x: -x[1])
    if len(ranked) >= 3:
        top2 = [(ranked[0][0], round(ranked[0][1], 1)), (ranked[1][0], round(ranked[1][1], 1))]
        other_pct = max(0.1, round(100.0 - top2[0][1] - top2[1][1], 1))
        top_langs = top2 + [("Other", other_pct)]
        third_name, third_pct = ranked[2][0], round(ranked[2][1], 1)
        rest_pct = max(0.0, round(other_pct - third_pct, 1))
        short_third = "TS" if third_name == "TypeScript" else third_name
        other_detail = f"{short_third} {third_pct:.1f}% / Shell & other {rest_pct:.1f}%"
    else:
        top_langs = [(k, round(p, 1)) for k, p in ranked] or [("Rust", 100.0)]
        other_detail = "Public repositories"

    # Update cartridges
    if "phencord" in by_name:
        r = by_name["phencord"]
        ver, dt = latest_stable_release(r)
        write_validated(ASSETS / "cart-phencord.svg", build_cart_phencord(ver, int(r["stargazerCount"]), dt))

    if "mirix-cleaner" in by_name:
        r = by_name["mirix-cleaner"]
        ver, dt = latest_stable_release(r)
        write_validated(
            ASSETS / "cart-mirix.svg",
            build_cart_half(
                "mirix-cleaner", ver, "SwiftUI", CYAN, "#132638",
                "Native macOS SwiftUI GUI for Mole CLI",
                "Cleaner, disk analyzer & live monitor",
                int(r["stargazerCount"]), dt, sprite_mirix, "02",
            ),
        )

    if "anime-kodik-parser" in by_name:
        r = by_name["anime-kodik-parser"]
        ver, dt = latest_stable_release(r)
        write_validated(
            ASSETS / "cart-kodik.svg",
            build_cart_half(
                "anime-kodik-parser", ver, "TypeScript", MINT, "#132924",
                "Lightweight parser for Kodik anime feeds",
                "Typed extraction & catalog utilities",
                int(r["stargazerCount"]), dt, sprite_kodik, "03",
            ),
        )

    write_validated(
        ASSETS / "indie-stats.svg",
        build_stats_svg(contribs, commits, prs, total_releases, len(repos), total_stars, weekdays, top_langs, other_detail),
    )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
