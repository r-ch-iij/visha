# Visha

各種問い合わせを、進捗・コメント・対応時間込みで管理するツール。
**Go + SQLite + Vue 3 + Meilisearch** の構成。
分析用のDuckDBレプリカ (`cmd/sync-analytics`) を併用できる。

このツールは、大学で借受製品の検証用に開発した Visha を、業務向けの問い合わせ管理として文言のみを改修したものです。

## クイックスタート

### Docker (推奨)

```bash
docker compose up -d --build
# → http://localhost:31204
```

詳細は [Dockerでの起動](docs/how-to/docker.md)。

### ホスト直接起動

```bash
scripts/install-meilisearch.sh   # ナレッジ検索用 (省略可)
scripts/start.sh                 # 起動 → http://localhost:31204
```

## ドキュメント

詳細は [docs/](docs/index.md) を参照してください。  
Diátaxisという記述方式を採用しています。気合いで読んでください。

- はじめてのVisha: [docs/tutorials/getting-started.md](docs/tutorials/getting-started.md)
- ハウツー: [docs/how-to/](docs/how-to/index.md)
- リファレンス (環境変数・API・アーキテクチャ): [docs/reference/](docs/reference/index.md)
- 解説: [docs/explanation/overview.md](docs/explanation/overview.md)
