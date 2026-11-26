#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

CSV_PATH="${1:-data/Code Challenge E-Commerce.csv}"
MONGO_URI="${MONGO_URI:-mongodb://localhost:27017}"
MONGO_DB="${MONGO_DB:-ecommerce}"

if ! python -c "import pymongo" >/dev/null 2>&1; then
  pip install pymongo >/dev/null
fi

python scripts/import_csv.py "$CSV_PATH" --mongo-uri "$MONGO_URI" --database "$MONGO_DB"
