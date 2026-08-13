# 分析レプリカの同期

主DBはSQLiteであり、稼働中も気軽に触れる一方、大量データの集計やアドホック分析には向かない。
そこで、**DuckDBの分析レプリカ** (`data/analytics.duckdb`) へデータを同期するツールを用意している。

## 同期ツール

`cmd/sync-analytics` が主DB (SQLite) を読み取り、DuckDBレプリカを**全テーブル・フルリフレッシュ**で作り直す。
データ量は小さいため、実行のたびに `DROP TABLE` → `CREATE TABLE` → コピー、の単純方式である。

```bash
go build -o bin/sync-analytics ./cmd/sync-analytics
./bin/sync-analytics
# → data/analytics.duckdb に全テーブルが同期される
```

- フラグ: `-db` (既定 `data/ticket.db`) / `-out` (既定 `data/analytics.duckdb`)
- 環境変数: `DB_PATH` / `ANALYTICS_DB_PATH`
- タイムスタンプは UTC に正規化して格納する
- `users` のパスワードハッシュはレプリカに**含めない**
- SQLiteは稼働中でも他プロセスから読めるため、サーバー起動中の実行で問題ない
- 同期ツールはDuckDBドライバ (CGO) を使用するため、ビルドにはCコンパイラが必要

## 定期実行

cron の例 (15分間隔):

```
*/15 * * * * cd /home/r-pechi/workspace/visha && ./bin/sync-analytics >> data/sync-analytics.log 2>&1
```

systemd timer を使う場合は `OnCalendar=*:0/15` などで同様に実行できる。

## クエリ例

DuckDB CLI または Python で分析ファイルを開く (レプリカは読み取り専用でも開ける)。

```bash
duckdb data/analytics.duckdb
```

```sql
-- ステータス別件数
SELECT status, COUNT(*) FROM tickets GROUP BY status ORDER BY 2 DESC;

-- 月別の対応時間 (タイマー合計)
SELECT strftime(start_at, '%Y-%m') AS month, SUM(epoch(end_at) - epoch(start_at)) / 3600.0 AS hours
FROM ticket_timers WHERE end_at IS NOT NULL GROUP BY month ORDER BY month;

-- 対応完了までにかかった日数
SELECT ticket_id, MIN(created_at) AS created, MAX(created_at) AS last_update
FROM ticket_histories GROUP BY ticket_id;
```

Python の例:

```python
import duckdb
con = duckdb.connect('data/analytics.duckdb', read_only=True)
con.execute("SELECT status, COUNT(*) FROM tickets GROUP BY status").fetchall()
```
