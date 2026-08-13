<template>
  <header class="topbar">
    <div class="topbar-inner">
      <RouterLink to="/" class="brand">Visha</RouterLink>
      <nav class="nav">
        <RouterLink to="/" exact-active-class="active">ダッシュボード</RouterLink>
        <RouterLink to="/tickets" active-class="active">チケット</RouterLink>
        <RouterLink to="/board" active-class="active">ボード</RouterLink>
        <RouterLink to="/knowledge" active-class="active">ナレッジ</RouterLink>
        <RouterLink v-if="auth.isAdmin" to="/templates" active-class="active">テンプレート</RouterLink>
        <RouterLink v-if="auth.isAdmin" to="/admin" active-class="active">ユーザー管理</RouterLink>
      </nav>
      <div class="right">
        <RouterLink to="/settings" class="me">
          <span class="avatar">
            <img v-if="auth.user?.iconPath" :src="auth.user.iconPath" alt="" />
            <template v-else>{{ initial }}</template>
          </span>
          <span class="name">{{ auth.user?.displayName }}</span>
        </RouterLink>
        <button class="btn-sm" @click="logout">ログアウト</button>
      </div>
    </div>
  </header>
</template>

<script setup>
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const auth = useAuthStore()
const router = useRouter()

const initial = computed(() => (auth.user?.displayName || auth.user?.name || '?').slice(0, 1))

function logout() {
  auth.logout()
  router.push('/login')
}
</script>

<style scoped lang="scss">
.topbar {
  background: #111827;
  color: #fff;
  position: sticky;
  top: 0;
  z-index: 50;
}

.topbar-inner {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 24px;
  height: 52px;
  display: flex;
  align-items: center;
  gap: 24px;
}

.brand {
  color: #fff;
  font-weight: 700;
  font-size: 15px;
}

.nav {
  display: flex;
  gap: 4px;
  flex: 1;

  a {
    color: #cbd5e1;
    padding: 6px 12px;
    border-radius: 6px;
    font-size: 13px;

    &:hover {
      background: rgba(255, 255, 255, 0.08);
      color: #fff;
    }

    &.active {
      background: rgba(255, 255, 255, 0.14);
      color: #fff;
      font-weight: 600;
    }
  }
}

.right {
  display: flex;
  align-items: center;
  gap: 10px;
}

.me {
  display: flex;
  align-items: center;
  gap: 8px;
  color: #e5e7eb;
  font-size: 13px;

  &:hover {
    color: #fff;
  }
}

.avatar {
  width: 28px;
  height: 28px;
  border-radius: 50%;
  background: var(--primary);
  color: #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 13px;
  font-weight: 600;
  overflow: hidden;
  flex-shrink: 0;

  img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
  }
}

.topbar button {
  background: transparent;
  border-color: #374151;
  color: #cbd5e1;

  &:hover {
    background: rgba(255, 255, 255, 0.08);
    color: #fff;
  }
}
</style>
