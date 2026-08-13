<template>
  <div v-if="ticket">
    <div class="page-title">
      <h1>
        <span class="muted">#{{ ticket.id }}</span>
        {{ ticket.title }}
      </h1>
      <div class="actions">
        <button v-if="isCompleted" class="btn-sm" @click="openExtract">ナレッジをテキストで抽出</button>
        <button v-if="isCompleted" class="btn-sm" @click="exportDirect">ナレッジに直接エクスポート</button>
        <button class="btn-sm" @click="toggleTimer" :class="{ 'btn-primary': running }">
          {{ running ? '■ タイマー停止' : '▶ タイマー開始' }}
        </button>
        <button class="btn-sm" @click="showEdit = true">編集</button>
        <button class="btn-sm btn-danger" @click="del">削除</button>
      </div>
    </div>

    <div class="detail-grid">
      <div class="left">
        <div class="card section">
          <h2>ステータス</h2>
          <div class="status-flow">
            <button
              v-for="s in STATUSES"
              :key="s.key"
              class="status-btn"
              :class="[{ active: ticket.status === s.key }, 'badge-status-' + s.key]"
              @click="changeStatus(s.key)"
            >
              {{ s.label }}
            </button>
          </div>
        </div>

        <div class="card section">
          <h2>
            対応内容
            <button v-if="!editingDescription" class="btn-sm section-edit" @click="openEditDescription">編集</button>
          </h2>
          <template v-if="!editingDescription">
            <MarkdownView :source="ticket.description" v-if="ticket.description" />
            <p v-else class="muted">説明はまだありません</p>
          </template>
          <form v-else @submit.prevent="saveDescription">
            <textarea v-model="descriptionDraft" rows="10" class="description-editor" style="font-family: monospace"></textarea>
            <div class="modal-actions">
              <button type="button" @click="editingDescription = false" :disabled="savingDescription">キャンセル</button>
              <button class="btn-primary" type="submit" :disabled="savingDescription">
                {{ savingDescription ? '保存中...' : '保存' }}
              </button>
            </div>
          </form>
        </div>

        <div class="card section">
          <h2>コメント・対応履歴</h2>
          <div class="comments">
            <div v-for="c in comments" :key="c.id" class="comment">
              <div class="comment-head">
                <strong>{{ c.author?.displayName }}</strong>
                <span class="muted">{{ fmtDateTime(c.createdAt) }}</span>
                <button
                  v-if="auth.user?.id === c.authorId || auth.isAdmin"
                  class="btn-sm delete-btn"
                  @click="deleteComment(c.id)"
                >削除</button>
              </div>
              <div class="comment-body markdown-body"><MarkdownView :source="c.body" /></div>
            </div>
            <div v-if="!comments.length" class="muted">コメントはまだありません</div>
          </div>
          <form class="comment-form" @submit.prevent="addComment">
            <textarea v-model="newComment" rows="3" placeholder="対応内容・コメント (Markdown)"></textarea>
            <button class="btn-primary" type="submit" :disabled="!newComment.trim()">コメントを追加</button>
          </form>
        </div>

        <div class="card section">
          <h2>作業タイマー</h2>
          <table v-if="timers.length">
            <thead>
              <tr>
                <th>開始</th>
                <th>終了</th>
                <th>時間</th>
                <th>担当</th>
                <th>メモ</th>
                <th></th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="tm in timers" :key="tm.id">
                <td>{{ fmtDateTime(tm.startAt) }}</td>
                <td>{{ tm.endAt ? fmtDateTime(tm.endAt) : '実行中' }}</td>
                <td>{{ fmtTimerDuration(tm.startAt, tm.endAt) }}</td>
                <td>{{ tm.assignee?.displayName }}</td>
                <td class="muted">{{ tm.note || '' }}</td>
                <td>
                  <button
                    v-if="auth.user?.id === tm.assigneeId || auth.isAdmin"
                    class="btn-sm"
                    @click="editTimer(tm)"
                  >編集</button>
                  <button
                    v-if="auth.user?.id === tm.assigneeId || auth.isAdmin"
                    class="btn-sm"
                    @click="deleteTimer(tm.id)"
                  >削除</button>
                </td>
              </tr>
            </tbody>
          </table>
          <p v-else class="muted">タイマー記録はありません</p>
        </div>

        <div class="card section">
          <h2>変更履歴 (復元)</h2>
          <div v-for="h in history" :key="h.id" class="history-row">
            <span class="badge" :class="'badge-status-' + h.status">{{ STATUS_MAP[h.status]?.label }}</span>
            <span class="muted">{{ fmtDateTime(h.createdAt) }} {{ h.editor?.displayName }}</span>
            <span class="muted">優先度:{{ PRIORITY_MAP[h.priority]?.label }}</span>
            <button class="btn-sm" @click="applyHistory(h.id)">この状態に復元</button>
          </div>
          <p v-if="!history.length" class="muted">履歴はありません</p>
        </div>
      </div>

      <aside class="right">
        <div class="card section">
          <h2>情報</h2>
          <dl class="info">
            <dt>借受企業</dt>
            <dd>{{ ticket.customer || '-' }}</dd>
            <dt>受付経路</dt>
            <dd>{{ ticket.source || '-' }}</dd>
            <dt>優先度</dt>
            <dd><span class="badge" :class="'badge-priority-' + ticket.priority">{{ PRIORITY_MAP[ticket.priority]?.label }}</span></dd>
            <dt>返却期限</dt>
            <dd><span class="deadline" :class="deadlineClass(ticket.deadline)">{{ ticket.deadline || '-' }}</span></dd>
            <dt>担当者</dt>
            <dd>
              <select class="inline-select" :value="ticket.assigneeId ?? ''" @change="changeAssignee">
                <option value="">未割当</option>
                <option v-for="u in users" :key="u.id" :value="u.id">{{ u.displayName }}</option>
              </select>
            </dd>
            <dt>関係者</dt>
            <dd>
              <div class="stakeholder-edit">
                <label v-for="u in users" :key="u.id" class="stakeholder-item">
                  <input
                    type="checkbox"
                    :value="u.id"
                    :checked="selectedStakeholderIds.includes(u.id)"
                    @change="toggleStakeholder(u.id, $event)"
                  />
                  {{ u.displayName }}
                </label>
                <span v-if="!users.length" class="muted">ユーザーが登録されていません</span>
              </div>
            </dd>
            <dt>テンプレート</dt>
            <dd>
              <template v-if="templateInfo">
                <span class="template-badge">{{ templateInfo.name || '#' + templateInfo.id }} v{{ templateInfo.version }}</span>
              </template>
              <span v-else class="muted">-</span>
            </dd>
            <dt>作成者</dt>
            <dd>{{ ticket.creator?.displayName }}</dd>
            <dt>作成日時</dt>
            <dd>{{ fmtDateTime(ticket.createdAt) }}</dd>
            <dt>最終更新</dt>
            <dd>{{ fmtDateTime(ticket.updatedAt) || '-' }}</dd>
            <dt>完了日時</dt>
            <dd>{{ ticket.closedAt ? fmtDateTime(ticket.closedAt) : '-' }}</dd>
            <dt>タグ</dt>
            <dd>
              <span v-for="tag in ticket.tags" :key="tag" class="tag">{{ tag }}</span>
              <span v-if="!ticket.tags?.length" class="muted">-</span>
            </dd>
          </dl>
        </div>
      </aside>
    </div>

    <TicketForm v-if="showEdit" :ticket="ticket" :users="users" @close="showEdit = false" @saved="reload" />

    <div v-if="extractModal" class="modal-backdrop" @click.self="extractModal = false">
      <div class="modal extract-modal">
        <h2>ナレッジ抽出 (Markdown)</h2>
        <p class="muted">このチケットの全情報をMarkdownにまとめました。LLMにそのまま提供して、ナレッジ記事の形式に変換できます。</p>
        <textarea class="extract-textarea" :value="extractedMd" readonly></textarea>
        <div class="modal-actions">
          <button @click="extractModal = false">閉じる</button>
          <button class="btn-primary" @click="copyExtracted">コピー</button>
        </div>
      </div>
    </div>

    <div v-if="editingTimer" class="modal-backdrop" @click.self="editingTimer = null">
      <div class="modal">
        <h2>タイマー編集</h2>
        <div class="form-row">
          <div>
            <label>終了時刻 (未指定なら実行中)</label>
            <input v-model="timerForm.endAt" type="datetime-local" />
          </div>
          <div>
            <label>メモ</label>
            <input v-model="timerForm.note" type="text" />
          </div>
        </div>
        <div class="modal-actions">
          <button @click="editingTimer = null">キャンセル</button>
          <button class="btn-primary" @click="saveTimer">保存</button>
        </div>
      </div>
    </div>
  </div>
  <div v-else class="empty">読み込み中...</div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import { PRIORITY_MAP, STATUSES, STATUS_MAP, deadlineClass, fmtDateTime, fmtTimerDuration } from '../constants'
