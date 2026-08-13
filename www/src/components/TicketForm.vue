<template>
  <div class="modal-backdrop" @click.self="emit('close')">
    <div class="modal">
      <h2>{{ ticket ? 'チケットを編集' : '新しいチケット' }}</h2>
      <form @submit.prevent="submit">
        <div v-if="!ticket" class="form-row">
          <div>
            <label>テンプレート</label>
            <select v-model="selectedTemplateId" @change="applyTemplate">
              <option :value="0">(テンプレートなし)</option>
              <option v-for="t in templates" :key="t.id" :value="t.id">{{ t.name }}</option>
            </select>
          </div>
        </div>
        <div class="form-row">
          <div>
            <label>件名 *</label>
            <input v-model="form.title" type="text" required />
          </div>
        </div>
        <div class="form-row">
          <div>
            <label>借受企業</label>
            <input v-model="form.customer" type="text" placeholder="企業名 / 担当者" />
          </div>
          <div>
            <label>受付経路</label>
            <select v-model="form.source">
              <option value="">選択なし</option>
              <option v-for="s in SOURCES" :key="s" :value="s">{{ s }}</option>
            </select>
          </div>
        </div>
        <div class="form-row">
          <div>
            <label>ステータス</label>
            <select v-model="form.status">
              <option v-for="s in STATUSES" :key="s.key" :value="s.key">{{ s.label }}</option>
            </select>
          </div>
          <div>
            <label>優先度</label>
            <select v-model="form.priority">
              <option v-for="p in PRIORITIES" :key="p.key" :value="p.key">{{ p.label }}</option>
            </select>
          </div>
          <div>
            <label>返却期限</label>
            <input v-model="form.deadline" type="date" />
          </div>
          <div>
            <label>担当者</label>
            <select v-model="form.assigneeId">
              <option :value="null">未割当</option>
              <option v-for="u in users" :key="u.id" :value="u.id">{{ u.displayName }}</option>
            </select>
          </div>
        </div>
        <div class="form-row">
          <div>
            <label>タグ (カンマ区切り)</label>
            <input v-model="tagsText" type="text" placeholder="例: 請求, 重要" />
          </div>
        </div>
        <div class="form-row">
          <div>
            <label>関係者</label>
            <div class="stakeholder-list">
              <label v-for="u in users" :key="u.id" class="stakeholder-item">
                <input v-model="form.stakeholderIds" type="checkbox" :value="u.id" />
                {{ u.displayName }}
              </label>
              <span v-if="!users.length" class="muted">ユーザーが登録されていません</span>
            </div>
          </div>
        </div>
        <div class="form-row">
          <div>
            <label>内容 (Markdown)</label>
            <textarea v-model="form.description" rows="8" style="font-family: monospace"></textarea>
          </div>
        </div>
        <p v-if="error" class="error">{{ error }}</p>
        <div class="modal-actions">
          <button type="button" @click="emit('close')">キャンセル</button>
          <button class="btn-primary" type="submit" :disabled="busy">
            {{ busy ? '保存中...' : '保存' }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup>
import { reactive, ref, watch } from 'vue'
import { api } from '../api'
import { PRIORITIES, SOURCES, STATUSES } from '../constants'
import { useToastStore } from '../stores/toast'

const props = defineProps({
  ticket: { type: Object, default: null },
  users: { type: Array, default: () => [] },
})

const emit = defineEmits(['close', 'saved'])
const toast = useToastStore()

const form = reactive({
  title: '',
  customer: '',
  source: '',
  status: 'new',
  priority: 'normal',
  deadline: '',
  assigneeId: null,
  description: '',
  tags: [],
  stakeholderIds: [],
})
const tagsText = ref('')
const busy = ref(false)
const error = ref('')
const templates = ref([])
const selectedTemplateId = ref(0)
const appliedTemplateId = ref(0)
const appliedTemplateVersion = ref(0)
const dirty = ref(false)
const mutating = ref(false)

async function loadTemplates() {
  try {
    templates.value = await api.get('/templates')
  } catch (e) {
    templates.value = []
  }
}

// ユーザーの入力によって書き込まれた内容を検知する
watch(
  () => [form.title, form.customer, form.source, form.status, form.priority, form.deadline, form.assigneeId, form.description, tagsText.value, form.stakeholderIds],
  () => {
    if (!mutating.value && !props.ticket) {
      dirty.value = true
    }
  },
  { deep: true, flush: 'sync' }
)

function applyTemplate() {
  const t = templates.value.find((x) => x.id === selectedTemplateId.value)
  if (!t) {
    return
  }
  const prevId = appliedTemplateId.value
  if (dirty.value && !confirm('テンプレートを切り替えると，書き込んだ内容が消えます。\n切り替えますか?')) {
    selectedTemplateId.value = prevId
    return
  }
  mutating.value = true
  try {
    if (t.title) form.title = t.title
    if (t.tags && t.tags.length) tagsText.value = t.tags.join(', ')
    if (t.body) form.description = t.body
    appliedTemplateId.value = t.id
    appliedTemplateVersion.value = t.version
    dirty.value = false
  } finally {
    mutating.value = false
  }
}

watch(
  () => props.ticket,
  (t) => {
    if (t) {
      selectedTemplateId.value = 0
      appliedTemplateId.value = 0
      appliedTemplateVersion.value = 0
      dirty.value = false
      form.title = t.title
      form.customer = t.customer || ''
      form.source = t.source || ''
      form.status = t.status
      form.priority = t.priority
      form.deadline = t.deadline || ''
      form.assigneeId = t.assigneeId ?? null
      form.description = t.description || ''
      form.tags = t.tags || []
      form.stakeholderIds = (t.stakeholders || []).map((s) => s.id)
      tagsText.value = (t.tags || []).join(', ')
    }
  },
  { immediate: true }
)

async function submit() {
  if (!form.title.trim()) {
    error.value = '件名を設定してください'
    return
  }
  busy.value = true
  error.value = ''
  const payload = {
    ...form,
    tags: tagsText.value.split(',').map((s) => s.trim()).filter(Boolean),
    templateId: props.ticket ? undefined : (appliedTemplateId.value || null),
    templateVersion: props.ticket ? undefined : appliedTemplateVersion.value,
  }
  try {
    if (props.ticket) {
      await api.patch(`/tickets/${props.ticket.id}`, payload)
      toast.success('チケットを更新しました')
    } else {
      await api.post('/tickets', payload)
      toast.success('チケットを作成しました')
    }
    emit('saved')
  } catch (e) {
    error.value = e.message
  } finally {
    busy.value = false
  }
}

loadTemplates()
</script>

<style scoped lang="scss">
.error {
  color: var(--danger);
  font-size: 13px;
}

.stakeholder-list {
  display: flex;
  flex-wrap: wrap;
  gap: 6px 16px;
  max-height: 120px;
  overflow-y: auto;
  padding: 6px 10px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: #fafbfc;
}

.stakeholder-item {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  cursor: pointer;
}
</style>
