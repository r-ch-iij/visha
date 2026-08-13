<template>
  <div>
    <div class="page-title">
      <h1>ナレッジ</h1>
      <div class="page-actions">
        <button class="btn-sm" @click="openPaste()">ナレッジを貼り付け</button>
        <button class="btn-primary" @click="openCreate">+ 記事を作成</button>
      </div>
    </div>

    <div class="card search-box">
      <div class="search-tabs">
        <button :class="{ active: mode === 'knowledge' }" @click="switchMode('knowledge')">ナレッジ</button>
        <button :class="{ active: mode === 'comments' }" @click="switchMode('comments')">対応ログ</button>
      </div>
      <input
        v-model="query"
        type="search"
        :placeholder="mode === 'knowledge' ? '曖昧検索 (例: 請求 再発行) — Enterで検索' : '対応ログの曖昧検索 (例: 返信 手続き) — Enterで検索'"
        @keyup.enter="doSearch"
      />
      <button class="btn-primary" @click="doSearch" :disabled="searching">{{ searching ? '検索中...' : '検索' }}</button>
      <span v-if="searchMessage" class="muted">{{ searchMessage }}</span>
    </div>

    <div v-if="searching" class="empty">検索中...</div>

    <!-- 対応ログ検索結果 -->
    <template v-else-if="mode === 'comments' && searchResult">
      <div class="card section search-results">
        <h2>対応ログ検索結果 ({{ searchResult.hits.length }}件)</h2>
        <div v-for="h in searchResult.hits" :key="h.id" class="hit">
          <RouterLink class="hit-title" :to="`/tickets/${h.ticketId}`" v-html="sanitizeHit(h.formattedTicketTitle || h.ticketTitle)"></RouterLink>
          <div class="muted">{{ fmtDateTime(new Date(h.createdAt * 1000).toISOString()) }} / {{ h.authorName }}</div>
          <div class="hit-body" v-html="sanitizeHit(h.formattedBody || h.body)"></div>
        </div>
        <p v-if="!searchResult.hits.length" class="muted">該当する対応ログがありません</p>
        <button class="btn-sm" @click="clearSearch">一覧に戻る</button>
      </div>
    </template>

    <template v-else-if="searchResult">
      <div class="card section search-results">
        <h2>検索結果 ({{ searchResult.hits.length }}件)</h2>
        <div v-for="h in searchResult.hits" :key="h.id" class="hit" @click="openArticle(h.id)">
          <div class="hit-title" v-html="sanitizeHit(h.formattedTitle || h.title)"></div>
          <div class="hit-body" v-html="sanitizeHit(h.formattedBody || h.body)"></div>
          <div>
            <span v-for="tag in h.tags" :key="tag" class="tag">{{ tag }}</span>
          </div>
        </div>
        <p v-if="!searchResult.hits.length" class="muted">該当する記事がありません</p>
        <button class="btn-sm" @click="clearSearch">一覧に戻る</button>
      </div>
    </template>

    <template v-else>
      <div class="card section">
        <h2>記事一覧</h2>
        <div v-for="a in articles" :key="a.id" class="article-row">
          <div class="article-main" @click="openArticle(a.id)">
            <div class="article-title">{{ a.title }}</div>
            <div class="muted">更新: {{ fmtDateTime(a.updatedAt) }} / {{ a.author?.displayName }}</div>
            <div>
              <span v-for="tag in a.tags" :key="tag" class="tag">{{ tag }}</span>
            </div>
          </div>
          <div class="article-actions">
            <button class="btn-sm" @click="openEdit(a)">編集</button>
            <button class="btn-sm btn-danger" @click="del(a.id)">削除</button>
          </div>
        </div>
        <p v-if="!articles.length" class="muted">記事はまだありません。曖昧検索の対象になります。</p>
      </div>
    </template>

    <div v-if="pasteModal" class="modal-backdrop" @click.self="closePaste">
      <div class="modal paste-modal">
        <h2>ナレッジを貼り付け</h2>
        <p class="muted">
          LLMが生成したナレッジ形式のMarkdownを貼り付けて保存できます。
          <button class="btn-sm link-btn" @click="showExample = !showExample">{{ showExample ? '例を隠す' : '形式の例' }}</button>
        </p>
        <div v-if="showExample" class="example-box">
          <pre>{{ PASTE_EXAMPLE }}</pre>
          <p class="muted">
            `title` は必須。`tags` はカンマ区切り(省略可)。本文はそのままMarkdown本文になります。
            先頭が `{` の場合はJSON形式 (`{"title": "...", "tags": [...], "body": "..."}`) も受け付けます。
          </p>
        </div>
        <div class="form-row">
          <div>
            <label>貼り付け内容</label>
            <textarea
              v-model="pasteText"
              rows="12"
              class="paste-textarea"
              placeholder="---&#10;title: &#10;tags: &#10;---&#10;&#10;本文..."
            ></textarea>
          </div>
        </div>
        <p v-if="pasteError" class="error">{{ pasteError }}</p>
        <div v-if="parsed" class="parse-preview">
          <div class="preview-head">
            <strong>{{ parsed.title }}</strong>
            <span v-for="tag in parsed.tags" :key="tag" class="tag">{{ tag }}</span>
          </div>
          <div class="markdown-body"><MarkdownView :source="parsed.body || '_(本文なし)_'" /></div>
        </div>
        <div class="modal-actions">
          <button @click="closePaste">キャンセル</button>
          <button v-if="!parsed" class="btn-primary" @click="parsePaste" :disabled="!pasteText.trim()">解析</button>
          <template v-else>
            <button @click="parsed = null">修正</button>
            <button class="btn-primary" @click="savePaste" :disabled="saving">この内容で保存</button>
          </template>
        </div>
      </div>
    </div>

    <div v-if="editor" class="modal-backdrop" @click.self="editor = null">
      <div class="modal article-editor">
        <h2>{{ editor.id ? '記事を編集' : '記事を作成' }}</h2>
        <div class="form-row">
          <div>
            <label>タイトル *</label>
            <input v-model="editor.title" type="text" />
          </div>
        </div>
        <div class="form-row">
          <div>
            <label>タグ (カンマ区切り)</label>
            <input v-model="editor.tagsText" type="text" placeholder="例: 請求, FAQ" />
          </div>
        </div>
        <div class="form-row">
          <div>
            <label>本文 (Markdown)</label>
            <textarea v-model="editor.body" rows="14" style="font-family: monospace"></textarea>
          </div>
        </div>
        <p v-if="editorError" class="error">{{ editorError }}</p>
        <div class="modal-actions">
          <button @click="editor = null">キャンセル</button>
          <button class="btn-primary" @click="saveArticle" :disabled="saving">保存</button>
        </div>
      </div>
    </div>

    <div v-if="viewer" class="modal-backdrop" @click.self="viewer = null">
      <div class="modal article-viewer">
        <h2>{{ viewer.title }}</h2>
        <div class="muted">
          更新: {{ fmtDateTime(viewer.updatedAt) }} / {{ viewer.author?.displayName }}
          <span v-for="tag in viewer.tags" :key="tag" class="tag">{{ tag }}</span>
        </div>
        <MarkdownView :source="viewer.body" />
        <div class="modal-actions">
          <button @click="viewer = null">閉じる</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import DOMPurify from 'dompurify'
