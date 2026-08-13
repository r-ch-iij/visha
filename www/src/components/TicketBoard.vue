<template>
  <div>
    <div class="page-title">
      <h1>ボード</h1>
      <button class="btn-primary" @click="showForm = true">+ 新しいチケット</button>
    </div>

    <div class="card filters">
      <div class="view-toggle">
        <button :class="{ active: viewMode === 'all' }" @click="setView('all')">すべて</button>
        <button :class="{ active: viewMode === 'active' }" @click="setView('active')">完了以外</button>
        <button :class="{ active: viewMode === 'done' }" @click="setView('done')">完了のみ</button>
      </div>
      <input v-model="filters.q" type="search" placeholder="件名・企業・内容で検索" @keyup.enter="load()" />
      <select v-model="filters.priority" @change="load()">
        <option value="">すべての優先度</option>
        <option v-for="p in PRIORITIES" :key="p.key" :value="p.key">{{ p.label }}</option>
      </select>
      <select v-model="filters.assignee" @change="load()">
        <option value="all">すべての担当者</option>
        <option value="me">自分</option>
        <option v-for="u in users" :key="u.id" :value="u.id">{{ u.displayName }}</option>
      </select>
      <input v-model="filters.tag" type="text" placeholder="タグ" @keyup.enter="load()" />
      <button class="btn-sm" @click="load()">検索</button>
      <button v-if="hasFilter" class="btn-sm" @click="clearFilters">クリア</button>
    </div>

    <div class="board">
      <div
        v-for="col in columns"
        :key="col.key"
        class="column"
        :class="'column-' + col.key"
        @dragover.prevent
        @drop="dropTicket(col.key, $event)"
      >
        <div class="column-head">
          <span class="badge" :class="'badge-status-' + col.key">{{ col.label }}</span>
          <span class="muted">{{ grouped[col.key]?.length || 0 }}</span>
        </div>
        <div class="cards">
          <div
            v-for="t in grouped[col.key] || []"
            :key="t.id"
            class="card ticket-card"
            :draggable="true"
            @dragstart="dragStart(t, $event)"
            @dblclick="openDetail(t.id)"
          >
            <div class="ticket-top">
              <span class="muted">#{{ t.id }}</span>
              <span class="badge" :class="'badge-priority-' + t.priority">{{ PRIORITY_MAP[t.priority]?.label }}</span>
            </div>
            <RouterLink class="ticket-title" :to="`/tickets/${t.id}`">{{ t.title }}</RouterLink>
            <div class="ticket-meta">
              <span>{{ t.customer || '未記入' }}</span>
              <span v-if="t.deadline" class="deadline" :class="deadlineClass(t.deadline)">{{ t.deadline }}</span>
            </div>
            <div class="ticket-tags">
              <span v-for="tag in t.tags" :key="tag" class="tag">{{ tag }}</span>
            </div>
            <div class="ticket-assignee">{{ t.assignee?.displayName || '' }}</div>
          </div>
        </div>
      </div>
    </div>

    <TicketForm v-if="showForm" :ticket="null" :users="users" @close="showForm = false" @saved="load" />
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api, qs } from '../api'
import { PRIORITIES, PRIORITY_MAP, STATUSES, deadlineClass } from '../constants'
import { useToastStore } from '../stores/toast'
import TicketForm from './TicketForm.vue'

const router = useRouter()
const toast = useToastStore()
const tickets = ref([])
const users = ref([])
const showForm = ref(false)
const dragging = ref(null)
const filters = reactive({
  q: '',
  priority: '',
  assignee: 'all',
  tag: '',
})
const viewMode = ref('all')

const columns = computed(() => {
  switch (viewMode.value) {
    case 'done':
      return STATUSES.filter((s) => s.key === 'closed' || s.key === 'invalid')
    case 'active':
      return STATUSES.filter((s) => s.key !== 'closed' && s.key !== 'invalid')
    default:
      return STATUSES
  }
})

