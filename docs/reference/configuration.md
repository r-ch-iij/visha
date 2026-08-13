# 環境変数

すべて環境変数で設定する。  
未指定時は既定値を使う。

| 変数 | 既定値 | 説明 |
|---|---|---|
| `PORT` | `31204` | アプリのポート |
| `DB_PATH` | `data/ticket.db` | SQLite主DBのパス |
| `ANALYTICS_DB_PATH` | `data/analytics.duckdb` | 分析レプリカ (DuckDB) のパス。同期ツールが使う |
| `JWT_SECRET` | (固定値) | JWT署名キー。本番では必ず設定する |
| `MEILI_MASTER_KEY` | なし | Meilisearchのマスターキー。設定すると検索が有効化される |
| `MEILI_HOST` | `http://localhost:7700` | MeilisearchのURL |
| `ADMIN_NAME` | `admin` | 初回作成される管理者のログイン名 |
| `ADMIN_PASSWORD` | `admin123` | 初回作成される管理者のパスワード |
| `TIMER_STALE_HOURS` | `24` | 放置タイマーの自動停止時間 |
| `TOKEN_TTL_HOURS` | `72` | JWTトークンの有効時間 |
| `STATIC_DIR` | `www/dist` | フロントエンドのビルド成果物の場所 |

## 本番運用で変更すべき項目

本番運用時は次を必ず変更する。

- `JWT_SECRET`。固定値のままだとトークンが偽造可能になる
- `ADMIN_PASSWORD`。初回起動時にだけ使用される
- `MEILI_MASTER_KEY`。`scripts/start.sh` は既定値 `devmasterkey` を使う
