<template>
  <div>
    <div class="page-title">
      <h1>アカウント設定</h1>
    </div>

    <div class="card section">
      <h2>アイコン</h2>
      <div class="icon-row">
        <div class="icon-preview">
          <img v-if="previewUrl" :src="previewUrl" alt="アイコン" />
          <img v-else-if="auth.user?.iconPath" :src="auth.user.iconPath" alt="アイコン" />
          <span v-else>{{ initial }}</span>
        </div>
        <div class="icon-controls">
          <input ref="fileInput" type="file" accept=".webp,.png,.jpg,.jpeg" @change="onFileSelected" />
          <p class="muted">
            webp / png / jpg、8MBまで。400pxを超える画像は自動で縮小されます。
          </p>
          <p v-if="iconError" class="error">{{ iconError }}</p>
          <div v-if="selectedFile" class="icon-actions">
            <button class="btn-primary" @click="uploadIcon" :disabled="saving">アップロード</button>
            <button @click="clearSelection">キャンセル</button>
          </div>
          <button v-else-if="auth.user?.iconPath" class="btn-sm btn-danger" @click="removeIcon">アイコンを削除</button>
        </div>
      </div>
    </div>

    <div class="card section">
      <h2>APIキー</h2>
      <p class="muted">
        APIキーは `X-API-Key` ヘッダで使います (JWTと同じエンドポイントにアクセス可能)。
        名前を付けて複数発行できます。
      </p>
      <table v-if="apiKeys.length" class="key-table">
        <thead>
          <tr>
            <th>名前</th>
            <th>状態</th>
            <th>作成日時</th>
            <th>最終利用</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="k in apiKeys" :key="k.id">
            <td>
              <input
                class="key-name"
                :value="k.name"
                @change="renameApiKey(k, $event.target.value)"
                placeholder="キー名"
              />
            </td>
            <td>
              <span class="badge" :class="k.enabled ? 'badge-status-resolved' : 'badge-status-closed'">
                {{ k.enabled ? '有効' : '無効' }}
              </span>
            </td>
            <td class="muted">{{ fmtApiKeyTime(k.createdAt) }}</td>
            <td class="muted">{{ k.lastUsedAt ? fmtApiKeyTime(k.lastUsedAt) : '未使用' }}</td>
            <td class="key-actions">
              <button class="btn-sm" @click="regenerateApiKey(k)">再生成</button>
              <button class="btn-sm" @click="toggleApiKey(k)">{{ k.enabled ? '無効化' : '有効化' }}</button>
              <button class="btn-sm btn-danger" @click="deleteApiKey(k)">削除</button>
            </td>
          </tr>
        </tbody>
      </table>
      <p v-else class="muted">APIキーは未作成です。</p>
      <div class="api-key-actions">
        <button class="btn-primary btn-sm" @click="openCreateKey">新しいAPIキー</button>
      </div>
      <p v-if="apiKeyError" class="error">{{ apiKeyError }}</p>
    </div>

    <div v-if="createKeyModal" class="modal-backdrop" @click.self="createKeyModal = false">
      <div class="modal">
        <h2>新しいAPIキー</h2>
        <div class="form-row">
          <div>
            <label>キー名 *</label>
            <input v-model="newKeyName" type="text" placeholder="例: スクリプト用 / LLM連携" @keyup.enter="createApiKey" />
          </div>
        </div>
        <p v-if="createKeyError" class="error">{{ createKeyError }}</p>
        <div class="modal-actions">
          <button @click="createKeyModal = false">キャンセル</button>
          <button class="btn-primary" @click="createApiKey">作成</button>
        </div>
      </div>
    </div>

    <div class="card section">
      <h2>プロフィール</h2>
      <div class="form-row">
        <div>
          <label>表示名</label>
          <input v-model="displayName" type="text" />
        </div>
        <div>
          <label>ログイン名</label>
          <input :value="auth.user?.name" type="text" disabled />
        </div>
      </div>
      <div class="modal-actions">
        <button class="btn-primary" @click="saveProfile" :disabled="saving">保存</button>
      </div>
    </div>

    <div class="card section">
      <h2>パスワード変更</h2>
      <div class="form-row">
        <div>
          <label>現在のパスワード</label>
          <input v-model="pw.current" type="password" autocomplete="current-password" />
        </div>
        <div>
          <label>新しいパスワード (16文字以上)</label>
          <input v-model="pw.next" type="password" autocomplete="new-password" minlength="16" />
        </div>
      </div>
      <p v-if="pwError" class="error">{{ pwError }}</p>
      <div class="modal-actions">
        <button class="btn-primary" @click="changePassword" :disabled="saving">変更</button>
      </div>
    </div>

    <div v-if="keyModal" class="modal-backdrop" @click.self="keyModal = false">
      <div class="modal">
        <h2>APIキーを発行しました</h2>
        <p class="muted">このキーは一度だけ表示されます。必ず控えてください。</p>
        <input class="key-output" :value="keyModal" readonly @click="$event.target.select()" />
        <div class="modal-actions">
          <button @click="keyModal = false">閉じる</button>
          <button class="btn-primary" @click="copyApiKey">コピー</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { api } from '../api'
