<template>
  <div id="app">
    <CommonHeader v-if="auth.isLoggedIn" />
    <main class="page" :class="{ 'page--auth': !auth.isLoggedIn }">
      <router-view />
    </main>
    <div class="toasts">
      <div v-for="t in toast.items" :key="t.id" class="toast" :class="'toast--' + t.type">
        {{ t.message }}
      </div>
    </div>
  </div>
</template>

<script setup>
import { useAuthStore } from './stores/auth'
import { useToastStore } from './stores/toast'
import CommonHeader from './components/CommonHeader.vue'

const auth = useAuthStore()
const toast = useToastStore()
</script>
