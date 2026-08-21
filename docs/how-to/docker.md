# Dockerでの起動

Docker / Docker Compose で、アプリ本体と Meilisearch をまとめて起動できる。

## 設定 (.env)

```bash
cp .env.example .env
```

最低限、次の2つを確認する。

| 変数 | `.env.example` の値 | 説明 |
|---|---|---|
| `JWT_SECRET` | `dev-secret-change-me` | **本番では必ず変更**。`head -c 32 /dev/urandom \| base64` で生成 |
| `APP_UID` / `APP_GID` | `1000` | アプリコンテナの実行UID/GID。`id -u` / `id -g` に合わせる |

Docker 固有の項目は `APP_UID` / `APP_GID` (ホストの `./data` を書けるようにするための実行UID/GID)
だけで、残りはアプリ共通の環境変数 ([環境変数リファレンス](../reference/configuration.md))。

### 値の置き場所

設定値の既定値はどこにも埋め込んでいない。`config/config.go` も `docker-compose.yml` も
`Dockerfile` も値を持たないので、必須項目が欠けると起動時に
`[FATAL] 設定が足りません: ...` で落ちる。

| ファイル | 持っているもの |
|---|---|
| `.env` | 設定値。**ここだけ**を編集する (git 管理外) |
| `docker.env` | コンテナ固有の値 (`VISHA_HOME=/app`、`MEILI_HOST=http://meilisearch:7700`) のみ。git 管理下 |
| `docker-compose.yml` | 値を持たず `.env` → `docker.env` の順に読むだけ |

`VISHA_HOME` と `MEILI_HOST` だけ `docker.env` に分けているのは、`.env` を
`scripts/start.sh` (ホスト直接起動) と共用しており、この2つだけ値が違うため
(ホストでは `MEILI_HOST=http://localhost:7700`、`VISHA_HOME` は未設定で自動判定)。
`env_file` は後に書いたファイルが勝つので、compose ではコンテナ用の値になる。

## 起動

```bash
mkdir -p data/meili
docker compose up -d --build
# → http://localhost:31204
```

初回ログインは `admin` / `admin123` (`.env` の `ADMIN_PASSWORD` で変更可)。

`data/` を先に自分の権限で作るのは、存在しないと Docker が root 所有で作成してしまい
アプリ (非rootで動作) が書き込めなくなるため。

## 停止・再起動

```bash
docker compose down        # 停止 (データは ./data に残る)
docker compose down -v     # ボリュームも削除 (./data の内容も消えるため注意)
docker compose restart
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

`.env` の `PORT` を変更する。ホスト側の公開ポートとコンテナ内のポートが同時に切り替わる。

```bash
# .env
PORT=8080
```

## トラブルシューティング

- **Meilisearch のデータディレクトリ権限**: ホストの `./data/meili` の所有者がコンテナのユーザーと異なる場合は権限エラーになることがある。
  ホスト側で `chmod -R a+rwx data/meili` を実行するか、`docker compose exec meilisearch ls -la /meili_data` で所有者を確認する。
- **データディレクトリの権限** (`cannot create icons dir: mkdir /app/data/icons: permission denied`):
  アプリは非rootで動くため、ホストの `./data` がその実行UIDで書き込める必要がある。
  `./data` が Docker により root 所有で作られてしまった場合は所有者を直し、実行UIDをホストに合わせる。

  ```bash
  sudo chown -R "$(id -u):$(id -g)" data
  # .env の APP_UID / APP_GID を id -u / id -g の値に合わせてから
  docker compose up -d
  ```
- **アプリが Meilisearch より先に起動した場合**: バックグラウンドで自動再接続するため、そのまま待てばよい。
