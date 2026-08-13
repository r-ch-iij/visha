<template>
  <div>
    <div class="page-title">
      <h1>チケット一覧</h1>
      <button class="btn-primary" @click="openCreate">+ 新しいチケット</button>
    </div>

    <div class="card filters">
      <input v-model="filters.q" type="search" placeholder="件名・企業・内容で検索" @keyup.enter="load(1)" />
      <select v-model="filters.status" @change="load(1)">
        <option value="">すべてのステータス</option>
        <option v-for="s in STATUSES" :key="s.key" :value="s.key">{{ s.label }}</option>
      </select>
      <select v-model="filters.priority" @change="load(1)">
        <option value="">すべての優先度</option>
        <option v-for="p in PRIORITIES" :key="p.key" :value="p.key">{{ p.label }}</option>
      </select>
      <select v-model="filters.assignee" @change="load(1)">
        <option value="all">すべての担当者</option>
        <option value="me">自分</option>
        <option v-for="u in users" :key="u.id" :value="u.id">{{ u.displayName }}</option>
      </select>
      <button class="btn-sm" @click="load(1)">検索</button>
    </div>

    <div class="card table-card" v-if="tickets.length">
      <table>
        <thead>
          <tr>
            <th>ID</th>
            <th>件名</th>
            <th>借受企業</th>
            <th>ステータス</th>
            <th>優先度</th>
            <th>担当者</th>
            <th>返却期限</th>
            <th>更新</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="t in tickets" :key="t.id" @click="openDetail(t.id)">
            <td class="muted">#{{ t.id }}</td>
            <td class="title-cell">
              <RouterLink :to="`/tickets/${t.id}`" @click.stop>{{ t.title }}</RouterLink>
              <span v-for="tag in t.tags" :key="tag" class="tag">{{ tag }}</span>
            </td>
            <td>{{ t.customer || '-' }}</td>
            <td><span class="badge" :class="'badge-status-' + t.status">{{ STATUS_MAP[t.status]?.label }}</span></td>
            <td><span class="badge" :class="'badge-priority-' + t.priority">{{ PRIORITY_MAP[t.priority]?.label }}</span></td>
            <td>{{ t.assignee?.displayName || '-' }}</td>
            <td><span class="deadline" :class="deadlineClass(t.deadline)">{{ t.deadline || '-' }}</span></td>
            <td class="muted">{{ fmtDateTime(t.updatedAt) }}</td>
          </tr>
        </tbody>
      </table>
      <div class="pager">
        <button :disabled="page <= 1" @click="load(page - 1)">前へ</button>
        <span class="muted">{{ page }} / {{ totalPages }} (全{{ total }}件)</span>
        <button :disabled="page >= totalPages" @click="load(page + 1)">次へ</button>
      </div>
    </div>
    <div v-else-if="loaded" class="empty">該当するチケットがありません</div>

    <TicketForm v-if="showForm" :ticket="editing" :users="users" @close="showForm = false" @saved="onSaved" />
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api, qs } from '../api'
import { PRIORITIES, STATUSES, STATUS_MAP, PRIORITY_MAP, deadlineClass, fmtDateTime } from '../constants'
import TicketForm from './TicketForm.vue'

const router = useRouter()
const tickets = ref([])
const users = ref([])
const total = ref(0)
const page = ref(1)
const perPage = 30
const loaded = ref(false)
const showForm = ref(false)
const editing = ref(null)

const filters = reactive({
  q: '',
  status: '',
  priority: '',
  assignee: 'all',
})

const totalPages = computed(() => Math.max(1, Math.ceil(total.value / perPage)))

async function load(p = 1) {
  page.value = p
  const params = {
    q: filters.q,
    status: filters.status,
    priority: filters.priority,
    assignee: filters.assignee === 'me' ? 'me' : filters.assignee !== 'all' ? filters.assignee : '',
    mine: filters.assignee === 'me' ? 1 : '',
    page: p,
    perPage,
  }
  const data = await api.get('/tickets' + qs(params))
  tickets.value = data.tickets
  total.value = data.total
  loaded.value = true
}

async function loadUsers() {
  try {
    users.value = await api.get('/users')
  } catch (e) {
    // non-admin: filter by 自分 only
    users.value = []
  }
}

function openCreate() {
  editing.value = null
  showForm.value = true
}

function openDetail(id) {
  router.push(`/tickets/${id}`)
}

function onSaved() {
  showForm.value = false
  load(page.value)
}

onMounted(() => {
  load(1)
  loadUsers()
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

.table-card {
  padding: 0;
  overflow-x: auto;
}

table {
  width: 100%;
  border-collapse: collapse;

  th, td {
    text-align: left;
    padding: 10px 12px;
    border-bottom: 1px solid var(--border);
    white-space: nowrap;
  }

  th {
    font-size: 12px;
    color: var(--text-muted);
    background: #fafbfc;
  }

  tbody tr {
    cursor: pointer;

    &:hover {
      background: #f8fafc;
    }
  }
}

.title-cell {
  max-width: 320px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: normal;

  a {
    font-weight: 600;
    color: var(--text);
  }
}

.pager {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 12px;
  padding: 12px;
}
</style>