function setView(mode) {
  viewMode.value = mode
  load()
}

const hasFilter = computed(
  () =>
    filters.q !== '' ||
    filters.priority !== '' ||
    filters.assignee !== 'all' ||
    filters.tag !== '' ||
    viewMode.value !== 'all'
)

const grouped = computed(() => {
  const m = {}
  for (const c of columns.value) m[c.key] = []
  for (const t of tickets.value) {
    if (m[t.status]) m[t.status].push(t)
  }
  return m
})

function dragStart(t, e) {
  dragging.value = t
  e.dataTransfer.effectAllowed = 'move'
}

async function dropTicket(status, e) {
  const t = dragging.value
  if (!t || t.status === status) return
  const before = t.status
  t.status = status
  try {
    await api.patch(`/tickets/${t.id}`, {
      title: t.title,
      customer: t.customer,
      source: t.source,
      status,
      priority: t.priority,
      deadline: t.deadline,
      assigneeId: t.assigneeId,
      description: t.description,
      tags: t.tags || [],
    })
    toast.success(`#${t.id} を移動しました`)
  } catch (err) {
    t.status = before
    toast.error(err.message)
  }
}

function openDetail(id) {
  router.push(`/tickets/${id}`)
}

async function load() {
  const params = {
    q: filters.q,
    priority: filters.priority,
    assignee: filters.assignee === 'me' ? 'me' : filters.assignee !== 'all' ? filters.assignee : '',
    mine: filters.assignee === 'me' ? 1 : '',
    tag: filters.tag,
    status: viewMode.value === 'all' ? '' : viewMode.value,
    perPage: 200,
  }
  const data = await api.get('/tickets' + qs(params))
  tickets.value = data.tickets
  showForm.value = false
}

function clearFilters() {
  filters.q = ''
  filters.priority = ''
  filters.assignee = 'all'
  filters.tag = ''
  if (viewMode.value !== 'all') {
    viewMode.value = 'all'
    load()
    return
  }
  load()
}

onMounted(async () => {
  load()
  try {
    users.value = await api.get('/users')
  } catch (e) {
    users.value = []
  }
})
</script>

<style scoped lang="scss">
.filters {
  display: flex;
  gap: 8px;
  margin-bottom: 16px;
  flex-wrap: wrap;

  input[type="search"] {
    flex: 1 1 240px;
  }
}

.view-toggle {
  display: flex;
  border: 1px solid var(--border);
  border-radius: 8px;
  overflow: hidden;

  button {
    border: none;
    border-radius: 0;
    padding: 5px 14px;

    &.active {
      background: var(--primary);
      color: #fff;
      font-weight: 600;
    }
  }
}

.board {
  display: flex;
  gap: 12px;
  align-items: flex-start;
  padding-bottom: 12px;
}

.column {
  flex: 1 1 0;
  min-width: 0;
  background: #ebedf0;
  border-radius: 10px;
  padding: 10px;

  &.column-resolved, &.column-closed, &.column-invalid {
    background: #f0f1f2;
  }
}

.column-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 10px;
}

.cards {
  display: flex;
  flex-direction: column;
  gap: 8px;
  min-height: 60px;
}

.ticket-card {
  cursor: grab;
  padding: 10px 12px;

  &:hover {
    border-color: var(--primary);
  }
}

.ticket-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 4px;
}

.ticket-title {
  font-weight: 600;
  color: var(--text);
  display: block;
  margin-bottom: 4px;
}

.ticket-meta {
  display: flex;
  justify-content: space-between;
  gap: 8px;
  font-size: 12px;
  color: var(--text-muted);
  margin-bottom: 4px;
}

.ticket-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  margin-bottom: 4px;

  .tag {
    margin: 0;
  }
}

.ticket-assignee {
  font-size: 12px;
  color: var(--text-muted);
  text-align: right;
}
</style>
