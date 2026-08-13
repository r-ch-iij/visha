#!/usr/bin/env bash
# 開発起動スクリプト: Meilisearch + バックエンド + Vite dev server
set -uo pipefail
cd "$(dirname "$0")/.."

export MEILI_MASTER_KEY="${MEILI_MASTER_KEY:-devmasterkey}"

if [ -x bin/meilisearch ]; then
  mkdir -p data/meili
  MEILI_MASTER_KEY="$MEILI_MASTER_KEY" nohup bin/meilisearch \
    --db-path data/meili \
    --http-addr 127.0.0.1:7700 \
    > data/meilisearch.log 2>&1 &
  echo "[dev] meilisearch on http://localhost:7700"
else
  echo "[warn] bin/meilisearch not found. run scripts/install-meilisearch.sh for knowledge search."
fi

echo "[dev] backend on http://localhost:31204"
go run . &
BACKEND_PID=$!

echo "[dev] frontend on http://localhost:5173"
cd www
pnpm run dev &
FRONTEND_PID=$!

trap 'kill $BACKEND_PID $FRONTEND_PID 2>/dev/null' EXIT INT TERM
wait
