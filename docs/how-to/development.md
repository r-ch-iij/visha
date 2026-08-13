# 開発とテスト

Vishaのコードを変更して検証するための手順を説明する。

## ビルドと静的解析

```bash
# バックエンド
go build ./... && go vet ./...

# フロントエンド (pnpm)
cd www
pnpm install        # 初回のみ
pnpm run build      # 本番配信用ビルド (www/dist)
```

## 開発サーバー

```bash
scripts/dev.sh
```

| サービス | URL |
|---|---|
| フロント (Vite, ホットリロード) | http://localhost:5173 |
| バックエンド API | http://localhost:31204 |

Viteは `/api` をバックエンドへプロキシする。

## E2Eテスト

追加、編集、削除を自動で検証するE2Eテストツールが `scripts/e2e.sh` にある。
テスト専用のDB (`data/e2e.db`) とポート (`31205`) を使うため、本番データには触れない。

```bash
scripts/e2e.sh
# すべて成功で "ALL_OK" (終了コード0)、1件でも失敗で "SOME_FAILED" (終了コード1)
```

検証内容は次のとおりである。

- 認証 (ログイン、トークン検証、不正トークンの拒否、パスワードポリシー、Argon2idハッシュ)
- アイコン (アップロード、キャッシュバスターURL、配信、削除)
- チケット (作成、詳細、編集、変更履歴、コメント、検索とフィルタ、履歴復元、削除)
- テンプレート (バージョン管理を含む)
- タイマーとダッシュボード集計
- ナレッジ (作成、曖昧検索、編集、削除)

環境変数: `E2E_PORT` (既定 31205) / `E2E_PASSWORD` (既定 admin123)

## 本番起動

```bash
scripts/start.sh
# → http://localhost:31204 (Meilisearchも自動起動)
```

設定は[環境変数のリファレンス](../reference/configuration.md)を参照する。
