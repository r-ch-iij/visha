#!/usr/bin/env bash
# 本番起動スクリプト: Meilisearch(あれば) + アプリ本体 を起動する。
# 環境変数: MEILI_MASTER_KEY (推奨), JWT_SECRET (推奨), ADMIN_PASSWORD (初回のみ)
set -uo pipefail
cd "$(dirname "$0")/.."

if [ -f .env ]; then
  while IFS= read -r line || [ -n "$line" ]; do
    case "$line" in ''|'#'*) continue ;; esac
    case "$line" in *=*) ;; *) continue ;; esac
    key="${line%%=*}"
    [ -n "${!key:-}" ] && continue
    export "$key=${line#*=}"
  done < .env
fi

export MEILI_MASTER_KEY="${MEILI_MASTER_KEY:-devmasterkey}"
export JWT_SECRET="${JWT_SECRET:-$(head -c 32 /dev/urandom | base64)}"
export PORT="${PORT:-31204}"

# 1. Meilisearch
if [ -x bin/meilisearch ]; then
  mkdir -p data/meili
  MEILI_MASTER_KEY="$MEILI_MASTER_KEY" nohup bin/meilisearch \
    --db-path data/meili \
    --http-addr 127.0.0.1:7700 \
    > data/meilisearch.log 2>&1 &
  echo "[start] meilisearch on http://localhost:7700 (log: data/meilisearch.log)"
else
  echo "[warn] bin/meilisearch not found. run scripts/install-meilisearch.sh for knowledge search."
fi

# 2. アプリ本体
go build -o bin/ticket-server .
exec ./bin/ticket-server
