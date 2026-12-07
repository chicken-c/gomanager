<template>
  <div class="login-page">
    <div class="login-card">
      <div class="login-header">
        <div class="logo-badge">GM</div>
        <h1>GoManager 后台管理系统</h1>
        <p>Go + Gin + GORM + MySQL + Redis 生产级全栈演示</p>
      </div>

      <el-form ref="formRef" :model="form" :rules="rules" label-position="top" @keyup.enter="handleSubmit">
        <el-form-item label="用户名" prop="username">
          <el-input v-model="form.username" placeholder="请输入用户名" size="large" prefix-icon="User" />
        </el-form-item>
        <el-form-item label="密码" prop="password">
          <el-input
            v-model="form.password"
            type="password"
            show-password
            placeholder="请输入密码"
            size="large"
            prefix-icon="Lock"
          />
        </el-form-item>

        <el-button type="primary" size="large" style="width: 100%; margin-top: 8px" :loading="loading" @click="handleSubmit">
          登 录
        </el-button>
      </el-form>

      <div class="demo-accounts">
        <div class="demo-title">快捷体验测试账号（演示 RBAC 权限差异）：</div>
        <div class="demo-btns">
          <el-button size="small" plain type="primary" @click="fillAccount('admin', 'Admin@123')">
            超级管理员 (admin)
          </el-button>
          <el-button size="small" plain type="warning" @click="fillAccount('operator', 'Operator@123')">
            运维操作员 (operator)
          </el-button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

const formRef = ref<FormInstance>()
const loading = ref(false)
const form = reactive({
  username: 'admin',
  password: '',
})

const rules: FormRules = {
  username: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }],
}

function fillAccount(u: string, p: string) {
  form.username = u
  form.password = p
}

async function handleSubmit() {
  if (!formRef.value) return
  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return

  loading.value = true
  try {
    await authStore.login(form.username.trim(), form.password)
    ElMessage.success('登录成功')
    const redirect = (route.query.redirect as string) || '/dashboard'
    router.replace(redirect)
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: radial-gradient(circle at 20% 20%, #1e3a8a 0%, #0f172a 55%, #020617 100%);
  padding: 20px;
}

.login-card {
  width: 100%;
  max-width: 420px;
  background: #ffffff;
  border-radius: 14px;
  padding: 36px 32px 28px;
  box-shadow: 0 24px 60px rgba(0, 0, 0, 0.35);
}

.login-header {
  text-align: center;
  margin-bottom: 24px;
}

.logo-badge {
  width: 48px;
  height: 48px;
  margin: 0 auto 12px;
  border-radius: 12px;
  background: linear-gradient(135deg, #2563eb, #0ea5e9);
  color: #fff;
  font-weight: 800;
  font-size: 18px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.login-header h1 {
  margin: 0 0 6px;
  font-size: 22px;
  color: #0f172a;
}

.login-header p {
  margin: 0;
  font-size: 13px;
  color: #64748b;
}

.demo-accounts {
  margin-top: 22px;
  padding-top: 16px;
  border-top: 1px dashed #e2e8f0;
}

.demo-title {
  font-size: 12px;
  color: #64748b;
  margin-bottom: 10px;
}

.demo-btns {
  display: flex;
  gap: 10px;
  justify-content: space-between;
}

.demo-btns .el-button {
  flex: 1;
}
</style>
