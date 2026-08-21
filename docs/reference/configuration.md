# 環境変数

すべて環境変数で設定する。値は `.env` にのみ置く。テンプレートは [.env.example](../../.env.example)。

```bash
cp .env.example .env
```

`docker compose` と `scripts/start.sh` の両方が `.env` を読む。
シェルで export した環境変数があればそちらが優先される。

**コードにも `docker-compose.yml` にも既定値は無い。** 必須項目が未設定だと
起動時に `[FATAL] 設定が足りません: ...` で落ちる (足りないものが一度に列挙される)。
下表の値は `.env.example` に入っている初期値。

| 変数 | `.env.example` の値 | 必須 | 説明 |
|---|---|---|---|
| `PORT` | `31204` | ✓ | アプリのポート |
| `DB_PATH` | `data/ticket.db` | ✓ | SQLite主DBのパス |
| `ANALYTICS_DB_PATH` | `data/analytics.duckdb` | | 分析レプリカ (DuckDB) のパス。同期ツール専用 |
| `JWT_SECRET` | `dev-secret-change-me` | ✓ | JWT署名キー。本番では必ず変更する |
| `MEILI_MASTER_KEY` | `devmasterkey` | | Meilisearchのマスターキー。空にすると検索が無効になる |
| `MEILI_HOST` | `http://localhost:7700` | ✓ | MeilisearchのURL |
| `ADMIN_NAME` | `admin` | ✓ | 初回作成される管理者のログイン名 |
| `ADMIN_PASSWORD` | `admin123` | ✓ | 初回作成される管理者のパスワード |
| `TIMER_STALE_HOURS` | `24` | ✓ | 放置タイマーの自動停止時間 |
| `TOKEN_TTL_HOURS` | `72` | ✓ | JWTトークンの有効時間 |
| `STATIC_DIR` | `www/dist` | ✓ | フロントエンドのビルド成果物の場所 |

`docker compose` でのみ使う項目:

| 変数 | `.env.example` の値 | 説明 |
|---|---|---|
| `APP_UID` / `APP_GID` | `1000` | アプリコンテナの実行UID/GID。ホストの `./data` の所有者に合わせる |

`VISHA_HOME` と `MEILI_HOST` はコンテナとホストで値が違うため、コンテナ用の値だけ
`docker.env` に分けている (`docker compose` が `.env` の後に読んで上書きする)。

## 本番運用で変更すべき項目

本番運用時は次を必ず変更する。

- `JWT_SECRET`。`.env.example` の `dev-secret-change-me` のままだとトークンが偽造可能になる
- `ADMIN_PASSWORD`。初回起動時にだけ使用される
- `MEILI_MASTER_KEY`。`.env.example` の `devmasterkey` のままにしない