import { useAuthStore } from '../stores/auth'
import { useToastStore } from '../stores/toast'
import MarkdownView from './MarkdownView.vue'
import TicketForm from './TicketForm.vue'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const toast = useToastStore()

const ticket = ref(null)
const comments = ref([])
const timers = ref([])
const history = ref([])
const users = ref([])
const templateInfo = ref(null)
const newComment = ref('')
const showEdit = ref(false)
const running = ref(false)
const editingTimer = ref(null)
const timerForm = reactive({ endAt: '', note: '' })

// ---- 対応内容の直接編集 ----

const editingDescription = ref(false)
const descriptionDraft = ref('')
const savingDescription = ref(false)

function openEditDescription() {
  descriptionDraft.value = ticket.value?.description || ''
  editingDescription.value = true
}

async function saveDescription() {
  savingDescription.value = true
  try {
    await quickSave({ description: descriptionDraft.value })
    editingDescription.value = false
  } catch (e) {
    toast.error(e.message)
  } finally {
    savingDescription.value = false
  }
}

const selectedStakeholderIds = computed(() =>
  (ticket.value?.stakeholders || []).map((s) => s.id)
)

const isCompleted = computed(() =>
  !!ticket.value && (ticket.value.status === 'closed' || ticket.value.status === 'invalid')
)

