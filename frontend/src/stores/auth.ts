import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { authApi } from '@/api/auth'
import { menuApi } from '@/api/menu'
import { tokenStorage } from '@/utils/request'
import type { CurrentUser, MenuNode } from '@/types/api'

export const useAuthStore = defineStore('auth', () => {
  const user = ref<CurrentUser | null>(null)
  const menus = ref<MenuNode[]>([])
  const permissions = ref<string[]>([])
  const loaded = ref(false)

  const isLoggedIn = computed(() => Boolean(tokenStorage.getAccess()))

  function hasPerm(code: string): boolean {
    if (!code) return true
    if (permissions.value.includes('*:*:*')) return true
    return permissions.value.includes(code)
  }

  async function login(username: string, password: string) {
    const res = await authApi.login({ username, password })
    tokenStorage.setTokens(res.data.access_token, res.data.refresh_token)
    user.value = res.data.user
    permissions.value = res.data.user.permissions || []
    await fetchMyMenus()
    loaded.value = true
  }

  async function fetchProfileAndMenus() {
    const [meRes, menuRes] = await Promise.all([authApi.me(), menuApi.my()])
    user.value = meRes.data
    menus.value = menuRes.data.menus || []
    permissions.value = menuRes.data.permissions || meRes.data.permissions || []
    loaded.value = true
  }

  async function fetchMyMenus() {
    const res = await menuApi.my()
    menus.value = res.data.menus || []
    permissions.value = res.data.permissions || []
  }

  async function logout() {
    try {
      await authApi.logout(tokenStorage.getRefresh())
    } catch {
      // 忽略网络错误，始终清理本地会话
    } finally {
      reset()
    }
  }

  function reset() {
    tokenStorage.clear()
    user.value = null
    menus.value = []
    permissions.value = []
    loaded.value = false
  }

  return {
    user,
    menus,
    permissions,
    loaded,
    isLoggedIn,
    hasPerm,
    login,
    fetchProfileAndMenus,
    fetchMyMenus,
    logout,
    reset,
  }
})
