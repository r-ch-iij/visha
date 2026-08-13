<template>
  <div>
    <div class="page-title">
      <h1>チケットテンプレート</h1>
      <button class="btn-primary" @click="openCreate">+ テンプレート作成</button>
    </div>

    <div class="card">
      <p class="muted note">
        チケット作成時に使えるMarkdownテンプレート。GitHubのissueテンプレートのような使い方ができます。
      </p>
      <div v-for="t in templates" :key="t.id" class="template-row">
        <div class="template-main">
          <div class="template-name">
            {{ t.name }}
            <span class="version-badge">v{{ t.version }}</span>
          </div>
          <div class="muted">
            タイトル: {{ t.title || '(未指定)' }}
            <span v-for="tag in t.tags" :key="tag" class="tag">{{ tag }}</span>
          </div>
          <div class="template-body markdown-body">
            <MarkdownView :source="t.body || '_(本文なし)_'" />
          </div>
        </div>
        <div class="template-actions">
          <button class="btn-sm" @click="openVersions(t)">履歴</button>
          <button class="btn-sm" @click="openEdit(t)">編集</button>
          <button class="btn-sm btn-danger" @click="del(t.id)">削除</button>
        </div>
      </div>
      <p v-if="!templates.length" class="muted">テンプレートはまだありません</p>
    </div>

    <div v-if="versionsTarget" class="modal-backdrop" @click.self="versionsTarget = null">
      <div class="modal">
        <h2>バージョン履歴: {{ versionsTarget.name }}</h2>
        <p class="muted">編集のたびに旧バージョンが保存されます。最新は v{{ versionsTarget.version }}。</p>
        <div v-for="v in versionRows" :key="v.id" class="version-row">
          <div class="version-head">
            <span class="version-badge">v{{ v.version }}</span>
            <span class="muted">{{ fmtDateTime(v.createdAt) }}</span>
          </div>
          <div class="muted">
            タイトル: {{ v.title || '(未指定)' }}
            <span v-for="tag in v.tags" :key="tag" class="tag">{{ tag }}</span>
          </div>
          <div class="version-body markdown-body">
            <MarkdownView :source="v.body || '_(本文なし)_'" />
          </div>
        </div>
        <p v-if="!versionRows.length" class="muted">履歴はありません</p>
        <div class="modal-actions">
          <button @click="versionsTarget = null">閉じる</button>
        </div>
      </div>
    </div>

    <div v-if="editor" class="modal-backdrop" @click.self="editor = null">
      <div class="modal">
        <h2>{{ editor.id ? 'テンプレートを編集' : 'テンプレートを作成' }}</h2>
        <div class="form-row">
          <div>
            <label>テンプレート名 *</label>
            <input v-model="editor.name" type="text" placeholder="例: 問い合わせ(新規)" />
          </div>
        </div>
        <div class="form-row">
          <div>
            <label>デフォルトの件名 (省略可)</label>
            <input v-model="editor.title" type="text" placeholder="例: 請求についてのお問い合わせ" />
          </div>
          <div>
            <label>タグ (カンマ区切り)</label>
            <input v-model="editor.tagsText" type="text" placeholder="例: 請求, 重要" />
          </div>
        </div>
        <div class="form-row">
          <div>
            <label>本文 (Markdown)</label>
            <textarea v-model="editor.body" rows="12" style="font-family: monospace"></textarea>
          </div>
        </div>
        <p v-if="editorError" class="error">{{ editorError }}</p>
        <div class="modal-actions">
          <button @click="editor = null">キャンセル</button>
          <button class="btn-primary" @click="save" :disabled="saving">保存</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { api } from '../api'
import { fmtDateTime } from '../constants'
import { useToastStore } from '../stores/toast'
import MarkdownView from './MarkdownView.vue'

const toast = useToastStore()
const templates = ref([])
const editor = ref(null)
const saving = ref(false)
const editorError = ref('')
const versionsTarget = ref(null)
const versionRows = ref([])

async function load() {
  templates.value = await api.get('/templates')
}

async function openVersions(t) {
  versionsTarget.value = t
  versionRows.value = await api.get(`/templates/${t.id}/versions`)
}

function openCreate() {
  editor.value = { id: null, name: '', title: '', body: '', tagsText: '' }
  editorError.value = ''
}

function openEdit(t) {
  editor.value = {
    id: t.id,
    name: t.name,
    title: t.title || '',
    body: t.body || '',
    tagsText: (t.tags || []).join(', '),
  }
  editorError.value = ''
}

async function save() {
  if (!editor.value.name.trim()) {
    editorError.value = 'テンプレート名を入力してください'
    return
  }
  saving.value = true
  editorError.value = ''
  const payload = {
    name: editor.value.name,
    title: editor.value.title,
    body: editor.value.body,
    tags: editor.value.tagsText.split(',').map((s) => s.trim()).filter(Boolean),
  }
  try {
    if (editor.value.id) {
      await api.patch(`/templates/${editor.value.id}`, payload)
      toast.success('テンプレートを更新しました')
    } else {
      await api.post('/templates', payload)
      toast.success('テンプレートを作成しました')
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
  if (!confirm('このテンプレートを削除しますか?')) return
  await api.del(`/templates/${id}`)
  toast.success('削除しました')
  load()
}

onMounted(load)
</script>

<style scoped lang="scss">
.note {
  margin-top: 0;
}

.template-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  padding: 12px 0;
  border-bottom: 1px dashed var(--border);

  .template-main {
    flex: 1;
    min-width: 0;
  }

.template-name {
  font-weight: 600;
  font-size: 14px;
  margin-bottom: 2px;
}

.version-badge {
  display: inline-block;
  background: #e5e7eb;
  color: #374151;
  border-radius: 999px;
  padding: 0 8px;
  font-size: 11px;
  font-weight: 600;
  vertical-align: middle;
}

.version-row {
  padding: 10px 0;
  border-bottom: 1px dashed var(--border);

  .version-head {
    display: flex;
    align-items: center;
    gap: 10px;
    margin-bottom: 2px;
  }

  .version-body {
    margin-top: 6px;
    padding: 10px 12px;
    background: #fafbfc;
    border-radius: 8px;
    border: 1px solid var(--border);
    font-size: 13px;
  }
}

  .template-body {
    margin-top: 6px;
    padding: 10px 12px;
    background: #fafbfc;
    border-radius: 8px;
    border: 1px solid var(--border);
    max-height: 160px;
    overflow-y: auto;
    font-size: 13px;
  }

  .template-actions {
    display: flex;
    gap: 6px;
  }
}

.error {
  color: var(--danger);
  font-size: 13px;
}
</style>