// ---- ナレッジ抽出 (全情報をMarkdown化) ----

const extractModal = ref(false)
const extractedMd = ref('')

function fmtFull(iso) {
  if (!iso) return ''
  return new Date(iso).toLocaleString('ja-JP')
}

function userName(id) {
  const u = users.value.find((x) => x.id === id)
  return u ? u.displayName : `ユーザー#${id}`
}

function buildKnowledgeMarkdown() {
  const t = ticket.value
  const lines = []
  lines.push(`# チケット #${t.id}: ${t.title}`)
  lines.push('')
  lines.push('## 基本情報')
  lines.push(`- ステータス: ${STATUS_MAP[t.status]?.label || t.status}`)
  lines.push(`- 優先度: ${PRIORITY_MAP[t.priority]?.label || t.priority}`)
  lines.push(`- 借受企業: ${t.customer || '-'}`)
  lines.push(`- 受付経路: ${t.source || '-'}`)
  lines.push(`- 返却期限: ${t.deadline || '-'}`)
  lines.push(`- 担当者: ${t.assignee?.displayName || '-'}`)
  lines.push(`- 関係者: ${(t.stakeholders || []).map((s) => s.displayName).join(', ') || '-'}`)
  lines.push(`- 作成者: ${t.creator?.displayName || '-'}`)
  lines.push(`- 作成日時: ${fmtFull(t.createdAt)}`)
  lines.push(`- 最終更新: ${fmtFull(t.updatedAt)}`)
  lines.push(`- 完了日時: ${t.closedAt ? fmtFull(t.closedAt) : '-'}`)
  lines.push(`- タグ: ${(t.tags || []).join(', ') || '-'}`)
  if (templateInfo.value) {
    lines.push(`- 使用テンプレート: ${templateInfo.value.name || '#' + templateInfo.value.id} v${templateInfo.value.version}`)
  }
  lines.push('')
  lines.push('## 対応内容')
  lines.push(t.description || '(説明なし)')
  lines.push('')
  lines.push('## コメント・対応履歴')
  if (!comments.value.length) {
    lines.push('(コメントなし)')
  }
  for (const c of comments.value) {
    lines.push(`### ${fmtFull(c.createdAt)} ${c.author?.displayName || '-'}`)
    lines.push(c.body)
    lines.push('')
  }
  lines.push('## 作業タイマー')
  if (!timers.value.length) {
    lines.push('(記録なし)')
  }
  for (const tm of timers.value) {
    lines.push(
      `- ${fmtFull(tm.startAt)} 〜 ${tm.endAt ? fmtFull(tm.endAt) : '実行中'} (${fmtTimerDuration(tm.startAt, tm.endAt)}) 担当: ${tm.assignee?.displayName || '-'}` +
        (tm.note ? ` メモ: ${tm.note}` : '')
    )
  }
  lines.push('')
  lines.push('## 変更履歴 (新しい順)')
  if (!history.value.length) {
    lines.push('(履歴なし)')
  }
  for (const h of history.value) {
    lines.push(`### ${fmtFull(h.createdAt)} 編集者: ${h.editor?.displayName || '-'}`)
    lines.push(`- タイトル: ${h.title}`)
    lines.push(
      `- ステータス: ${STATUS_MAP[h.status]?.label || h.status} / 優先度: ${PRIORITY_MAP[h.priority]?.label || h.priority} / 期限: ${h.deadline || '-'}`
    )
    lines.push(`- 担当者: ${userName(h.assigneeId)}`)
    lines.push(`- タグ: ${(h.tags || []).join(', ') || '-'}`)
    if (h.description) {
      lines.push(`- 内容: ${h.description}`)
    }
    lines.push('')
  }
  return lines.join('\n')
}

