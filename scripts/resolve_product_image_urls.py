#!/usr/bin/env python3
"""Resolve a Wikimedia Commons image URL for each catalog SKU.

Writes data/product-image-urls.json. The import script copies those URLs
into MongoDB. This script does not download the image files.
"""

from __future__ import annotations

import csv
import json
import re
import sys
import time
import urllib.error
import urllib.parse
import urllib.request
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
CSV_PATH = ROOT / "data" / "Code Challenge E-Commerce.csv"
CREDITS_PATH = ROOT / "data" / "product-image-credits.json"
OUT_PATH = ROOT / "data" / "product-image-urls.json"

TAG_RE = re.compile(r"(?i)<[^>]*>")
SCRIPT_RE = re.compile(r"(?i)<\s*script|javascript:|onerror\s*=|onload\s*=")
SKIP_TITLE = (
    "logo",
    "icon",
    "flag of",
    "coat of arms",
    "map of",
    "diagram",
    "signature",
    "locator",
    "wordmark",
    "pictogram",
    "symbol",
    "svg",
    "lca",
    "poster",
    "infographic",
    "chart",
    "life cycle",
    "life-cycle",
    "human skin",
)
USER_AGENT = "MarketForgeCatalog/1.0 (local product catalog; educational)"
QUERY_OVERRIDE = {
    "CI-001": "leather wallet",
    "QI-001": "hardcover book",
    "SQL-001": "board game",
    "MB-001": "gift box",
    "GC-025": "gift card",
    "XS-001": "electronics gadget",
    "TS-041": "black cotton t-shirt",
    "CK-009": "cookbook cover",
    "EO-030": "essential oil bottles",
    "RR-025": "foam roller",
    "UC-003": "usb-c cable",
    "JR-022": "jump rope",
    "SD-004": "standing desk",
    "LS-039": "led strip lights",
    "NB-100": "paper notebook",
}


def dangerous(text: str) -> bool:
    return bool(SCRIPT_RE.search(text) or TAG_RE.search(text))


def clean_text(text: str) -> str:
    return TAG_RE.sub("", text).strip()


def accepted_rows(path: Path) -> list[tuple[str, str, str]]:
    seen: dict[str, int] = {}
    rows: list[tuple[str, str, str]] = []
    with path.open(newline="", encoding="utf-8") as fh:
        for row in csv.DictReader(fh):
            name = (row.get("name") or "").strip()
            sku = (row.get("sku") or "").strip()
            description = (row.get("description") or "").strip()
            category = (row.get("category") or "").strip()
            price_raw = (row.get("price") or "").strip()
            stock_raw = (row.get("stock") or "").strip()
            weight_raw = (row.get("weight_kg") or "").strip()
            if not any([name, sku, description, category, price_raw, stock_raw, weight_raw]):
                continue
            if dangerous(name) or dangerous(description):
                continue
            name = clean_text(name)
            category = clean_text(category) or "Uncategorized"
            if not sku or not name or sku in seen:
                continue
            price = price_raw.replace("$", "").replace(",", "").strip()
            if not price or price.lower() == "free" or any(c.isalpha() for c in price):
                continue
            try:
                if float(price) < 0 or int(stock_raw) < 0:
                    continue
                if weight_raw and float(weight_raw) < 0:
                    continue
            except ValueError:
                continue
            seen[sku] = 1
            rows.append((sku, name, category))
    return rows


def fetch(url: str, timeout: int) -> bytes:
    delay = 8
    for attempt in range(5):
        req = urllib.request.Request(url, headers={"User-Agent": USER_AGENT})
        try:
            with urllib.request.urlopen(req, timeout=timeout) as res:
                return res.read()
        except urllib.error.HTTPError as err:
            if err.code != 429 or attempt == 4:
                raise
            print(f"rate limited, waiting {delay}s", flush=True)
            time.sleep(delay)
            delay *= 2
    raise RuntimeError("unreachable")


def meta_from(info: dict, title: str) -> dict:
    meta = info.get("extmetadata") or {}
    thumb = (info.get("thumburl") or info.get("url") or "").split("?")[0]
    return {
        "url": thumb,
        "title": title,
        "source": "https://commons.wikimedia.org/wiki/" + urllib.parse.quote(title.replace(" ", "_")),
        "license": ((meta.get("LicenseShortName") or {}).get("value") or "").strip(),
        "artist": re.sub(r"<[^>]+>", "", ((meta.get("Artist") or {}).get("value") or "")).strip(),
    }


def imageinfo(titles: list[str]) -> dict[str, dict]:
    found: dict[str, dict] = {}
    for start in range(0, len(titles), 20):
        chunk = titles[start : start + 20]
        params = urllib.parse.urlencode(
            {
                "action": "query",
                "format": "json",
                "titles": "|".join(chunk),
                "prop": "imageinfo",
                "iiprop": "url|mime|extmetadata",
                "iiurlwidth": "800",
            }
        )
        data = json.loads(fetch("https://commons.wikimedia.org/w/api.php?" + params, 40))
        for page in (data.get("query") or {}).get("pages", {}).values():
            title = page.get("title") or ""
            info = (page.get("imageinfo") or [None])[0]
            if not title or not info or not info.get("thumburl"):
                continue
            found[title] = meta_from(info, title)
        time.sleep(1.2)
    return found