import { api } from '../api'
import { fmtDateTime } from '../constants'
import { useToastStore } from '../stores/toast'
import MarkdownView from './MarkdownView.vue'

const route = useRoute()

// 検索スニペットはMeilisearchのハイライトHTMLを含むため、
// ハイライト用タグ以外を許可しないホワイトリスト方式でサニタイズする
const SNIPPET_TAGS = ['em', 'mark', 'strong', 'b', 'br', 'p']
function sanitizeHit(html) {
  return DOMPurify.sanitize(html || '', { ALLOWED_TAGS: SNIPPET_TAGS, ALLOWED_ATTR: [] })
}

const toast = useToastStore()
const articles = ref([])
const query = ref('')
const searching = ref(false)
const searchResult = ref(null)
const searchMessage = ref('')
const mode = ref('knowledge')
const editor = ref(null)
const viewer = ref(null)
const saving = ref(false)
const editorError = ref('')
const pasteModal = ref(false)
const pasteText = ref('')
const pasteError = ref('')
const parsed = ref(null)
const showExample = ref(false)

const PASTE_EXAMPLE = `---
title: 借受製品の動作確認手順
tags: 検証, 初期確認
---

借受時に電源投入、起動、基本機能の動作を確認し、結果を記録する。`

function openPaste(initialText) {
  pasteText.value = typeof initialText === 'string' ? initialText : ''
  pasteError.value = ''
  parsed.value = null
  showExample.value = false
  pasteModal.value = true
}

