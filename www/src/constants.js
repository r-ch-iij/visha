export const STATUSES = [
  { key: 'new', label: '新規受付' },
  { key: 'in_progress', label: '検証中' },
  { key: 'waiting', label: '回答待ち' },
  { key: 'resolved', label: '検証完了' },
  { key: 'closed', label: 'クローズ' },
  { key: 'invalid', label: '無効' },
]

export const STATUS_MAP = Object.fromEntries(STATUSES.map((s) => [s.key, s]))

export const PRIORITIES = [
  { key: 'low', label: '低' },
  { key: 'normal', label: '中' },
  { key: 'high', label: '高' },
  { key: 'urgent', label: '緊急' },
]

export const PRIORITY_MAP = Object.fromEntries(PRIORITIES.map((p) => [p.key, p]))

export const SOURCES = ['企業から直接依頼', '学内窓口', '勅諭', 'メール', 'その他']

export function fmtDateTime(iso) {
  if (!iso) return ''
  const d = new Date(iso)
  return d.toLocaleString('ja-JP', {
    month: 'numeric',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

export function fmtDate(iso) {
  if (!iso) return ''
  return new Date(iso).toLocaleDateString('ja-JP')
}

export function fmtDuration(seconds) {
  const s = Math.max(0, Math.floor(seconds))
  const h = Math.floor(s / 3600)
  const m = Math.floor((s % 3600) / 60)
  if (h > 0) return `${h}時間${m}分`
  return `${m}分`
}

export function fmtTimerDuration(startIso, endIso) {
  const end = endIso ? new Date(endIso) : new Date()
  const start = new Date(startIso)
  return fmtDuration((end - start) / 1000)
}

export function deadlineClass(deadline) {
  if (!deadline) return ''
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  const d = new Date(deadline + 'T00:00:00')
  if (d < today) return 'is-overdue'
  const soon = new Date(today)
  soon.setDate(soon.getDate() + 3)
  if (d <= soon) return 'is-soon'
  return ''
}
