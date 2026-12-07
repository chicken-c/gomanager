<template>
  <el-container class="layout-shell">
    <el-aside :width="collapsed ? '64px' : '224px'" class="layout-aside">
      <div class="brand" @click="router.push('/dashboard')">
        <el-icon size="22" color="#38bdf8"><Platform /></el-icon>
        <span v-if="!collapsed" class="brand-title">GoManager</span>
      </div>

      <el-scrollbar class="menu-scroll">
        <el-menu
          :default-active="route.path"
          :collapse="collapsed"
          background-color="#0f172a"
          text-color="#cbd5e1"
          active-text-color="#38bdf8"
          router
          unique-opened
        >
          <template v-for="item in authStore.menus" :key="item.id">
            <el-sub-menu v-if="item.children && item.children.length" :index="String(item.id)">
              <template #title>
                <el-icon v-if="item.icon"><component :is="item.icon" /></el-icon>
                <span>{{ item.title }}</span>
              </template>
              <el-menu-item v-for="child in item.children" :key="child.id" :index="child.path">
                <el-icon v-if="child.icon"><component :is="child.icon" /></el-icon>
                <span>{{ child.title }}</span>
              </el-menu-item>
            </el-sub-menu>
            <el-menu-item v-else :index="item.path">
              <el-icon v-if="item.icon"><component :is="item.icon" /></el-icon>
              <span>{{ item.title }}</span>
            </el-menu-item>
          </template>
        </el-menu>
      </el-scrollbar>
    </el-aside>

    <el-container>
      <el-header class="layout-header">
        <div class="header-left">
          <el-button text @click="collapsed = !collapsed">
            <el-icon size="18">
              <Expand v-if="collapsed" />
              <Fold v-else />
            </el-icon>
          </el-button>
          <span class="page-title">{{ route.meta.title || 'GoManager' }}</span>
        </div>

        <div class="header-right">
          <a href="/swagger/index.html" target="_blank" class="doc-link">Swagger API</a>

          <el-badge :value="unreadCount" :hidden="unreadCount === 0" class="notice-badge">
            <el-button circle text @click="openNoticeDrawer">
              <el-icon size="18"><Bell /></el-icon>
            </el-button>
          </el-badge>

          <el-dropdown @command="handleUserCommand">
            <span class="user-trigger">
              <el-avatar :size="28" style="background: #2563eb">
                {{ (authStore.user?.nickname || authStore.user?.username || 'U').slice(0, 1).toUpperCase() }}
              </el-avatar>
              <span class="user-name">{{ authStore.user?.nickname || authStore.user?.username }}</span>
              <el-icon><ArrowDown /></el-icon>
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="profile">个人中心 / 修改密码</el-dropdown-item>
                <el-dropdown-item divided command="logout">退出登录</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </el-header>

      <el-main class="layout-main">
        <router-view />
      </el-main>
    </el-container>

    <!-- 顶栏小铃铛：个人通知公告抽屉 -->
    <el-drawer v-model="noticeDrawerVisible" title="系统通知与公告" size="420px">
      <div v-if="myNotices.length === 0" style="padding: 32px 0; text-align: center; color: #94a3b8">
        暂无已发布公告
      </div>
      <div v-for="n in myNotices" :key="n.id" class="notice-card" :class="{ unread: !n.is_read }">
        <div class="notice-card-head">
          <div style="display: flex; align-items: center; gap: 6px">
            <el-tag size="small" :type="n.notice_type === 2 ? 'warning' : 'primary'">
              {{ n.notice_type === 2 ? '公告' : '通知' }}
            </el-tag>
            <strong>{{ n.title }}</strong>
          </div>
          <el-button v-if="!n.is_read" link type="primary" size="small" @click="handleMarkRead(n.id)">
            标为已读
          </el-button>
          <el-tag v-else size="small" type="info">已读</el-tag>
        </div>
        <p class="notice-card-body">{{ n.content }}</p>
        <div class="notice-card-foot">
          <span>发布人：{{ n.publisher_name || '-' }}</span>
          <span>{{ n.published_at ? n.published_at.slice(0, 19).replace('T', ' ') : '' }}</span>
        </div>
      </div>
    </el-drawer>
  </el-container>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useAuthStore } from '@/stores/auth'
import { noticeApi, type MyNoticeItem } from '@/api/notice'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

const collapsed = ref(false)
const noticeDrawerVisible = ref(false)
const myNotices = ref<MyNoticeItem[]>([])
const unreadCount = ref(0)

async function loadMyNotices() {
  try {
    const res = await noticeApi.listMy({ page: 1, page_size: 20 })
    myNotices.value = res.data.list || []
    unreadCount.value = res.data.unread_count || 0
  } catch {
    // 静默忽略
  }
}

async function openNoticeDrawer() {
  noticeDrawerVisible.value = true
  await loadMyNotices()
}

async function handleMarkRead(id: number) {
  await noticeApi.markRead(id)
  ElMessage.success('已标记为已读')
  await loadMyNotices()
}

async function handleUserCommand(cmd: string) {
  if (cmd === 'profile') {
    router.push('/profile')
  } else if (cmd === 'logout') {
    await authStore.logout()
    ElMessage.success('已退出登录')
    router.push('/login')
  }
}

onMounted(() => {
  loadMyNotices()
})
</script>

<style scoped>
.layout-shell {
  height: 100vh;
}

.layout-aside {
  background-color: #0f172a;
  color: #fff;
  transition: width 0.2s ease;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.brand {
  height: 56px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  cursor: pointer;
  border-bottom: 1px solid rgba(255, 255, 255, 0.08);
}

.brand-title {
  font-size: 17px;
  font-weight: 700;
  letter-spacing: 0.5px;
  color: #f8fafc;
}

.menu-scroll {
  flex: 1;
}

:deep(.el-menu) {
  border-right: none;
}

.layout-header {
  height: 56px;
  background: #ffffff;
  border-bottom: 1px solid #e2e8f0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 20px;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 10px;
}

.page-title {
  font-size: 16px;
  font-weight: 600;
  color: #0f172a;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 16px;
}

.doc-link {
  font-size: 13px;
  color: #2563eb;
  text-decoration: none;
}

.doc-link:hover {
  text-decoration: underline;
}

.user-trigger {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  color: #334155;
}

.user-name {
  font-size: 14px;
  font-weight: 500;
}

.layout-main {
  background: #f1f5f9;
  padding: 20px;
  overflow-y: auto;
}

.notice-card {
  border: 1px solid #e2e8f0;
  border-radius: 8px;
  padding: 12px 14px;
  margin-bottom: 12px;
  background: #fff;
}

.notice-card.unread {
  border-left: 3px solid #2563eb;
  background: #f8fafc;
}

.notice-card-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}

.notice-card-body {
  margin: 0 0 8px;
  font-size: 13px;
  color: #475569;
  line-height: 1.6;
  white-space: pre-wrap;
}

.notice-card-foot {
  display: flex;
  justify-content: space-between;
  font-size: 12px;
  color: #94a3b8;
}
</style>
