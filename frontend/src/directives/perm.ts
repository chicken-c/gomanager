import type { Directive } from 'vue'
import { useAuthStore } from '@/stores/auth'

/**
 * 全局按钮权限指令：v-perm="'sys:user:create'" 或 v-perm="['sys:user:create', 'sys:user:update']"
 * 当用户无匹配权限且不含通配符 *:*:* 时，直接从 DOM 中移除元素。
 */
export const permDirective: Directive<HTMLElement, string | string[]> = {
  mounted(el, binding) {
    const authStore = useAuthStore()
    const required = binding.value
    if (!required) return
    const allowed = Array.isArray(required)
      ? required.some((code) => authStore.hasPerm(code))
      : authStore.hasPerm(required)
    if (!allowed) {
      el.parentNode?.removeChild(el)
    }
  },
}
