<template>
  <div class="login card">
    <h1>Visha <span class="sub">製品検証チケット管理</span></h1>
    <form @submit.prevent="submit">
      <div class="form-row">
        <div>
          <label>ユーザー名</label>
          <input v-model="name" type="text" autocomplete="username" required />
        </div>
      </div>
      <div class="form-row">
        <div>
          <label>パスワード</label>
          <input v-model="password" type="password" autocomplete="current-password" required />
        </div>
      </div>
      <p v-if="error" class="error">{{ error }}</p>
      <button class="btn-primary" type="submit" :disabled="busy">
        {{ busy ? 'ログイン中...' : 'ログイン' }}
      </button>
    </form>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const auth = useAuthStore()
const router = useRouter()
const name = ref('')
const password = ref('')
const error = ref('')
const busy = ref(false)

async function submit() {
  busy.value = true
  error.value = ''
  try {
    await auth.login(name.value, password.value)
    router.push('/')
  } catch (e) {
    error.value = e.message
  } finally {
    busy.value = false
  }
}
</script>

<style scoped lang="scss">
.login {
  text-align: center;
  padding: 32px;

  h1 {
    margin-top: 0;
    font-size: 20px;

    .sub {
      font-size: 14px;
      color: var(--text-muted);
      font-weight: 400;
    }
  }

  form {
    text-align: left;
  }

  button {
    width: 100%;
    padding: 10px;
    font-size: 14px;
  }

  .form-row > div {
    flex: none;
  }
}

.error {
  color: var(--danger);
  font-size: 13px;
}
</style>