def search(query: str) -> dict | None:
    params = urllib.parse.urlencode(
        {
            "action": "query",
            "format": "json",
            "generator": "search",
            "gsrsearch": f"filetype:bitmap {query}",
            "gsrlimit": "8",
            "gsrnamespace": "6",
            "prop": "imageinfo",
            "iiprop": "url|mime|extmetadata",
            "iiurlwidth": "800",
        }
    )
    data = json.loads(fetch("https://commons.wikimedia.org/w/api.php?" + params, 40))
    query_words = re.findall(r"[a-z0-9]{4,}", query.lower())
    best: tuple[int, dict] | None = None
    for page in ((data.get("query") or {}).get("pages") or {}).values():
        title = page.get("title") or ""
        low = title.lower()
        if any(word in low for word in SKIP_TITLE):
            continue
        info = (page.get("imageinfo") or [None])[0]
        if not info or info.get("mime") not in {"image/jpeg", "image/png", "image/webp"}:
            continue
        if not info.get("thumburl"):
            continue
        overlap = sum(1 for word in query_words if word in low)
        if best is None or overlap > best[0]:
            best = (overlap, meta_from(info, title))
    return best[1] if best else None


EXTRA_TITLES = {
    "SD-004": "File:Dmitri Mendeleev's standing desk.jpg",
    "TS-041": "File:Man's cotton T-shirt; White, man's size XL, short sleeved, crew neck; Printed in black on front, \"LAMAR BATHS\"; white label in (ff3e4ffa-9455-47e5-8f56-571af5426102).jpg",
    "UC-003": "File:Bad USB-C cable.agr.jpg",
    "CK-009": "File:Cookbook cover of Sephardi.jpg",
    "JR-022": "File:Jump Rope Field.jpg",
    "EO-030": "File:\"15 - ITALY - crema viso con oli essenziali naturali - face cream with essential oil ecobio spignatto fai da te.jpg",
    "RB-018": "File:Back-flyes-with-resistance-bands-1.png",
    "GH-035": "File:Garden hose.jpg",
    "SC-031": "File:Amen scented candle and mushrooms packaging.jpg",
    "MP-044": "File:Mechanical Pencils 2019.jpg",
    "HB-002": "File:2018-01-01 (212) McKinley Hiking boots.jpg",
    "SQL-001": "File:Board Game Timeline.png",
    "PB-016": "File:Aukey Portable Battery Charger 4 2019-05-06.jpg",
    "WB-033": "File:A bottle of cold water with droplets.jpg",
    "TM-029": "File:16oz travel mug.jpg",
    "BG-017": "File:Board Game Timeline.png",
    "DS-026": "File:A close-up view of a set of heavy dumbbells.jpg",
    "LS-040": "File:Dell laptop on a stand in a museum.jpg",
    "SK-007": "File:Electric Skateboard.png",
    "FC-037": "File:Face Cream - AlterNightFest 001.jpg",
    "CS-020": "File:ChessStartingPosition.jpg",
    "RB-036": "File:Beach-cleanup-reusable-bags-no-plastic-bags-by-ocean-blue-project.jpg",
    "PZ-024": "File:Puzzle nature.jpg",
    "HC-043": "File:DUFT & DOFT hand creams.jpg",
    "WE-023": "File:ActiveSound wireless earbuds by Hykker (POJM200483).jpg",
    "DO-011": "File:Drawing, Design for Desk Organizer in Plan and Elevation, 1900–05 (CH 18684163).jpg",
    "MB-001": "File:\"Chanel Gift Box\" 2018, Belgian Black, and White Carrara Marble.jpg",
    "PC-001": "File:Clear phone case.jpg",
    "GK-088": "File:Xbox One gamepads, gaming keyboard and mouse.jpg",
}


def known_titles() -> dict[str, str]:
    titles: dict[str, str] = dict(EXTRA_TITLES)
    if CREDITS_PATH.is_file():
        credits = json.loads(CREDITS_PATH.read_text(encoding="utf-8"))
        for sku, item in credits.items():
            title = (item.get("title") or "").strip()
            if title and not any(word in title.lower() for word in SKIP_TITLE):
                titles[sku] = title
    return titles


def search_query(sku: str, name: str, category: str) -> str:
    if sku in QUERY_OVERRIDE:
        return QUERY_OVERRIDE[sku]
    letters = re.sub(r"[^A-Za-z ]", " ", name).strip()
    return letters if len(letters) >= 3 else category


def main() -> int:
    products = accepted_rows(CSV_PATH)
    titles = known_titles()
    print(f"resolving {len(titles)} known files", flush=True)
    by_title = imageinfo(list(dict.fromkeys(titles.values())))
    urls: dict[str, dict] = {}
    failed: list[str] = []

    for sku, name, category in products:
        title = titles.get(sku)
        chosen = by_title.get(title) if title else None
        if not chosen or not chosen.get("url"):
            query = search_query(sku, name, category)
            try:
                chosen = search(query) or search(category)
            except Exception as err:
                print(f"FAIL {sku}: {err}", file=sys.stderr, flush=True)
                failed.append(sku)
                time.sleep(5)
                continue
            time.sleep(1.2)
        if not chosen or not chosen.get("url"):
            print(f"MISS {sku}", file=sys.stderr, flush=True)
            failed.append(sku)
            continue
        urls[sku] = {"sku": sku, "name": name, **chosen}
        print(f"OK {sku}: {chosen['title']}", flush=True)

    OUT_PATH.write_text(json.dumps(urls, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")
    print(f"\n{len(urls)} urls, {len(failed)} failed", flush=True)
    return 1 if failed else 0


if __name__ == "__main__":
    raise SystemExit(main())
