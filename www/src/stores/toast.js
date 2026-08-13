import { defineStore } from 'pinia'

let nextId = 1

export const useToastStore = defineStore('toast', {
  state: () => ({
    items: [],
  }),
  actions: {
    show(message, type = 'info') {
      const id = nextId++
      this.items.push({ id, message, type })
      setTimeout(() => {
        this.items = this.items.filter((t) => t.id !== id)
      }, 3500)
    },
    success(message) {
      this.show(message, 'success')
    },
    error(message) {
      this.show(message, 'error')
    },
  },
})
