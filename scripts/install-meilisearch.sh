#!/usr/bin/env bash
# Meilisearch の最新バイナリを ./bin にインストールする。
set -euo pipefail
cd "$(dirname "$0")/.."

BIN_DIR="bin"
mkdir -p "$BIN_DIR"

LATEST=$(curl -fsSL https://api.github.com/repos/meilisearch/meilisearch/releases/latest | python3 -c 'import sys,json; print(json.load(sys.stdin)["tag_name"])')
URL="https://github.com/meilisearch/meilisearch/releases/download/${LATEST}/meilisearch-linux-amd64"

echo "[install] downloading ${LATEST} ..."
curl -fsSL -o "${BIN_DIR}/meilisearch" "$URL"
chmod +x "${BIN_DIR}/meilisearch"
"${BIN_DIR}/meilisearch" --version
echo "[install] done: ${BIN_DIR}/meilisearch"
