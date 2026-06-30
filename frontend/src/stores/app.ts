import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { UserInfo } from '@/types'

export const useAppStore = defineStore('app', () => {
  const user = ref<UserInfo | null>(null)
  const sidebarCollapsed = ref(false)

  function setUser(u: UserInfo | null) {
    user.value = u
    if (u) {
      localStorage.setItem('user', JSON.stringify(u))
    } else {
      localStorage.removeItem('user')
    }
  }

  function loadUser() {
    const stored = localStorage.getItem('user')
    if (stored) {
      try {
        user.value = JSON.parse(stored)
      } catch {
        user.value = null
      }
    }
  }

  function toggleSidebar() {
    sidebarCollapsed.value = !sidebarCollapsed.value
  }

  function logout() {
    setUser(null)
    localStorage.removeItem('token')
  }

  return {
    user,
    sidebarCollapsed,
    setUser,
    loadUser,
    toggleSidebar,
    logout,
  }
})
