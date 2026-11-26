#!/usr/bin/env python3
"""Import challenge CSV products into MongoDB.

This is an ops script, not part of the Go API application.
"""

from __future__ import annotations

import argparse
import csv
import json
import re
import sys
import uuid
from datetime import datetime, timezone
from pathlib import Path

from pymongo import MongoClient

TAG_RE = re.compile(r"(?i)<[^>]*>")
SCRIPT_RE = re.compile(r"(?i)<\s*script|javascript:|onerror\s*=|onload\s*=")


def dangerous(text: str) -> bool:
    return bool(SCRIPT_RE.search(text) or TAG_RE.search(text))


def clean_text(text: str) -> str:
    return TAG_RE.sub("", text).strip()


def parse_price(raw: str) -> float:
    if not raw.strip():
        raise ValueError("missing price")
    cleaned = raw.replace("$", "").replace(",", "").strip()
    if cleaned.lower() == "free" or any(c.isalpha() for c in cleaned):
        raise ValueError(f"invalid price {raw!r}")
    value = float(cleaned)
    if value < 0:
        raise ValueError(f"invalid price {raw!r}")
    return value


def parse_stock(raw: str) -> int:
    if not raw.strip():
        raise ValueError("missing stock")
    value = int(raw.strip())
    if value < 0:
        raise ValueError(f"invalid stock {raw!r}")
    return value


def parse_reviews(raw: str) -> list[dict]:
    raw = raw.strip()
    if not raw:
        return []
    data = json.loads(raw)
    if not isinstance(data, list):
        raise ValueError("reviews must be a list")
    reviews = []
    for item in data:
        if not isinstance(item, dict):
            raise ValueError("invalid review")
        author = clean_text(str(item.get("author") or ""))
        comment = clean_text(str(item.get("comment") or ""))
        rating = int(item.get("rating"))
        if dangerous(author) or dangerous(comment):
            raise ValueError("unsafe review")
        if not author or not comment or rating < 1 or rating > 5:
            raise ValueError("invalid review")
        reviews.append({"author": author, "rating": rating, "comment": comment})
    return reviews


def parse_weight(raw: str) -> float:
    if not raw.strip():
        return 0.0
    value = float(raw.strip())
    if value < 0:
        raise ValueError(f"invalid weight_kg {raw!r}")
    return value


def load_image_urls(path: Path) -> dict[str, str]:
    if not path.is_file():
        return {}
    data = json.loads(path.read_text(encoding="utf-8"))
    urls: dict[str, str] = {}
    for sku, item in data.items():
        if isinstance(item, str) and item:
            urls[sku] = item
        elif isinstance(item, dict) and item.get("url"):
            urls[sku] = item["url"]
    return urls


def main() -> int:
    parser = argparse.ArgumentParser(description="Import ecommerce CSV into MongoDB")
    parser.add_argument("csv_path", nargs="?", default="data/Code Challenge E-Commerce.csv")
    parser.add_argument("--mongo-uri", default="mongodb://localhost:27017")
    parser.add_argument("--database", default="ecommerce")
    args = parser.parse_args()

    csv_path = Path(args.csv_path)
    if not csv_path.is_file():
        print(f"csv not found: {csv_path}", file=sys.stderr)
        return 1

    client = MongoClient(args.mongo_uri)
    col = client[args.database]["products"]
    col.create_index("sku", unique=True)
    image_urls = load_image_urls(csv_path.parent / "product-image-urls.json")

    accepted = updated = rejected = skipped = 0
    seen: dict[str, int] = {}

    with csv_path.open(newline="", encoding="utf-8") as fh:
        reader = csv.DictReader(fh)
        for row_num, row in enumerate(reader, start=2):
            name = (row.get("name") or "").strip()
            sku = (row.get("sku") or "").strip()
            description = (row.get("description") or "").strip()
            category = (row.get("category") or "").strip()
            price_raw = (row.get("price") or "").strip()
            stock_raw = (row.get("stock") or "").strip()
            weight_raw = (row.get("weight_kg") or "").strip()
            reviews_raw = (row.get("reviews") or "").strip()

            if not any([name, sku, description, category, price_raw, stock_raw, weight_raw]):
                skipped += 1
                print(f"SKIP row {row_num}: blank row")
                continue

            if dangerous(name) or dangerous(description):
                rejected += 1
                print(f"REJECT row {row_num}: unsafe html/script content sku={sku!r} name={name!r}")
                continue

            name = clean_text(name)
            description = clean_text(description)
            category = clean_text(category) or "Uncategorized"

            if not sku:
                rejected += 1
                print(f"REJECT row {row_num}: missing sku")
                continue
            if not name:
                rejected += 1
                print(f"REJECT row {row_num}: missing/empty name after sanitize")
                continue
            if sku in seen:
                rejected += 1
                print(f"REJECT row {row_num}: duplicate sku {sku} (first at row {seen[sku]})")
                continue

            try:
                price = parse_price(price_raw)
                stock = parse_stock(stock_raw)
                weight = parse_weight(weight_raw)
                reviews = parse_reviews(reviews_raw)
            except (ValueError, json.JSONDecodeError, TypeError) as err:
                rejected += 1
                print(f"REJECT row {row_num}: {err}")
                continue

            seen[sku] = row_num
            now = datetime.now(timezone.utc)
            existing = col.find_one({"sku": sku})
            doc = {
                "name": name,
                "description": description,
                "category": category,
                "price": price,
                "stock": stock,
                "weight_kg": weight,
                "reviews": reviews,
                "updated_at": now,
            }
            image_url = image_urls.get(sku, "")
            if image_url:
                doc["image_url"] = image_url
            if existing:
                update: dict = {"$set": doc}
                if not image_url:
                    update["$unset"] = {"image_url": ""}
                col.update_one({"sku": sku}, update)
                updated += 1
                print(f"UPDATE row {row_num}: {sku}")
            else:
                doc.update({"_id": str(uuid.uuid4()), "sku": sku, "created_at": now})
                col.insert_one(doc)
                accepted += 1
                print(f"INSERT row {row_num}: {sku}")

    print(
        f"\nImport finished: accepted={accepted} updated={updated} "
        f"rejected={rejected} skipped={skipped}"
    )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
