# APIリファレンス

ベースURLは `/api` である。  
認証はリクエストヘッダ `X-Access-Token: <JWT>` で行う (ログインで取得)。  
OpenAPIみたいな洒落たものはない。  

## 認証

| メソッド | パス | 説明 |
|---|---|---|
| POST | `/api/login` | ログイン (JWT取得) |
| GET | `/api/auth` | トークン検証 (自分の情報を返す) |

## アカウント

| メソッド | パス | 説明 |
|---|---|---|
| GET | `/api/me` | 自分のプロフィール |
| PATCH | `/api/me` | 表示名の更新 |
| POST | `/api/me/password` | パスワード変更 (16文字以上) |
| POST | `/api/me/icon` | アイコンアップロード (multipart, `file` フィールド) |
| DELETE | `/api/me/icon` | アイコン削除 |
| GET | `/api/icon/:id` | アイコン画像 (認証不要、`<img>`タグ用) |

## チケット

| メソッド | パス | 説明 |
|---|---|---|
| GET | `/api/tickets` | 一覧と検索 (query: `q`, `status`, `priority`, `assignee`, `tag`, `mine`, `page`, `perPage`) |
| POST | `/api/tickets` | 作成 |
| GET | `/api/tickets/:id` | 詳細 (コメント、タイマー、使用テンプレート情報を含む) |
| PATCH | `/api/tickets/:id` | 更新 |
| DELETE | `/api/tickets/:id` | 削除 (関連データも削除) |
| GET | `/api/tickets/:id/history` | 変更履歴 |
| POST | `/api/tickets/:id/history/:hid/apply` | 履歴の状態へ復元 |
| POST | `/api/tickets/:id/comments` | コメント追加 |
| DELETE | `/api/comments/:commentId` | コメント削除 (本人または管理者) |

`status` の特別値: `done` (完了と無効) / `active` (完了以外)

## タイマー

| メソッド | パス | 説明 |
|---|---|---|
| POST | `/api/tickets/:id/timer/toggle` | 開始と停止 |
| GET | `/api/tickets/:id/timer` | チケットのタイマー一覧 |
| GET | `/api/tickets/:id/timer/status` | 実行中のタイマー有無 |
| GET | `/api/me/timers` | 自分のタイマー (query: `from`, `to` は YYYY-MM-DD) |
| GET | `/api/me/doing` | 実行中のタイマー |
| PATCH | `/api/timers/:timerId` | メモと終了時刻の修正 |
| DELETE | `/api/timers/:timerId` | 削除 |

## ダッシュボード

| メソッド | パス | 説明 |
|---|---|---|
| GET | `/api/dashboard` | 担当中、期限切れ、ステータス別件数、本日の対応時間、実行中タイマー |

## ナレッジ

| メソッド | パス | 説明 |
|---|---|---|
| GET | `/api/knowledge` | 記事一覧 (query: `q`, `tag`, `page`, `perPage`) |
| POST | `/api/knowledge` | 作成 (`title`, `body`, `tags`) |
| GET | `/api/knowledge/:id` | 詳細 |
| PATCH | `/api/knowledge/:id` | 更新 |
| DELETE | `/api/knowledge/:id` | 削除 |
| POST | `/api/knowledge/search` | Meilisearch曖昧検索 (`q`, `limit`、ハイライト付き) |

## テンプレート

| メソッド | パス | 説明 |
|---|---|---|
| GET | `/api/templates` | 一覧 (全ユーザー) |
| POST | `/api/templates` | 作成 (管理者のみ) |
| PATCH | `/api/templates/:id` | 更新 (管理者のみ、バージョンがインクリメントされる) |
| DELETE | `/api/templates/:id` | 削除 (管理者のみ) |
| GET | `/api/templates/:id/versions` | バージョン履歴 (管理者のみ) |

## ユーザー管理 (管理者のみ)

| メソッド | パス | 説明 |
|---|---|---|
| GET | `/api/users` | 一覧 |
| POST | `/api/users` | 作成 |
| PATCH | `/api/users/:id` | 表示名と権限の更新 |
| POST | `/api/users/:id/password` | パスワード再設定 (16文字以上) |