function closePaste() {
  pasteModal.value = false
  parsed.value = null
}

function splitTags(s) {
  if (Array.isArray(s)) return s.map((x) => String(x).trim()).filter(Boolean)
  if (typeof s === 'string') {
    return s
      .split(/[,、\s]+/)
      .map((x) => x.trim())
      .filter(Boolean)
  }
  return []
}

// 貼り付け形式:
//  1) front-matter形式 (--- で囲んだ title/tags + Markdown本文)
//  2) JSON形式 ({"title": "...", "tags": [...], "body": "..."})
//  3) チケット抽出形式 (チケット詳細「ナレッジを抽出」の出力をそのまま)
function parsePaste() {
  pasteError.value = ''
  parsed.value = null
  const text = pasteText.value.trim()
  if (!text) return
  try {
    if (text.startsWith('{')) {
      const j = JSON.parse(text)
      const title = String(j.title || '').trim()
      if (!title) throw new Error('title が指定されていません')
      parsed.value = { title, tags: splitTags(j.tags), body: String(j.body || '').trim() }
      return
    }
    // チケット抽出形式: 先頭が "# チケット #N: タイトル" の見出し
    const head = text.match(/^# チケット #\d+:\s*(.+)$/m)
    if (head) {
      const title = head[1].trim()
      if (!title) throw new Error('タイトルが抽出できませんでした')
      const tagLine = text.match(/^- タグ:\s*(.*)$/m)
      const tags = tagLine ? splitTags(tagLine[1]) : []
      parsed.value = { title, tags: tags.filter((x) => x !== '-'), body: text }
      return
    }
    const fm = text.match(/^---\r?\n([\s\S]*?)\r?\n---\r?\n?([\s\S]*)$/)
    if (!fm) {
      throw new Error('形式が正しくありません。先頭を --- で囲んだ front-matter 形式にしてください')
    }
    const meta = {}
    for (const line of fm[1].split(/\r?\n/)) {
      const m = line.match(/^([A-Za-z0-9_\u3040-\u30ff\u3400-\u9fff]+)\s*:\s*(.*)$/)
      if (m) meta[m[1].toLowerCase()] = m[2].trim()
    }
    const title = (meta.title || '').trim()
    if (!title) {
      throw new Error('title が指定されていません。front-matter に title を入れてください')
    }
    parsed.value = { title, tags: splitTags(meta.tags || ''), body: (fm[2] || '').trim() }
  } catch (e) {
    pasteError.value = e.message
  }
}

async function savePaste() {
  saving.value = true
  pasteError.value = ''
  try {
    await api.post('/knowledge', parsed.value)
    toast.success('ナレッジ記事を作成しました')
    closePaste()
    load()
  } catch (e) {
    pasteError.value = e.message
  } finally {
    saving.value = false
  }
}

async function load() {
  const d = await api.get('/knowledge?perPage=100')
  articles.value = d.articles
}

// チケット詳細「ナレッジを抽出」からの直接受け渡し (/knowledge?paste=1)
function handlePasteFromTicket() {
  if (!route.query.paste) return
  const saved = sessionStorage.getItem('visha_paste')
  sessionStorage.removeItem('visha_paste')
  if (saved) {
    openPaste(saved)
  }
}

async function doSearch() {
  const q = query.value.trim()
  if (!q) {
    clearSearch()
    return
  }
  searching.value = true
  searchMessage.value = ''
  try {
    if (mode.value === 'comments') {
      const d = await api.post('/comments/search', { q, limit: 20 })
      searchResult.value = d
      if (!d.enabled) searchMessage.value = d.message || 'Meilisearch未接続'
    } else {
      const d = await api.post('/knowledge/search', { q, limit: 20 })
      searchResult.value = d
      if (!d.enabled) searchMessage.value = d.message || 'Meilisearch未接続'
    }
  } catch (e) {
    searchMessage.value = e.message
    searchResult.value = { hits: [] }
  } finally {
    searching.value = false
  }
}

function switchMode(m) {
  if (mode.value === m) return
  mode.value = m
  clearSearch()
}

function clearSearch() {
  searchResult.value = null
  searchMessage.value = ''
  query.value = ''
}

function openCreate() {
  editor.value = { id: null, title: '', body: '', tagsText: '' }
  editorError.value = ''
}

function openEdit(a) {
  editor.value = {
    id: a.id,
    title: a.title,
    body: a.body,
    tagsText: (a.tags || []).join(', '),
  }
  editorError.value = ''
}

async function openArticle(id) {
  const d = await api.get(`/knowledge/${id}`)
  viewer.value = { ...d.article, tags: d.tags }
}

async function saveArticle() {
  if (!editor.value.title.trim()) {
    editorError.value = 'タイトルを入力してください'
    return
  }
  saving.value = true
  editorError.value = ''
  const payload = {
    title: editor.value.title,
    body: editor.value.body,
    tags: editor.value.tagsText.split(',').map((s) => s.trim()).filter(Boolean),
  }
  try {
    if (editor.value.id) {
      await api.patch(`/knowledge/${editor.value.id}`, payload)
      toast.success('記事を更新しました')
    } else {
      await api.post('/knowledge', payload)
      toast.success('記事を作成しました')
    }
    editor.value = null
    load()
  } catch (e) {
    editorError.value = e.message
  } finally {
    saving.value = false
  }
}

async function del(id) {
  if (!confirm('この記事を削除しますか?')) return
  await api.del(`/knowledge/${id}`)
  toast.success('削除しました')
  load()
}

onMounted(() => {
  load()
  handlePasteFromTicket()
})
</script>

<style scoped lang="scss">
.search-box {
  display: flex;
  gap: 8px;
  margin-bottom: 16px;

  input {
    flex: 1;
  }
}

.section {
  h2 {
    font-size: 14px;
    margin: 0 0 10px;
    color: var(--text-muted);
    text-transform: uppercase;
    letter-spacing: 0.03em;
  }
}

.hit {
  padding: 10px 0;
  border-bottom: 1px dashed var(--border);
  cursor: pointer;

  &:hover .hit-title {
    color: var(--primary);
  }

  .hit-title {
    font-weight: 600;
    font-size: 14px;
  }

  .hit-body {
    font-size: 13px;
    color: var(--text-muted);
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }
}

.article-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 0;
  border-bottom: 1px dashed var(--border);

  .article-main {
    cursor: pointer;
    flex: 1;
  }

  .article-title {
    font-weight: 600;
    font-size: 14px;
  }

  .article-actions {
    display: flex;
    gap: 6px;
  }
}

.error {
  color: var(--danger);
  font-size: 13px;
}

.page-actions {
  display: flex;
  gap: 8px;
}

.paste-modal {
  max-width: 760px;
}

.link-btn {
  border: none;
  background: none;
  color: var(--primary);
  padding: 0;
  font-size: 12px;
  text-decoration: underline;

  &:hover {
    background: none;
  }
}

.example-box {
  background: #fafbfc;
  border: 1px solid var(--border);
  border-radius: 8px;
  padding: 10px 14px;
  margin-bottom: 12px;

  pre {
    margin: 0 0 6px;
    font-family: monospace;
    font-size: 12px;
    line-height: 1.5;
    white-space: pre-wrap;
  }

  p {
    margin: 0;
    font-size: 12px;
  }
}

.paste-textarea {
  width: 100%;
  font-family: monospace;
  font-size: 12px;
  line-height: 1.5;
}

.parse-preview {
  margin-top: 12px;
  padding: 12px 14px;
  background: #fafbfc;
  border: 1px solid var(--border);
  border-radius: 8px;

  .preview-head {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
    margin-bottom: 8px;

    strong {
      font-size: 14px;
    }
  }
}

.article-viewer {
  h2 {
    margin-bottom: 4px;
  }
}
</style>
