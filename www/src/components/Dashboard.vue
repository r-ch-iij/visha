<template>
  <div>
    <div class="page-title">
      <h1>ダッシュボード</h1>
    </div>

    <div class="stats">
      <div class="card stat">
        <div class="stat-num">{{ myOpen.length }}</div>
        <div class="stat-label">自分の検証中チケット</div>
      </div>
      <div class="card stat">
        <div class="stat-num">{{ overdue.length }}</div>
        <div class="stat-label">返却期限切れチケット</div>
      </div>
      <div class="card stat">
        <div class="stat-num">{{ fmtDuration(todaySeconds) }}</div>
        <div class="stat-label">本日の対応時間</div>
      </div>
      <div class="card stat">
        <div class="stat-num">{{ activeTimers.length }}</div>
        <div class="stat-label">実行中のタイマー</div>
      </div>
    </div>

    <div class="grid">
      <div class="card section">
        <h2>チケット件数 (未完了)</h2>
        <div class="status-summary">
          <div v-for="s in STATUSES" :key="s.key" class="status-summary-row">
            <span class="badge" :class="'badge-status-' + s.key">{{ s.label }}</span>
            <span class="num">{{ statusCounts[s.key] || 0 }}</span>
          </div>
        </div>
      </div>

      <div class="card section">
        <h2>自分のチケット</h2>
        <ul class="ticket-list">
          <li v-for="t in myOpen" :key="t.id">
            <RouterLink :to="`/tickets/${t.id}`">
              <span class="badge" :class="'badge-status-' + t.status">{{ STATUS_MAP[t.status]?.label }}</span>
              {{ t.title }}
              <span v-if="t.deadline" class="deadline" :class="deadlineClass(t.deadline)">{{ t.deadline }}</span>
            </RouterLink>
          </li>
        </ul>
        <p v-if="!myOpen.length" class="muted">担当中のチケットはありません</p>
      </div>

      <div class="card section">
        <h2>返却期限切れ・返却期限間近</h2>
        <ul class="ticket-list">
          <li v-for="t in overdue" :key="t.id">
            <RouterLink :to="`/tickets/${t.id}`">
              <span class="badge" :class="'badge-status-' + t.status">{{ STATUS_MAP[t.status]?.label }}</span>
              {{ t.title }}
              <span class="deadline is-overdue">{{ t.deadline }}</span>
              <span class="muted">({{ t.assignee?.displayName || '未割当' }})</span>
            </RouterLink>
          </li>
        </ul>
        <p v-if="!overdue.length" class="muted">返却期限切れチケットはありません</p>
      </div>

      <div class="card section">
        <h2>実行中のタイマー</h2>
        <ul class="ticket-list">
          <li v-for="tm in activeTimers" :key="tm.id">
            <RouterLink :to="`/tickets/${tm.ticketId}`">
              {{ tm.ticket?.title || '#' + tm.ticketId }}
              <span class="muted">開始: {{ fmtDateTime(tm.startAt) }}</span>
            </RouterLink>
          </li>
        </ul>
        <p v-if="!activeTimers.length" class="muted">実行中のタイマーはありません</p>
      </div>
    </div>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { api } from '../api'
import { STATUSES, STATUS_MAP, deadlineClass, fmtDateTime, fmtDuration } from '../constants'

const myOpen = ref([])
const overdue = ref([])
const statusCounts = ref({})
const todaySeconds = ref(0)
const activeTimers = ref([])

onMounted(async () => {
  const d = await api.get('/dashboard')
  myOpen.value = d.myOpen || []
  overdue.value = d.overdue || []
  statusCounts.value = d.statusCounts || {}
  todaySeconds.value = d.todaySeconds || 0
  activeTimers.value = d.activeTimers || []
})
</script>

<style scoped lang="scss">
.stats {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
  gap: 12px;
  margin-bottom: 16px;
}

.stat {
  text-align: center;

  .stat-num {
    font-size: 26px;
    font-weight: 700;
    color: var(--primary);
  }

  .stat-label {
    font-size: 12px;
    color: var(--text-muted);
    margin-top: 2px;
  }
}

.grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
}

@media (max-width: 900px) {
  .grid {
    grid-template-columns: 1fr;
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

.status-summary {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px;
}

.status-summary-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 6px 8px;
  background: #fafbfc;
  border-radius: 8px;

  .num {
    font-weight: 700;
    font-size: 16px;
  }
}

.ticket-list {
  list-style: none;
  margin: 0;
  padding: 0;

  li {
    padding: 6px 0;
    border-bottom: 1px dashed var(--border);

    a {
      display: flex;
      align-items: center;
      gap: 8px;
      color: var(--text);
      font-size: 13px;

      &:hover {
        color: var(--primary);
      }
    }
  }
}
</style>
