#!/usr/bin/env bash
set -euo pipefail

BACKEND_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$BACKEND_DIR"

module="github.com/dioeng/ecommerce-challenge"
fail=0

check_dir() {
  local dir="$1"
  shift
  [[ -d "$dir" ]] || return 0
  local file pkg
  while IFS= read -r file; do
    for pkg in "$@"; do
      if grep -q "\"${module}/${pkg}\"" "$file"; then
        echo "architecture: ${file} must not import ${pkg}"
        fail=1
      fi
    done
  done < <(find "$dir" -name '*.go' ! -name '*_test.go')
}

check_dir internal/domain \
  internal/commons \
  internal/handler \
  internal/repository \
  internal/service \
  internal/payment \
  internal/ports \
  internal/worker \
  internal/auth

check_dir internal/commons \
  internal/domain \
  internal/handler \
  internal/repository \
  internal/service \
  internal/payment \
  internal/ports \
  internal/worker \
  internal/auth

check_dir internal/ports \
  internal/commons \
  internal/handler \
  internal/repository \
  internal/service \
  internal/payment \
  internal/worker

check_dir internal/service \
  internal/handler \
  internal/worker

check_dir internal/handler \
  internal/repository \
  internal/service \
  internal/payment

check_dir internal/repository \
  internal/handler \
  internal/service \
  internal/payment \
  internal/worker

check_dir internal/payment \
  internal/handler \
  internal/repository \
  internal/service \
  internal/worker

check_dir internal/worker \
  internal/handler \
  internal/service \
  internal/payment

if [[ "$fail" -ne 0 ]]; then
  echo "[backend architecture] failed"
  exit 1
fi

echo "[backend architecture] ok"
