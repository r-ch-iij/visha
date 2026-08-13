import { defineStore } from 'pinia'
import { api, getToken, setToken } from '../api'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    user: null,
    token: getToken(),
    loaded: false,
  }),
  getters: {
    isAdmin: (s) => s.user?.role === 'admin',
    isLoggedIn: (s) => !!s.token,
  },
  actions: {
    async login(name, password) {
      const data = await api.post('/login', { name, password })
      this.token = data.token
      this.user = data.user
      setToken(data.token)
    },
    async fetchMe() {
      if (!this.token) {
        this.loaded = true
        return null
      }
      try {
        this.user = await api.get('/auth')
      } catch (e) {
        this.user = null
        this.token = null
        setToken(null)
      }
      this.loaded = true
      return this.user
    },
    logout() {
      this.user = null
      this.token = null
      setToken(null)
    },
  },
})
