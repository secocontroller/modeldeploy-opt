#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "${ROOT_DIR}"

export PATH="$PATH:/usr/local/go/bin:$HOME/go/bin"
LISTEN_ADDR="${MODBASELIB_ADDR:-:8090}"
DB_PATH="${MODBASELIB_DB_PATH:-data/modbaselib.db}"

echo "[INFO] Building ModBaseLib Go binary (pure Go + SQLite, zero CGO)..."
mkdir -p bin data
go build -o bin/modbaselib ./cmd/server
echo "[OK] Build succeeded: ${ROOT_DIR}/bin/modbaselib"

echo "[INFO] Starting ModBaseLib server on http://localhost${LISTEN_ADDR} (db=${DB_PATH})..."
MODBASELIB_ADDR="${LISTEN_ADDR}" MODBASELIB_DB_PATH="${DB_PATH}" MODBASELIB_WEB_DIR="${ROOT_DIR}/web" \
  exec "${ROOT_DIR}/bin/modbaselib"