import { useAuthStore } from '../stores/auth'
import { useToastStore } from '../stores/toast'

const auth = useAuthStore()
const toast = useToastStore()
const displayName = ref(auth.user?.displayName || '')
const saving = ref(false)
const pw = reactive({ current: '', next: '' })
const pwError = ref('')

// ---- icon ----

const fileInput = ref(null)
const selectedFile = ref(null)
const previewUrl = ref(null)
const iconError = ref('')

const initial = computed(() => (auth.user?.displayName || auth.user?.name || '?').slice(0, 1))

function onFileSelected(e) {
  iconError.value = ''
  const f = e.target.files?.[0]
  if (!f) {
    clearSelection()
    return
  }
  if (f.size > 8 * 1024 * 1024) {
    iconError.value = '8MB以下の画像を指定してください'
    clearSelection()
    return
  }
  if (!['image/webp', 'image/png', 'image/jpeg'].includes(f.type)) {
    iconError.value = 'webp / png / jpg の画像を指定してください'
    clearSelection()
    return
  }
  selectedFile.value = f
  if (previewUrl.value) URL.revokeObjectURL(previewUrl.value)
  previewUrl.value = URL.createObjectURL(f)
}

function clearSelection() {
  selectedFile.value = null
  if (previewUrl.value) {
    URL.revokeObjectURL(previewUrl.value)
    previewUrl.value = null
  }
  if (fileInput.value) fileInput.value.value = ''
}

async function uploadIcon() {
  if (!selectedFile.value) return
  saving.value = true
  iconError.value = ''
  const fd = new FormData()
  fd.append('file', selectedFile.value)
  try {
    await api.upload('/me/icon', fd)
    toast.success('アイコンを更新しました')
    clearSelection()
    await auth.fetchMe()
  } catch (e) {
    iconError.value = e.message
  } finally {
    saving.value = false
  }
}

async function removeIcon() {
  if (!confirm('アイコンを削除しますか?')) return
  await api.del('/me/icon')
  toast.success('アイコンを削除しました')
  await auth.fetchMe()
}

// ---- APIキー ----

const apiKeys = ref([])
const apiKeyError = ref('')
const keyModal = ref('')
const createKeyModal = ref(false)
const newKeyName = ref('')
const createKeyError = ref('')

