# Visha

借り物競争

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

初回ログイン: `admin` / `admin123` (環境変数 `ADMIN_NAME` / `ADMIN_PASSWORD` で変更可)

## ドキュメント

詳細は [docs/](docs/index.md) を参照してください。Diátaxis構成を取ってるので気合いで読め。

- はじめてのVisha: [docs/tutorials/getting-started.md](docs/tutorials/getting-started.md)
- ハウツー: [docs/how-to/](docs/how-to/index.md)
- リファレンス (環境変数・API・アーキテクチャ): [docs/reference/](docs/reference/index.md)
- 解説: [docs/explanation/overview.md](docs/explanation/overview.md)

## 開発

```bash
go build ./... && go vet ./...   # バックエンド
cd www && pnpm install && pnpm run build   # フロントエンド
scripts/e2e.sh                   # E2Eテスト (本番データに触れない)
```
