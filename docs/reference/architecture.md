# アーキテクチャ

## 技術スタック

| 層 | 技術 |
|---|---|
| バックエンド | Go + gin + gorm |
| DB | SQLite (glebarez/sqlite、CGO不要) — 主DB。分析用にDuckDBレプリカ (cmd/sync-analytics) |
| 認証 | JWT (golang-jwt/v5) + Argon2id |
| 検索 | Meilisearch (単一バイナリ、ポート 7700) |
| フロントエンド | Vue 3 + Vite + Pinia + vue-router + Sass、Markdown (markdown-it + DOMPurify) |

## ディレクトリ構成

```
├── main.go           # エントリポイント (DB初期化、管理者シード、サーバー起動)
├── config/           # 環境変数ベースの設定
├── models/           # GORM モデルと定数
├── repository/       # データアクセス層 (database/sql + 手書きSQL)
├── cmd/sync-analytics # SQLite → DuckDB 分析レプリカ同期ツール
├── module/           # JWT認証、Argon2id、Meilisearch、タイマーウォッチャー、アイコン処理
├── controller/       # gin ハンドラ
├── routers/          # ルーティング、CSPヘッダ、静的ファイル配信
├── bin/              # ビルド成果物とMeilisearchバイナリ (git管理外)
├── scripts/          # インストール、起動、E2Eテストスクリプト
├── docs/             # ドキュメント (Diátaxis構成)
└── www/              # Vue 3 フロントエンド
```

## データモデル

- `users`：アカウント (Argon2idハッシュ、ロール、アイコン)
- `tickets`：チケットの現在状態 (担当者、関係者、使用テンプレート参照)
- `ticket_histories`：編集のたびに保存されるスナップショット (復元用)
- `ticket_comments`：コメントタイムライン
- `ticket_timers`：作業タイマー
- `ticket_stakeholders`：チケットとユーザーの多対多 (関係者)
- `knowledge_articles`：ナレッジ記事 (Meilisearchへ同期)
- `ticket_templates` と `template_versions`：テンプレートとそのバージョン履歴

## 設計メモ

**チケットの履歴と復元**：変更のたびに変更前のスナップショットを保存し、任意時点へ復元できる。

**テンプレートのバージョン管理**：編集のたびに旧版を保存し、バージョンを+1する。  
チケットは利用時のバージョンを記録するため、テンプレートが変わっても過去のチケットの出典が分かる。

**ナレッジ検索**：記事の作成、更新、削除でMeilisearchへ非同期同期し、誤字に強い曖昧検索を提供する。

**セキュリティ**：SQLは全クエリがプレースホルダ、XSSはMarkdown描画のサニタイズとCSP、画像は形式、寸法、サイズの検証と再エンコードで防ぐ。  
詳しい考え方は[解説](../explanation/overview.md)を参照する。
