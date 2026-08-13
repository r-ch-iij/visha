<template>
  <div>
    <div class="page-title">
      <h1>ユーザー管理</h1>
      <button class="btn-primary" @click="showCreate = true">+ ユーザー作成</button>
    </div>

    <div class="card">
      <table>
        <thead>
          <tr>
            <th></th>
            <th>ID</th>
            <th>表示名</th>
            <th>ログイン名</th>
            <th>権限</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="u in users" :key="u.id">
            <td>
              <span class="user-icon">
                <img v-if="u.iconPath" :src="u.iconPath" alt="" />
                <template v-else>{{ (u.displayName || u.name || '?').slice(0, 1) }}</template>
              </span>
            </td>
            <td class="muted">{{ u.id }}</td>
            <td>
              <input v-model="u.displayName" class="inline-input" type="text" @change="saveUser(u)" />
            </td>
            <td>{{ u.name }}</td>
            <td>
              <select v-model="u.role" class="inline-input" @change="saveUser(u)">
                <option value="user">一般ユーザー</option>
                <option value="admin">管理者</option>
              </select>
            </td>
            <td class="actions-cell">
              <button class="btn-sm" @click="openReset(u)">パスワード再設定</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <div v-if="showCreate" class="modal-backdrop" @click.self="showCreate = false">
      <div class="modal">
        <h2>ユーザー作成</h2>
        <div class="form-row">
          <div>
            <label>ログイン名 *</label>
            <input v-model="form.name" type="text" />
          </div>
          <div>
            <label>表示名 *</label>
            <input v-model="form.displayName" type="text" />
          </div>
        </div>
        <div class="form-row">
          <div>
            <label>パスワード (4文字以上) *</label>
            <input v-model="form.password" type="password" />
          </div>
          <div>
            <label>権限</label>
            <select v-model="form.role">
              <option value="user">一般ユーザー</option>
              <option value="admin">管理者</option>
            </select>
          </div>
        </div>
        <p v-if="createError" class="error">{{ createError }}</p>
        <div class="modal-actions">
          <button @click="showCreate = false">キャンセル</button>
          <button class="btn-primary" @click="createUser">作成</button>
        </div>
      </div>
    </div>

    <div v-if="resetTarget" class="modal-backdrop" @click.self="resetTarget = null">
      <div class="modal">
        <h2>パスワード再設定: {{ resetTarget.displayName }}</h2>
        <div class="form-row">
          <div>
            <label>新しいパスワード (16文字以上)</label>
            <input v-model="resetPassword" type="password" minlength="16" required />
          </div>
        </div>
        <p v-if="resetError" class="error">{{ resetError }}</p>
        <div class="modal-actions">
          <button @click="resetTarget = null">キャンセル</button>
          <button class="btn-primary" @click="doReset">設定</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { api } from '../api'
import { useToastStore } from '../stores/toast'

const toast = useToastStore()
const users = ref([])
const showCreate = ref(false)
const createError = ref('')
const form = reactive({ name: '', displayName: '', password: '', role: 'user' })
const resetTarget = ref(null)
const resetPassword = ref('')
const resetError = ref('')

async function load() {
  users.value = await api.get('/users')
}

async function saveUser(u) {
  await api.patch(`/users/${u.id}`, { displayName: u.displayName, role: u.role })
  toast.success('更新しました')
}

async function createUser() {
  createError.value = ''
  try {
    await api.post('/users', { ...form })
    toast.success('ユーザーを作成しました')
    showCreate.value = false
    form.name = form.displayName = form.password = ''
    form.role = 'user'
    load()
  } catch (e) {
    createError.value = e.message
  }
}

function openReset(u) {
  resetTarget.value = u
  resetPassword.value = ''
  resetError.value = ''
}

async function doReset() {
  resetError.value = ''
  try {
    await api.post(`/users/${resetTarget.value.id}/password`, { password: resetPassword.value })
    toast.success('パスワードを再設定しました')
    resetTarget.value = null
  } catch (e) {
    resetError.value = e.message
  }
}

onMounted(load)
</script>

<style scoped lang="scss">
table {
  width: 100%;
  border-collapse: collapse;

  th, td {
    text-align: left;
    padding: 10px 12px;
    border-bottom: 1px solid var(--border);
  }

  th {
    font-size: 12px;
    color: var(--text-muted);
  }
}

.inline-input {
  width: 160px;
}

.user-icon {
  width: 28px;
  height: 28px;
  border-radius: 50%;
  background: var(--primary);
  color: #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  font-weight: 600;
  overflow: hidden;

  img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
  }
}

.actions-cell {
  text-align: right;
}

.error {
  color: var(--danger);
  font-size: 13px;
}
</style>
