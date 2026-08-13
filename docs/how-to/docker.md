# Dockerでの起動

Docker / Docker Compose で、アプリ本体と Meilisearch をまとめて起動できる。

## 起動

```bash
docker compose up -d --build
# → http://localhost:31204
```

初回ログインは `admin` / `admin123` (`ADMIN_PASSWORD` で変更可)。

## 停止・再起動

```bash
docker compose down        # 停止 (データは ./data に残る)
docker compose down -v     # ボリュームも削除 (./data の内容も消えるため注意)
docker compose restart
```

## 環境変数

`.env` ファイルを置くか、シェルで export する。

| 変数 | 既定値 | 説明 |
|---|---|---|
| `JWT_SECRET` | `change-me-in-prod` | **本番では必ず設定** |
| `ADMIN_PASSWORD` | `admin123` | 初回作成される管理者パスワード |
| `MEILI_MASTER_KEY` | `devmasterkey` | Meilisearch のマスターキー |

例:

```bash
# .env
JWT_SECRET=your-long-random-secret
ADMIN_PASSWORD=change-this-password
MEILI_MASTER_KEY=change-this-too
```

## データの永続化

- 主DB (SQLite)・アイコン・分析レプリカ (DuckDB) はホストの `./data` に保存される
- Meilisearch のインデックスは `./data/meili` に保存される
- バックアップはアプリを停止して `./data` をコピーするのが確実

## 分析レプリカの同期

同期ツールもイメージに同梱している。コンテナ内で実行する:

```bash
docker compose run --rm visha ./sync-analytics
# → ./data/analytics.duckdb が更新される
```

定期実行したい場合はホストの cron で `docker compose run --rm visha ./sync-analytics` を呼ぶ。

## ポート変更

`docker-compose.yml` の `ports` を変更する (例: `"8080:31204"`)。

## トラブルシューティング

- **Meilisearch のデータディレクトリ権限**: ホストの `./data/meili` の所有者がコンテナのユーザーと異なる場合は権限エラーになることがある。
  ホスト側で `chmod -R a+rwx data/meili` を実行するか、`docker compose exec meilisearch ls -la /meili_data` で所有者を確認する。
- **データディレクトリの権限**: コンテナ内のアプリは UID 1000 で動く。ホストの `./data` の所有者が異なる場合は `sudo chown -R 1000:1000 data` を実行する。
- **アプリが Meilisearch より先に起動した場合**: バックグラウンドで自動再接続するため、そのまま待てばよい。