function openExtract() {
  extractedMd.value = buildKnowledgeMarkdown()
  extractModal.value = true
}

async function copyExtracted() {
  try {
    await navigator.clipboard.writeText(extractedMd.value)
    toast.success('クリップボードにコピーしました')
  } catch (e) {
    const ta = document.createElement('textarea')
    ta.value = extractedMd.value
    document.body.appendChild(ta)
    ta.select()
    document.execCommand('copy')
    document.body.removeChild(ta)
    toast.success('クリップボードにコピーしました')
  }
}

// チケットの全情報(Markdown)をナレッジ記事として直接作成する
async function exportDirect() {
  const md = buildKnowledgeMarkdown()
  if (!confirm('このチケットの全情報をナレッジ記事としてエクスポートしますか?')) return
  try {
    const created = await api.post('/knowledge', {
      title: ticket.value.title,
      tags: ticket.value.tags || [],
      body: md,
    })
    toast.success(`ナレッジにエクスポートしました (記事 #${created.id})`)
  } catch (e) {
    toast.error(e.message)
  }
}

// 担当者・関係者のみを更新する (他のフィールドは現状維持)
async function quickSave(overrides) {
  const payload = {
    title: ticket.value.title,
    customer: ticket.value.customer,
    source: ticket.value.source,
    status: ticket.value.status,
    priority: ticket.value.priority,
    deadline: ticket.value.deadline,
    assigneeId: ticket.value.assigneeId,
    description: ticket.value.description,
    tags: ticket.value.tags || [],
    stakeholderIds: selectedStakeholderIds.value,
    ...overrides,
  }
  await api.patch(`/tickets/${ticket.value.id}`, payload)
  toast.success('更新しました')
  reload()
}

function changeAssignee(e) {
  const v = e.target.value
  quickSave({ assigneeId: v === '' ? null : Number(v) })
}

function toggleStakeholder(id, e) {
  const ids = selectedStakeholderIds.value
  const next = e.target.checked ? [...ids, id] : ids.filter((x) => x !== id)
  quickSave({ stakeholderIds: next })
}

async function reload() {
  const data = await api.get(`/tickets/${route.params.id}`)
  ticket.value = data.ticket
  comments.value = data.comments
  timers.value = data.timers
  templateInfo.value = data.template || null
  const status = await api.get(`/tickets/${route.params.id}/timer/status`)
  running.value = status.running
  history.value = await api.get(`/tickets/${route.params.id}/history`)
  showEdit.value = false
}

async function changeStatus(status) {
  await api.patch(`/tickets/${ticket.value.id}`, {
    title: ticket.value.title,
    customer: ticket.value.customer,
    source: ticket.value.source,
    status,
    priority: ticket.value.priority,
    deadline: ticket.value.deadline,
    assigneeId: ticket.value.assigneeId,
    description: ticket.value.description,
    tags: ticket.value.tags || [],
    stakeholderIds: (ticket.value.stakeholders || []).map((s) => s.id),
  })
  toast.success('ステータスを変更しました')
  reload()
}

async function addComment() {
  await api.post(`/tickets/${ticket.value.id}/comments`, { body: newComment.value })
  newComment.value = ''
  toast.success('コメントを追加しました')
  reload()
}

async function deleteComment(id) {
  if (!confirm('このコメントを削除しますか?')) return
  await api.del(`/comments/${id}`)
  toast.success('コメントを削除しました')
  reload()
}