// 表示形式: YYYYMMDD HH:MM:SS
function fmtApiKeyTime(iso) {
  if (!iso) return '-'
  const d = new Date(iso)
  const p = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}${p(d.getMonth() + 1)}${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}:${p(d.getSeconds())}`
}

async function loadApiKey() {
  apiKeys.value = await api.get('/me/api-keys')
}

function showKeyOnce(data) {
  keyModal.value = data.key
  toast.success('APIキーを発行しました')
  loadApiKey()
}

function openCreateKey() {
  createKeyModal.value = true
  newKeyName.value = ''
  createKeyError.value = ''
}

async function createApiKey() {
  createKeyError.value = ''
  apiKeyError.value = ''
  if (!newKeyName.value.trim()) {
    createKeyError.value = 'キー名を入力してください'
    return
  }
  try {
    const data = await api.post('/me/api-keys', { name: newKeyName.value })
    createKeyModal.value = false
    showKeyOnce(data)
  } catch (e) {
    createKeyError.value = e.message
  }
}

async function renameApiKey(k, name) {
  apiKeyError.value = ''
  const trimmed = name.trim()
  if (!trimmed || trimmed === k.name) return
  try {
    await api.patch(`/me/api-keys/${k.id}`, { name: trimmed })
    toast.success('キー名を変更しました')
    loadApiKey()
  } catch (e) {
    apiKeyError.value = e.message
    loadApiKey()
  }
}

async function regenerateApiKey(k) {
  if (!confirm(`APIキー「${k.name}」を再生成しますか? 旧キーは無効になります。`)) return
  apiKeyError.value = ''
  try {
    const data = await api.post(`/me/api-keys/${k.id}/regenerate`)
    showKeyOnce(data)
  } catch (e) {
    apiKeyError.value = e.message
  }
}

async function toggleApiKey(k) {
  apiKeyError.value = ''
  try {
    await api.post(`/me/api-keys/${k.id}/toggle`)
    toast.success(k.enabled ? 'APIキーを無効化しました' : 'APIキーを有効化しました')
    loadApiKey()
  } catch (e) {
    apiKeyError.value = e.message
  }
}

async function deleteApiKey(k) {
  if (!confirm(`APIキー「${k.name}」を削除しますか? 元に戻せません。`)) return
  apiKeyError.value = ''
  try {
    await api.del(`/me/api-keys/${k.id}`)
    toast.success('APIキーを削除しました')
    loadApiKey()
  } catch (e) {
    apiKeyError.value = e.message
  }
}

async function copyApiKey() {
  try {
    await navigator.clipboard.writeText(keyModal.value)
    toast.success('コピーしました')
  } catch (e) {
    toast.error('コピーに失敗しました')
  }
}

onMounted(loadApiKey)

async function saveProfile() {
  saving.value = true
  try {
    await api.patch('/me', { displayName: displayName.value })
    await auth.fetchMe()
    toast.success('プロフィールを更新しました')
  } catch (e) {
    toast.error(e.message)
  } finally {
    saving.value = false
  }
}

async function changePassword() {
  pwError.value = ''
  saving.value = true
  try {
    await api.post('/me/password', { currentPassword: pw.current, newPassword: pw.next })
    toast.success('パスワードを変更しました')
    pw.current = pw.next = ''
  } catch (e) {
    pwError.value = e.message
  } finally {
    saving.value = false
  }
}
</script>

<style scoped lang="scss">
.section {
  margin-bottom: 16px;

  h2 {
    font-size: 14px;
    margin: 0 0 12px;
    color: var(--text-muted);
    text-transform: uppercase;
    letter-spacing: 0.03em;
  }
}

.icon-row {
  display: flex;
  gap: 16px;
  align-items: flex-start;
}

.icon-preview {
  width: 96px;
  height: 96px;
  border-radius: 12px;
  border: 1px solid var(--border);
  background: #f0f2f5;
  overflow: hidden;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 32px;
  font-weight: 700;
  color: var(--text-muted);

  img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
  }
}

.icon-controls {
  flex: 1;
  min-width: 0;
}

.icon-actions {
  display: flex;
  gap: 8px;
  margin-top: 8px;
}

.error {
  color: var(--danger);
  font-size: 13px;
}

.api-key-info {
  margin: 10px 0;

  .info-row {
    display: flex;
    gap: 12px;
    padding: 4px 0;
    font-size: 13px;

    .label {
      width: 90px;
      color: var(--text-muted);
      flex-shrink: 0;
    }
  }
}

.key-table {
  width: 100%;
  border-collapse: collapse;
  margin: 10px 0;

  th, td {
    text-align: left;
    padding: 8px 10px;
    border-bottom: 1px solid var(--border);
    font-size: 13px;
  }

  th {
    font-size: 12px;
    color: var(--text-muted);
  }

  .key-name {
    width: 180px;
  }

  .key-actions {
    white-space: nowrap;

    button {
      margin-right: 4px;
    }
  }
}

.api-key-actions {
  display: flex;
  gap: 8px;
  margin-top: 8px;
}

.key-output {
  width: 100%;
  font-family: monospace;
  font-size: 13px;
  margin-bottom: 4px;
}
</style>
