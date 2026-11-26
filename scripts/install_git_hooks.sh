#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

git config core.hooksPath backend/.githooks
chmod +x backend/.githooks/pre-commit backend/.githooks/pre-push backend/.githooks/check-architecture.sh
chmod +x frontend/.githooks/pre-commit frontend/.githooks/pre-push
echo "Configured core.hooksPath=backend/.githooks"
echo "pre-commit: backend checks, then frontend oxlint, typecheck, and tests"
echo "pre-push: backend suite and race detector, then frontend tests and production build"
echo "pre-push requires TEST_MONGO_URI so backend BDD and repository tests actually run."
