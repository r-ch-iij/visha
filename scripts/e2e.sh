#!/usr/bin/env bash
# E2Eテスト: サーバーをテスト用DBで起動し、チケット/テンプレート/ナレッジの
# 追加・編集・削除を自動で通して検証する。
#
# 使い方:
#   scripts/e2e.sh
#
# 環境変数:
#   E2E_PORT      テスト用ポート (既定: 31205)
#   E2E_PASSWORD  管理者パスワード (既定: admin123)
#
# 終了コード: すべて成功で 0、1件でも失敗で 1
set -uo pipefail

cd "$(dirname "$0")/.."
PORT="${E2E_PORT:-31205}"
PASSWORD="${E2E_PASSWORD:-admin123}"
DB_PATH="data/e2e.db"
MEILI_DATA="data/e2e-meili"
APP_LOG="data/e2e-app.log"
MEILI_LOG="data/e2e-meili.log"
BASE="http://localhost:${PORT}/api"

PASS=0
FAIL=0
APP_PID=""
MEILI_PID=""

J() { python3 -c "$1"; }

ok()   { PASS=$((PASS+1)); echo "  OK   $1"; }
ng()   { FAIL=$((FAIL+1)); echo "  FAIL $1 ($2)"; }
check() { # check <name> <description>
  if [ "$?" -eq 0 ]; then ok "$1"; else ng "$1" "$2"; fi
}

cleanup() {
  [ -n "$APP_PID" ] && kill "$APP_PID" 2>/dev/null
  [ -n "$MEILI_PID" ] && kill "$MEILI_PID" 2>/dev/null
  rm -f "$DB_PATH" "$APP_LOG"
  rm -rf "$MEILI_DATA" "$MEILI_LOG"
}
trap cleanup EXIT

# ---- 準備 ----
echo "== [setup] テストDB/サーバー起動 =="
pkill -x ticket-server 2>/dev/null
pkill -x meilisearch 2>/dev/null
sleep 1
rm -f "$DB_PATH"
rm -rf "$MEILI_DATA"
go build -o bin/ticket-server .