async function toggleTimer() {
  await api.post(`/tickets/${ticket.value.id}/timer/toggle`)
  toast.success(running.value ? 'タイマーを停止しました' : 'タイマーを開始しました')
  reload()
}

function editTimer(tm) {
  editingTimer.value = tm
  timerForm.endAt = tm.endAt ? new Date(tm.endAt).toISOString().slice(0, 16) : ''
  timerForm.note = tm.note || ''
}

async function saveTimer() {
  const payload = { note: timerForm.note }
  if (timerForm.endAt) {
    const d = new Date(timerForm.endAt)
    if (isNaN(d.getTime())) {
      toast.error('終了時刻の形式が不正です')
      return
    }
    payload.endAt = d.toISOString()
  }
  await api.patch(`/timers/${editingTimer.value.id}`, payload)
  toast.success('タイマーを更新しました')
  editingTimer.value = null
  reload()
}

async function deleteTimer(id) {
  if (!confirm('このタイマー記録を削除しますか?')) return
  await api.del(`/timers/${id}`)
  toast.success('タイマーを削除しました')
  reload()
}

async function applyHistory(hid) {
  if (!confirm('この履歴の状態にチケットを復元しますか?')) return
  await api.post(`/tickets/${ticket.value.id}/history/${hid}/apply`)
  toast.success('復元しました')
  reload()
}

async function del() {
  if (!confirm('このチケットを削除しますか? コメント・履歴・タイマーも削除されます。')) return
  await api.del(`/tickets/${ticket.value.id}`)
  toast.success('削除しました')
  router.push('/tickets')
}

onMounted(async () => {
  reload()
  try {
    users.value = await api.get('/users')
  } catch (e) {
    users.value = []
  }
})
</script>

<style scoped lang="scss">
.actions {
  display: flex;
  gap: 8px;
}

.detail-grid {
  display: grid;
  grid-template-columns: 1fr 300px;
  gap: 16px;
  align-items: start;
}

@media (max-width: 900px) {
  .detail-grid {
    grid-template-columns: 1fr;
  }
}

.section {
  margin-bottom: 16px;

  h2 {
    font-size: 14px;
    margin: 0 0 10px;
    color: var(--text-muted);
    text-transform: uppercase;
    letter-spacing: 0.03em;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
  }
}

.section-edit {
  text-transform: none;
  letter-spacing: normal;
}

.description-editor {
  width: 100%;
  line-height: 1.5;
  font-size: 13px;
}

.status-flow {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;

  .status-btn {
    border-radius: 999px;
    color: #fff;
    border: none;
    opacity: 0.35;
    font-weight: 600;

    &.active {
      opacity: 1;
    }

    &:hover {
      opacity: 0.8;
    }
  }
}

.comments {
  margin-bottom: 12px;
}

.comment {
  padding: 10px 0;
  border-bottom: 1px dashed var(--border);

  .comment-head {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 13px;
  }
}

.delete-btn {
  margin-left: auto;
  color: var(--text-muted);
}

.comment-form {
  display: flex;
  gap: 8px;
  flex-direction: column;

  textarea {
    width: 100%;
    font-family: inherit;
  }

  button {
    align-self: flex-end;
  }
}

table {
  width: 100%;
  border-collapse: collapse;

  th, td {
    text-align: left;
    padding: 6px 10px;
    border-bottom: 1px solid var(--border);
    font-size: 13px;
  }

  th {
    color: var(--text-muted);
    font-weight: 600;
  }
}

.history-row {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 0;
  border-bottom: 1px dashed var(--border);
  font-size: 13px;

  button {
    margin-left: auto;
  }
}

.info {
  margin: 0;

  dt {
    font-size: 12px;
    color: var(--text-muted);
    margin-top: 8px;
  }

  dd {
    margin: 2px 0 0;
    font-size: 13px;
  }
}

.inline-select {
  width: 100%;
}

.stakeholder-edit {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 12px;
  max-height: 120px;
  overflow-y: auto;
  padding: 6px 8px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: #fafbfc;
}

.stakeholder-item {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  cursor: pointer;
}

.extract-modal {
  max-width: 860px;
}

.extract-textarea {
  width: 100%;
  height: 420px;
  font-family: monospace;
  font-size: 12px;
  line-height: 1.5;
  white-space: pre;
}
</style>
