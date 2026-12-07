import { createRouter, createWebHistory, RouteRecordRaw } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { tokenStorage } from '@/utils/request'

const routes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/login/index.vue'),
    meta: { title: '登录', public: true },
  },
  {
    path: '/',
    component: () => import('@/layouts/MainLayout.vue'),
    redirect: '/dashboard',
    children: [
      {
        path: '/dashboard',
        name: 'Dashboard',
        component: () => import('@/views/dashboard/index.vue'),
        meta: { title: '数据看板', perm: 'sys:dashboard:view' },
      },
      {
        path: '/system/users',
        name: 'Users',
        component: () => import('@/views/user/index.vue'),
        meta: { title: '用户管理', perm: 'sys:user:list' },
      },
      {
        path: '/system/roles',
        name: 'Roles',
        component: () => import('@/views/role/index.vue'),
        meta: { title: '角色管理', perm: 'sys:role:list' },
      },
      {
        path: '/system/menus',
        name: 'Menus',
        component: () => import('@/views/menu/index.vue'),
        meta: { title: '菜单管理', perm: 'sys:menu:list' },
      },
      {
        path: '/system/dict',
        name: 'Dict',
        component: () => import('@/views/dict/index.vue'),
        meta: { title: '数据字典', perm: 'sys:dict:list' },
      },
      {
        path: '/ops/audit-logs',
        name: 'AuditLogs',
        component: () => import('@/views/audit/index.vue'),
        meta: { title: '审计日志', perm: 'sys:audit:list' },
      },
      {
        path: '/ops/files',
        name: 'Files',
        component: () => import('@/views/file/index.vue'),
        meta: { title: '文件管理', perm: 'sys:file:list' },
      },
      {
        path: '/ops/cron-jobs',
        name: 'CronJobs',
        component: () => import('@/views/cron/index.vue'),
        meta: { title: '定时任务', perm: 'sys:job:list' },
      },
      {
        path: '/message/notices',
        name: 'Notices',
        component: () => import('@/views/notice/index.vue'),
        meta: { title: '通知公告', perm: 'sys:notice:list' },
      },
      {
        path: '/profile',
        name: 'Profile',
        component: () => import('@/views/profile/index.vue'),
        meta: { title: '个人中心' },
      },
    ],
  },
  {
    path: '/:pathMatch(.*)*',
    redirect: '/dashboard',
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.beforeEach(async (to, _from, next) => {
  document.title = to.meta?.title ? `${to.meta.title} - GoManager` : 'GoManager'

  const hasToken = Boolean(tokenStorage.getAccess())
  if (to.meta.public) {
    if (hasToken && to.path === '/login') {
      return next('/dashboard')
    }
    return next()
  }

  if (!hasToken) {
    return next({ path: '/login', query: { redirect: to.fullPath } })
  }

  const authStore = useAuthStore()
  if (!authStore.loaded) {
    try {
      await authStore.fetchProfileAndMenus()
    } catch {
      authStore.reset()
      return next('/login')
    }
  }

  const requiredPerm = to.meta?.perm as string | undefined
  if (requiredPerm && !authStore.hasPerm(requiredPerm)) {
    return next('/profile')
  }

  return next()
})

export default router
