# Meilisearchの管理

ナレッジの曖昧検索 (誤字に強い全文検索) に使う Meilisearch の導入と運用方法を説明する。
ElasticSearch はもういないの。

## 概要

未導入でもアプリは起動し、チケット管理などの他機能はすべて利用できる (検索のみ無効)。
Meilisearchは単一バイナリであり、`bin/meilisearch` に配置する。
ポート 7700 で動作し、インデックスデータは `data/meili/` に保存される。

## インストール

### スクリプトで導入する (推奨)

```bash
scripts/install-meilisearch.sh
# → bin/meilisearch に最新版 (Linux x86_64) がインストールされる
```

### 手動で導入する

```bash
mkdir -p bin
# バージョンは GitHub Releases (https://github.com/meilisearch/meilisearch/releases) で確認する
VERSION=v1.53.0
curl -L -o bin/meilisearch \
  "https://github.com/meilisearch/meilisearch/releases/download/${VERSION}/meilisearch-linux-amd64"
chmod +x bin/meilisearch
./bin/meilisearch --version
```

## 起動

`scripts/start.sh` と `scripts/dev.sh` が `bin/meilisearch` を自動起動する。

手動で起動する場合は次のとおりである。

```bash
MEILI_MASTER_KEY=devmasterkey ./bin/meilisearch \
  --db-path data/meili \
  --http-addr 127.0.0.1:7700
```

マスターキーは環境変数 `MEILI_MASTER_KEY` で設定する。
`scripts/start.sh` の既定値は `devmasterkey` であり、運用時は変更を推奨する。
アプリが Meilisearch より先に起動しても、バックグラウンドで自動的に再接続される。

## 連携の確認

`POST /api/knowledge/search` のレスポンスが `"enabled": true` を返せば連携できている。

```bash
curl -X POST http://localhost:31204/api/knowledge/search \
  -H "X-Access-Token: <JWT>" -H "Content-Type: application/json" \
  -d '{"q":"請求書"}'
```

記事の作成、更新、削除は自動でインデックスに同期される。
反映は非同期のため、数秒かかる。
導入前から存在した記事は、保存し直すとインデックスへ同期される。

## ログとデータ

| 項目 | 場所 |
|---|---|
| インデックスデータ | `data/meili/` |
| Meilisearchのログ | `data/meilisearch.log` |