# Meilisearch (あれば起動して検索もテスト)
if [ -x bin/meilisearch ] && ! (curl -s -m 1 -o /dev/null http://localhost:7700/health); then
  MEILI_MASTER_KEY=devmasterkey bin/meilisearch --db-path "$MEILI_DATA" --http-addr 127.0.0.1:7700 > "$MEILI_LOG" 2>&1 &
  MEILI_PID=$!
  sleep 2
  echo "  meilisearch: started (search tests enabled)"
elif [ -x bin/meilisearch ]; then
  echo "  meilisearch: already running on :7700 (reuse)"
else
  echo "  meilisearch: not installed (search tests will check degraded mode)"
fi

DB_PATH="$DB_PATH" PORT="$PORT" MEILI_MASTER_KEY=devmasterkey ADMIN_PASSWORD="$PASSWORD" ./bin/ticket-server > "$APP_LOG" 2>&1 &
APP_PID=$!

wait_app() {
  for i in $(seq 1 30); do
    if curl -s -m 2 -o /dev/null "$BASE/login"; then return 0; fi
    sleep 1
  done
  return 1
}
wait_app


LOGIN=$(curl -s -m 5 -X POST "$BASE/login" -H 'Content-Type: application/json' -d "{\"name\":\"admin\",\"password\":\"$PASSWORD\"}")
TOKEN=$(echo "$LOGIN" | J 'import sys,json; d=json.load(sys.stdin); print(d.get("data",{}).get("token",""))' 2>/dev/null)
[ -n "$TOKEN" ]; check "login (admin で JWT取得)" "token empty"

H="X-Access-Token: $TOKEN"
CT="Content-Type: application/json"

echo "== [1] 認証 =="
curl -s -m 5 "$BASE/auth" -H "$H" | J 'import sys,json; d=json.load(sys.stdin); exit(0 if d["success"] and d["data"]["name"]=="admin" else 1)'
check "GET /auth (トークン検証)" "unexpected response"
curl -s -m 5 -o /dev/null -w "%{http_code}" "$BASE/me" -H "X-Access-Token: bogus" | grep -q 403
check "不正トークンの拒否 (403)" "not 403"
curl -s -m 5 -X POST "$BASE/users/1/password" -H "$H" -H "$CT" -d '{"password":"short8"}' | J 'import sys,json; d=json.load(sys.stdin); exit(0 if not d["success"] else 1)'
check "パスワード再設定: 16文字未満は拒否" "accepted"
python3 -c "
import sqlite3, sys
con = sqlite3.connect('$DB_PATH')
h = list(con.execute(\"SELECT password_hash FROM users WHERE name='admin'\"))[0][0]
print('  hash prefix:', h[:12])
sys.exit(0 if h.startswith('\$argon2id\$') else 1)
"
check "パスワードはArgon2idでハッシュ化 (平文でない)" "hash format wrong"

echo "== [1.5] アイコンアップロード =="
# テスト用PNG (16x16 黒) を生成
python3 -c "
import struct, zlib
def chunk(t, d):
    c = struct.pack('>I', len(d)) + t + d
    return c + struct.pack('>I', zlib.crc32(t + d) & 0xffffffff)
ihdr = struct.pack('>IIBBBBB', 16, 16, 8, 2, 0, 0, 0)
row = b'\x00' + b'\x00\x00\x00' * 16
idat = zlib.compress(row * 16)
open('/tmp/opencode/e2e_icon.png', 'wb').write(b'\x89PNG\r\n\x1a\n' + chunk(b'IHDR', ihdr) + chunk(b'IDAT', idat) + chunk(b'IEND', b''))
print('icon png generated')
"
ICON1=$(curl -s -m 10 -X POST "$BASE/me/icon" -H "$H" -F "file=@/tmp/opencode/e2e_icon.png" | J 'import sys,json; d=json.load(sys.stdin); print(d.get("data",{}).get("iconPath",""))')
echo "$ICON1" | grep -q "v="; check "アイコンアップロード (URLに更新時刻 v= が付く)" "iconPath=$ICON1"
V1=$(echo "$ICON1" | sed 's/.*v=//')
sleep 1
ICON2=$(curl -s -m 10 -X POST "$BASE/me/icon" -H "$H" -F "file=@/tmp/opencode/e2e_icon.png" | J 'import sys,json; d=json.load(sys.stdin); print(d.get("data",{}).get("iconPath",""))')
V2=$(echo "$ICON2" | sed 's/.*v=//')
[ "$V2" != "$V1" ] && [ -n "$V2" ]; check "再アップロードで URL の v が変わる (キャッシュ対策)" "v1=$V1 v2=$V2"
curl -s -m 5 -o /dev/null -w "%{http_code}" "$BASE${ICON2%%\?*}" -H "$H" | grep -q 200
check "アイコン配信 (200)" "not 200"
curl -s -m 5 -X DELETE "$BASE/me/icon" -H "$H" > /dev/null
curl -s -m 5 "$BASE/me" -H "$H" | J 'import sys,json; d=json.load(sys.stdin)["data"]; exit(0 if d["iconPath"]=="" else 1)'
check "アイコン削除" "iconPath remains"

echo "== [1.6] APIキー (名前付き・複数) =="
KEY1=$(curl -s -m 5 -X POST "$BASE/me/api-keys" -H "$H" -H "$CT" -d '{"name":"e2e用キー"}' | J 'import sys,json; d=json.load(sys.stdin)["data"]; print(d.get("key",""))')
echo "$KEY1" | grep -q "^vk_"; check "APIキー生成 (vk_ プレフィックス)" "key=$KEY1"
KID1=$(curl -s -m 5 "$BASE/me/api-keys" -H "$H" | J 'import sys,json; d=json.load(sys.stdin)["data"]; print(d[0]["id"])')
[ -n "$KID1" ]; check "APIキー一覧 (1件)" "id=$KID1"
curl -s -m 5 "$BASE/me/api-keys" -H "$H" | J 'import sys,json; d=json.load(sys.stdin)["data"]; exit(0 if d[0]["name"]=="e2e用キー" and d[0]["enabled"] else 1)'
check "キー名と有効状態が返る" "unexpected"
# 平文ではなくハッシュで保存されている (api_keys テーブル)
python3 -c "
import sqlite3, sys
con = sqlite3.connect('$DB_PATH')
h = list(con.execute('SELECT key_hash FROM api_keys WHERE id=$KID1'))[0][0]
print('  hash len:', len(h))
sys.exit(0 if len(h) == 64 and h != '$KEY1' else 1)
"
check "APIキーはSHA-256ハッシュで保存 (平文でない)" "hash mismatch"
# キーで認証して最終利用時刻が記録される
curl -s -m 5 "$BASE/me" -H "X-API-Key: $KEY1" | J 'import sys,json; d=json.load(sys.stdin); exit(0 if d["success"] and d["data"]["name"]=="admin" else 1)'
check "APIキーでの認証 (X-API-Key)" "unexpected"
sleep 1
curl -s -m 5 "$BASE/me" -H "X-API-Key: $KEY1" > /dev/null
curl -s -m 5 "$BASE/me/api-keys" -H "$H" | J "import sys,json; d=json.load(sys.stdin)['data']; k=[x for x in d if x['id']==$KID1][0]; exit(0 if k['lastUsedAt'] else 1)"
check "最終利用時刻が記録される" "lastUsedAt empty"
# 2つ目のキー (複数発行)
KEY2=$(curl -s -m 5 -X POST "$BASE/me/api-keys" -H "$H" -H "$CT" -d '{"name":"e2e用キー2"}' | J 'import sys,json; d=json.load(sys.stdin)["data"]; print(d.get("key",""))')
[ "$KEY2" != "$KEY1" ] && [ -n "$KEY2" ]; check "2つ目のキーを発行 (複数管理)" "key2=$KEY2"
curl -s -m 5 "$BASE/me/api-keys" -H "$H" | J 'import sys,json; d=json.load(sys.stdin)["data"]; exit(0 if len(d)==2 else 1)'
check "キー一覧に2件" "count != 2"
# 名前変更
curl -s -m 5 -X PATCH "$BASE/me/api-keys/$KID1" -H "$H" -H "$CT" -d '{"name":"e2e用キー(改名)"}' | J 'import sys,json; d=json.load(sys.stdin)["data"]; exit(0 if d["name"]=="e2e用キー(改名)" else 1)'
check "キー名の変更" "unexpected"
# 無効化 → 403
curl -s -m 5 -X POST "$BASE/me/api-keys/$KID1/toggle" -H "$H" > /dev/null
curl -s -m 5 -o /dev/null -w "%{http_code}" "$BASE/me" -H "X-API-Key: $KEY1" | grep -q 403
check "無効化されたキーは拒否 (403)" "not 403"
curl -s -m 5 -X POST "$BASE/me/api-keys/$KID1/toggle" -H "$H" > /dev/null
curl -s -m 5 -o /dev/null -w "%{http_code}" "$BASE/me" -H "X-API-Key: $KEY1" | grep -q 200
check "再有効化で使用可能" "not 200"
# 再生成 → 旧キー無効、新キー有効
KEY3=$(curl -s -m 5 -X POST "$BASE/me/api-keys/$KID1/regenerate" -H "$H" | J 'import sys,json; d=json.load(sys.stdin)["data"]; print(d.get("key",""))')
[ "$KEY3" != "$KEY1" ]; check "再生成で新キー発行" "same key"
curl -s -m 5 -o /dev/null -w "%{http_code}" "$BASE/me" -H "X-API-Key: $KEY1" | grep -q 403
check "再生成後、旧キーは拒否" "not 403"
curl -s -m 5 -o /dev/null -w "%{http_code}" "$BASE/me" -H "X-API-Key: $KEY3" | grep -q 200
check "新キーで認証可能" "not 200"
# 削除 → キー無効 (2つとも削除して後始末)
KID2=$(curl -s -m 5 "$BASE/me/api-keys" -H "$H" | J 'import sys,json; d=json.load(sys.stdin)["data"]; print([x["id"] for x in d if x["name"]=="e2e用キー2"][0])')
curl -s -m 5 -X DELETE "$BASE/me/api-keys/$KID2" -H "$H" > /dev/null
curl -s -m 5 -o /dev/null -w "%{http_code}" "$BASE/me" -H "X-API-Key: $KEY2" | grep -q 403
check "削除されたキーは拒否 (403)" "not 403"
curl -s -m 5 -X DELETE "$BASE/me/api-keys/$KID1" -H "$H" > /dev/null
curl -s -m 5 "$BASE/me/api-keys" -H "$H" | J 'import sys,json; d=json.load(sys.stdin)["data"]; exit(0 if len(d)==0 else 1)'
check "全キー削除後の一覧は空" "keys remain"

echo "== [2] チケットテンプレート (バージョン管理) =="
TID=$(curl -s -m 5 -X POST "$BASE/templates" -H "$H" -H "$CT" -d '{"name":"問い合わせ(新規)","title":"問い合わせ: {{件名}}","body":"## お問い合わせ内容\n- 状況:\n- 希望対応日:\n","tags":["標準"]}' | J 'import sys,json; d=json.load(sys.stdin); print(d.get("data",{}).get("id",0))')
[ "$TID" != "0" ] && [ -n "$TID" ]; check "テンプレート作成" "id=$TID"
curl -s -m 5 -X POST "$BASE/templates" -H "$H" -H "$CT" -d '{"name":"問い合わせ(新規)"}' > /dev/null
curl -s -m 5 "$BASE/templates" -H "$H" | J "import sys,json; d=json.load(sys.stdin)['data']; exit(0 if any(t['id']==$TID and t['name']=='問い合わせ(新規)' and t['version']==1 for t in d) else 1)"
check "テンプレート一覧 (初回は version 1)" "not found / version!=1"
curl -s -m 5 -X PATCH "$BASE/templates/$TID" -H "$H" -H "$CT" -d '{"name":"問い合わせ(新規・改)","title":"","body":"改訂本文","tags":["標準","改訂"]}' | J 'import sys,json; d=json.load(sys.stdin)["data"]; exit(0 if d["name"]=="問い合わせ(新規・改)" and d["tags"]==["標準","改訂"] and d["version"]==2 else 1)'
check "テンプレート編集 (version 2 にインクリメント)" "version!=2"
curl -s -m 5 "$BASE/templates/$TID/versions" -H "$H" | J "import sys,json; d=json.load(sys.stdin)['data']; exit(0 if any(v['version']==1 and v['name']=='問い合わせ(新規)' for v in d) else 1)"
check "バージョン履歴 (旧版スナップショット保存)" "v1 snapshot missing"

echo "== [3] チケット追加・編集 =="
curl -s -m 5 -X POST "$BASE/tickets" -H "$H" -H "$CT" -d '{"title":"   ","customer":"X社"}' | J 'import sys,json; d=json.load(sys.stdin); exit(0 if not d["success"] else 1)'
check "空件名(空白のみ)は拒否" "accepted"
TICKET_ID=$(curl -s -m 5 -X POST "$BASE/tickets" -H "$H" -H "$CT" -d "{\"title\":\"E2Eテスト問い合わせ\",\"customer\":\"株式会社テスト\",\"source\":\"メール\",\"status\":\"new\",\"priority\":\"high\",\"deadline\":\"2026-12-31\",\"tags\":[\"e2e\",\"請求\"],\"description\":\"## 内容\\n- テスト\",\"stakeholderIds\":[1],\"templateId\":$TID,\"templateVersion\":2}" | J 'import sys,json; d=json.load(sys.stdin)["data"]; print(d["id"])')
[ -n "$TICKET_ID" ]; check "チケット作成 (テンプレート v2 を指定)" "id=$TICKET_ID"

curl -s -m 5 "$BASE/tickets/$TICKET_ID" -H "$H" | J "import sys,json; d=json.load(sys.stdin)['data']; t=d['ticket']; tm=d['template']; exit(0 if t['templateId']==$TID and t['templateVersion']==2 and tm and tm['id']==$TID and tm['version']==2 and tm['name']=='問い合わせ(新規・改)' else 1)"
check "チケット詳細 (使用テンプレート v2 が記録される)" "template info mismatch"

curl -s -m 5 -X PATCH "$BASE/tickets/$TICKET_ID" -H "$H" -H "$CT" -d '{"title":"E2Eテスト問い合わせ(更新)","customer":"株式会社テスト","source":"電話","status":"in_progress","priority":"urgent","deadline":"2026-12-31","assigneeId":1,"tags":["e2e"],"description":"対応中","stakeholderIds":[1]}' | J 'import sys,json; d=json.load(sys.stdin)["data"]; exit(0 if d["status"]=="in_progress" and d["priority"]=="urgent" and d["tags"]==["e2e"] and d["templateId"]=='$TID' and d["templateVersion"]==2 else 1)'
check "チケット編集 (テンプレート参照は保持)" "template ref lost"

echo "== [3.5] テンプレート削除後も参照が残る =="
curl -s -m 5 -X DELETE "$BASE/templates/$TID" -H "$H" > /dev/null
curl -s -m 5 "$BASE/templates" -H "$H" | J "import sys,json; d=json.load(sys.stdin)['data']; exit(0 if all(t['id']!=$TID for t in d) else 1)"
check "テンプレート削除" "still exists"
curl -s -m 5 "$BASE/tickets/$TICKET_ID" -H "$H" | J "import sys,json; d=json.load(sys.stdin)['data']; tm=d['template']; exit(0 if tm and tm['id']==$TID and tm['version']==2 else 1)"
check "削除後もチケットにテンプレート参照が残る" "template ref missing"

N=$(curl -s -m 5 "$BASE/tickets/$TICKET_ID/history" -H "$H" | J 'import sys,json; print(len(json.load(sys.stdin)["data"]))')
[ "$N" -ge 2 ]; check "変更履歴の記録 (${N}件)" "rows=$N"

curl -s -m 5 -X POST "$BASE/tickets/$TICKET_ID/comments" -H "$H" -H "$CT" -d '{"body":"顧客に確認中"}' | J 'import sys,json; d=json.load(sys.stdin)["data"]; exit(0 if d["author"]["displayName"]=="管理者" else 1)'
check "コメント追加" "unexpected response"

echo "== [4] タイマー =="
curl -s -m 5 -X POST "$BASE/tickets/$TICKET_ID/timer/toggle" -H "$H" | J 'import sys,json; d=json.load(sys.stdin)["data"]; exit(0 if d["running"] else 1)'
check "タイマー開始" "not running"
sleep 2
curl -s -m 5 -X POST "$BASE/tickets/$TICKET_ID/timer/toggle" -H "$H" | J 'import sys,json; d=json.load(sys.stdin)["data"]; exit(0 if not d["running"] else 1)'
check "タイマー停止" "still running"
curl -s -m 5 "$BASE/me/timers" -H "$H" | J 'import sys,json; d=json.load(sys.stdin)["data"]; exit(0 if len(d)>=1 else 1)'
check "タイマー一覧" "0 timers"
curl -s -m 5 "$BASE/dashboard" -H "$H" | J 'import sys,json; d=json.load(sys.stdin)["data"]; exit(0 if d["todaySeconds"]>0 and len(d["myOpen"])>=1 else 1)'
check "ダッシュボード集計 (対応時間/自分のチケット)" "todaySeconds or myOpen empty"

echo "== [5] 検索・フィルタ =="
curl -s -m 5 "$BASE/tickets?q=E2E" -H "$H" | J 'import sys,json; d=json.load(sys.stdin)["data"]; exit(0 if d["total"]>=1 else 1)'
check "キーワード検索" "no hits"
curl -s -m 5 "$BASE/tickets?tag=e2e" -H "$H" | J 'import sys,json; d=json.load(sys.stdin)["data"]; exit(0 if d["total"]>=1 else 1)'
check "タグ検索" "no hits"
curl -s -m 5 "$BASE/tickets?status=in_progress" -H "$H" | J 'import sys,json; d=json.load(sys.stdin)["data"]; exit(0 if d["total"]>=1 else 1)'
check "ステータスフィルタ" "no hits"

echo "== [5.5] 完了/完了以外フィルタ =="
DID=$(curl -s -m 5 -X POST "$BASE/tickets" -H "$H" -H "$CT" -d '{"title":"完了フィルタ確認","status":"closed"}' | J 'import sys,json; print(json.load(sys.stdin)["data"]["id"])')
curl -s -m 5 "$BASE/tickets?status=done" -H "$H" | J "import sys,json; d=json.load(sys.stdin)['data']; exit(0 if any(t['id']==$DID for t in d['tickets']) else 1)"
check "status=done (完了のみ) に含まれる" "not found"
curl -s -m 5 "$BASE/tickets?status=active" -H "$H" | J "import sys,json; d=json.load(sys.stdin)['data']; exit(0 if all(t['id']!=$DID for t in d['tickets']) else 1)"
check "status=active (完了以外) に含まれない" "should be excluded"
curl -s -m 5 -X DELETE "$BASE/tickets/$DID" -H "$H" > /dev/null

echo "== [6] 履歴復元 =="
HID=$(curl -s -m 5 "$BASE/tickets/$TICKET_ID/history" -H "$H" | J 'import sys,json; print(json.load(sys.stdin)["data"][-1]["id"])')
curl -s -m 5 -X POST "$BASE/tickets/$TICKET_ID/history/$HID/apply" -H "$H" | J 'import sys,json; d=json.load(sys.stdin)["data"]; exit(0 if d["status"]=="new" else 1)'
check "履歴復元 (new に戻る)" "status != new"

echo "== [7] ナレッジ =="
KID=$(curl -s -m 5 -X POST "$BASE/knowledge" -H "$H" -H "$CT" -d '{"title":"請求書の再発行手順","body":"この記事はE2Eテスト用です。請求書の再発行手順。","tags":["e2e"]}' | J 'import sys,json; d=json.load(sys.stdin)["data"]; print(d["id"])')
[ -n "$KID" ]; check "ナレッジ作成" "id=$KID"
curl -s -m 5 "$BASE/knowledge/$KID" -H "$H" | J 'import sys,json; d=json.load(sys.stdin)["data"]["article"]; exit(0 if d["title"]=="請求書の再発行手順" else 1)'
check "ナレッジ詳細" "unexpected response"

SEARCH_ENABLED="unknown"
# インデックス反映は非同期のため、ヒットするまで最大10秒ポーリングする
FOUND=1
for i in $(seq 1 10); do
  if curl -s -m 10 -X POST "$BASE/knowledge/search" -H "$H" -H "$CT" -d '{"q":"E2Eナレッジ","limit":5}' | J "import sys,json; d=json.load(sys.stdin)['data']; exit(0 if d['enabled'] and any(h['id']==$KID for h in d['hits']) else 1)" 2>/dev/null; then
    FOUND=0
    break
  fi
  sleep 1
done
[ "$FOUND" -eq 0 ]; check "ナレッジ検索 (インデックス同期)" "no hits within 10s"
SEARCH_ENABLED=$(curl -s -m 10 -X POST "$BASE/knowledge/search" -H "$H" -H "$CT" -d '{"q":"E2Eナレッジ","limit":5}' | J 'import sys,json; d=json.load(sys.stdin)["data"]; print(d["enabled"])' 2>/dev/null || echo "unknown")
if [ "$SEARCH_ENABLED" = "True" ]; then
  # 1文字誤字 (行→キ) でもタイトルへヒットすることを確認
  curl -s -m 10 -X POST "$BASE/knowledge/search" -H "$H" -H "$CT" -d '{"q":"請求書の再発キ手順","limit":5}' | J "import sys,json; d=json.load(sys.stdin)['data']; exit(0 if d['enabled'] and any(h['id']==$KID for h in d['hits']) else 1)"
  check "曖昧検索 (誤字でもヒット)" "no hits"
else
  echo "  skip: 曖昧検索 (meilisearch 未接続, enabled=$SEARCH_ENABLED)"
fi
curl -s -m 5 -X PATCH "$BASE/knowledge/$KID" -H "$H" -H "$CT" -d '{"title":"請求書の再発行手順(更新)","body":"更新済み本文","tags":["e2e"]}' | J 'import sys,json; d=json.load(sys.stdin)["data"]; exit(0 if d["title"]=="請求書の再発行手順(更新)" else 1)'
check "ナレッジ編集" "unexpected response"
curl -s -m 5 -X DELETE "$BASE/knowledge/$KID" -H "$H" > /dev/null
curl -s -m 5 -o /dev/null -w "%{http_code}" "$BASE/knowledge/$KID" -H "$H" | grep -q 404
check "ナレッジ削除 (404確認)" "not 404"

echo "== [8] チケット削除 =="
curl -s -m 5 -X DELETE "$BASE/tickets/$TICKET_ID" -H "$H" > /dev/null
curl -s -m 5 -o /dev/null -w "%{http_code}" "$BASE/tickets/$TICKET_ID" -H "$H" | grep -q 404
check "チケット削除 (404確認)" "not 404"
python3 -c "
import sqlite3, sys
con = sqlite3.connect('$DB_PATH')
orphans = list(con.execute('SELECT COUNT(*) FROM ticket_comments'))[0][0] + list(con.execute('SELECT COUNT(*) FROM ticket_timers'))[0][0] + list(con.execute('SELECT COUNT(*) FROM ticket_histories'))[0][0] + list(con.execute('SELECT COUNT(*) FROM ticket_stakeholders'))[0][0]
sys.exit(0 if orphans == 0 else 1)
"
check "削除後の関連データ (コメント/タイマー/履歴) 掃除" "orphan rows remain"

echo ""
echo "================================================"
echo "  RESULT: $PASS passed, $FAIL failed"
echo "================================================"
[ "$FAIL" -eq 0 ] && echo "ALL_OK" || echo "SOME_FAILED"
exit $([ "$FAIL" -eq 0 ] && echo 0 || echo 1)
