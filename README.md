# Visha

借り物競争

## クイックスタート

### Docker Compose (推奨)

アプリ本体と Meilisearch がまとめて立ち上がる。

設定値は `.env` にしか置いていないので、まずこれを作る (無いと compose はエラーになる)。

```bash
cp .env.example .env
```

`.env` を開いて次を設定する。

- `JWT_SECRET` — 本番では必ず設定 (`head -c 32 /dev/urandom | base64` で生成)
- `APP_UID` / `APP_GID` — `id -u` / `id -g` の値。ホストの `./data` に書き込むために必要

あとは起動するだけ。

```bash
mkdir -p data/meili          # 先に自分の権限で作る (root所有で作られるのを防ぐ)
docker compose up -d --build
# → http://localhost:31204
```

```bash
docker compose logs -f visha   # ログ
docker compose down            # 停止 (データは ./data に残る)
```

詳細・トラブルシューティングは [Dockerでの起動](docs/how-to/docker.md)。

### ホスト直接起動

```bash
cp .env.example .env             # 設定 (省略可)
scripts/install-meilisearch.sh   # ナレッジ検索用 (省略可)
scripts/start.sh                 # 起動 → http://localhost:31204
```

初回ログイン: `admin` / `admin123` (`.env` の `ADMIN_NAME` / `ADMIN_PASSWORD` で変更可)

## 設定

設定はすべて環境変数で、値は `.env` にだけ置く。テンプレートは [.env.example](.env.example)。
`docker compose` と `scripts/start.sh` の両方が `.env` を読む
(シェルの環境変数を設定した場合はそちらが優先される)。
`docker-compose.yml` は値を持たず `.env` を参照するだけなので、compose 利用時は `.env` が必須。

項目一覧は [環境変数リファレンス](docs/reference/configuration.md)。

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
