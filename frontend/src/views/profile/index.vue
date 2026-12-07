<template>
  <el-row :gutter="16">
    <el-col :xs="24" :lg="12">
      <div class="page-card">
        <h3 style="margin-top: 0">个人资料</h3>
        <el-descriptions :column="1" border>
          <el-descriptions-item label="用户名">{{ authStore.user?.username }}</el-descriptions-item>
          <el-descriptions-item label="昵称">{{ authStore.user?.nickname }}</el-descriptions-item>
          <el-descriptions-item label="邮箱">{{ authStore.user?.email || '-' }}</el-descriptions-item>
          <el-descriptions-item label="手机号">{{ authStore.user?.phone || '-' }}</el-descriptions-item>
          <el-descriptions-item label="拥有角色">
            <el-tag v-for="r in authStore.user?.roles || []" :key="r.id" style="margin-right: 6px">
              {{ r.name }} ({{ r.code }})
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="权限码">
            <div style="display: flex; flex-wrap: wrap; gap: 6px">
              <el-tag v-for="p in authStore.permissions" :key="p" size="small" type="info">{{ p }}</el-tag>
            </div>
          </el-descriptions-item>
        </el-descriptions>
      </div>
    </el-col>

    <el-col :xs="24" :lg="12">
      <div class="page-card">
        <h3 style="margin-top: 0">修改登录密码</h3>
        <el-alert
          type="info"
          :closable="false"
          title="修改成功后当前 Access Token 将被立即加入黑名单并强制重新登录。"
          style="margin-bottom: 16px"
        />
        <el-form :model="pwdForm" label-width="96px">
          <el-form-item label="原密码">
            <el-input v-model="pwdForm.old_password" type="password" show-password />
          </el-form-item>
          <el-form-item label="新密码">
            <el-input v-model="pwdForm.new_password" type="password" show-password placeholder="6-64 位字符" />
          </el-form-item>
          <el-form-item label="确认新密码">
            <el-input v-model="pwdForm.confirm_password" type="password" show-password />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" :loading="submitting" @click="handleChangePwd">保存新密码</el-button>
          </el-form-item>
        </el-form>
      </div>
    </el-col>
  </el-row>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { authApi } from '@/api/auth'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const authStore = useAuthStore()
const submitting = ref(false)
const pwdForm = reactive({
  old_password: '',
  new_password: '',
  confirm_password: '',
})

async function handleChangePwd() {
  if (!pwdForm.old_password || !pwdForm.new_password) {
    ElMessage.warning('请完整填写原密码和新密码')
    return
  }
  if (pwdForm.new_password !== pwdForm.confirm_password) {
    ElMessage.warning('两次输入的新密码不一致')
    return
  }
  submitting.value = true
  try {
    await authApi.changePassword({
      old_password: pwdForm.old_password,
      new_password: pwdForm.new_password,
    })
    ElMessage.success('密码修改成功，请重新登录')
    authStore.reset()
    router.replace('/login')
  } finally {
    submitting.value = false
  }
}
</script>
