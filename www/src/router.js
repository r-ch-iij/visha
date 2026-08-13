import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from './stores/auth'

const routes = [
  { path: '/login', name: 'login', component: () => import('./components/Login.vue') },
  { path: '/', name: 'dashboard', component: () => import('./components/Dashboard.vue') },
  { path: '/tickets', name: 'tickets', component: () => import('./components/TicketList.vue') },
  { path: '/tickets/:id', name: 'ticket', component: () => import('./components/TicketDetail.vue') },
  { path: '/board', name: 'board', component: () => import('./components/TicketBoard.vue') },
  { path: '/knowledge', name: 'knowledge', component: () => import('./components/Knowledge.vue') },
  { path: '/templates', name: 'templates', component: () => import('./components/TemplateAdmin.vue') },
  { path: '/admin', name: 'admin', component: () => import('./components/AdminUsers.vue') },
  { path: '/settings', name: 'settings', component: () => import('./components/Settings.vue') },
  { path: '/:pathMatch(.*)*', name: 'notfound', component: () => import('./components/NotFound.vue') },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.beforeEach(async (to) => {
  const auth = useAuthStore()
  if (!auth.loaded) {
    await auth.fetchMe()
  }
  if (to.name === 'login') {
    if (auth.isLoggedIn) return { name: 'dashboard' }
    return true
  }
  if (!auth.isLoggedIn) {
    return { name: 'login' }
  }
  if (to.name === 'admin' && !auth.isAdmin) {
    return { name: 'dashboard' }
  }
  return true
})

export default router
