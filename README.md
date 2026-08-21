# Visha

各種問い合わせを、進捗・コメント・対応時間込みで管理するツール。
**Go + SQLite + Vue 3 + Meilisearch** の構成。
分析用のDuckDBレプリカ (`cmd/sync-analytics`) を併用できる。

このツールは、大学で借受製品の検証用に開発した Visha を、業務向けの問い合わせ管理として文言のみを改修したものです。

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

## ドキュメント

詳細は [docs/](docs/index.md) を参照してください。  
Diátaxisという記述方式を採用しています。気合いで読んでください。

- はじめてのVisha: [docs/tutorials/getting-started.md](docs/tutorials/getting-started.md)
- ハウツー: [docs/how-to/](docs/how-to/index.md)
- リファレンス (環境変数・API・アーキテクチャ): [docs/reference/](docs/reference/index.md)
- 解説: [docs/explanation/overview.md](docs/explanation/overview.md)
