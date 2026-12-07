<template>
  <div class="page-card">
    <div class="toolbar">
      <div class="toolbar-left">
        <el-input
          v-model="query.keyword"
          placeholder="搜索用户名/昵称/手机号/邮箱"
          clearable
          style="width: 240px"
          @keyup.enter="handleSearch"
        />
        <el-select v-model="query.status" placeholder="状态" clearable style="width: 110px">
          <el-option label="启用" :value="1" />
          <el-option label="禁用" :value="0" />
        </el-select>
        <el-select v-model="query.role_id" placeholder="角色筛选" clearable style="width: 140px">
          <el-option v-for="r in allRoles" :key="r.id" :label="r.name" :value="r.id" />
        </el-select>
        <el-button type="primary" @click="handleSearch">查询</el-button>
        <el-button @click="handleReset">重置</el-button>
      </div>

      <div class="toolbar-right">
        <el-button v-perm="'sys:user:create'" type="primary" @click="openForm()">新增用户</el-button>
        <el-button v-perm="'sys:user:export'" @click="handleExport">导出 Excel</el-button>
        <el-button v-perm="'sys:user:import'" @click="handleDownloadTemplate">导入模板</el-button>
        <el-upload
          v-perm="'sys:user:import'"
          :show-file-list="false"
          accept=".xlsx"
          :before-upload="handleImportUpload"
        >
          <el-button type="success" plain>批量导入</el-button>
        </el-upload>
      </div>
    </div>

    <el-table v-loading="loading" :data="list" border stripe>
      <el-table-column prop="id" label="ID" width="70" />
      <el-table-column prop="username" label="用户名" width="130" />
      <el-table-column prop="nickname" label="昵称" width="130" />
      <el-table-column prop="email" label="邮箱" min-width="160" show-overflow-tooltip />
      <el-table-column prop="phone" label="手机号" width="125" />
      <el-table-column label="角色" min-width="150">
        <template #default="{ row }">
          <el-tag v-for="r in row.roles" :key="r.id" size="small" style="margin-right: 4px">{{ r.name }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="状态" width="90">
        <template #default="{ row }">
          <el-switch
            :model-value="row.status === 1"
            :disabled="row.username === 'admin' || !authStore.hasPerm('sys:user:update')"
            @change="(val: string | number | boolean) => handleStatusChange(row, Boolean(val))"
          />
        </template>
      </el-table-column>
      <el-table-column label="操作" width="240" fixed="right">
        <template #default="{ row }">
          <el-button v-perm="'sys:user:update'" link type="primary" @click="openForm(row)">编辑</el-button>
          <el-button v-perm="'sys:user:assign-role'" link type="primary" @click="openRoleDialog(row)">分配角色</el-button>
          <el-button v-perm="'sys:user:reset-pwd'" link type="warning" @click="handleResetPwd(row)">重置密码</el-button>
          <el-button
            v-perm="'sys:user:delete'"
            link
            type="danger"
            :disabled="row.username === 'admin'"
            @click="handleDelete(row)"
          >
            删除
          </el-button>
        </template>
      </el-table-column>
    </el-table>

    <div class="pager-wrap">
      <el-pagination
        v-model:current-page="query.page"
        v-model:page-size="query.page_size"
        :total="total"
        :page-sizes="[10, 20, 50]"
        layout="total, sizes, prev, pager, next"
        @size-change="loadData"
        @current-change="loadData"
      />
    </div>

    <!-- 新增/编辑弹窗 -->
    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑用户' : '新增用户'" width="500px">
      <el-form :model="form" label-width="86px">
        <el-form-item label="用户名">
          <el-input v-model="form.username" :disabled="Boolean(editingId)" placeholder="3-32位字母/数字/下划线" />
        </el-form-item>
        <el-form-item v-if="!editingId" label="初始密码">
          <el-input v-model="form.password" type="password" show-password placeholder="至少6位" />
        </el-form-item>
        <el-form-item label="昵称">
          <el-input v-model="form.nickname" />
        </el-form-item>
        <el-form-item label="邮箱">
          <el-input v-model="form.email" />
        </el-form-item>
        <el-form-item label="手机号">
          <el-input v-model="form.phone" />
        </el-form-item>
        <el-form-item label="角色">
          <el-select v-model="form.role_ids" multiple style="width: 100%">
            <el-option v-for="r in allRoles" :key="r.id" :label="r.name" :value="r.id" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="handleSubmit">保存</el-button>
      </template>
    </el-dialog>

    <!-- 分配角色弹窗 -->
    <el-dialog v-model="roleDialogVisible" title="分配角色" width="420px">
      <el-checkbox-group v-model="selectedRoleIds">
        <div v-for="r in allRoles" :key="r.id" style="margin-bottom: 8px">
          <el-checkbox :value="r.id">{{ r.name }} ({{ r.code }})</el-checkbox>
        </div>
      </el-checkbox-group>
      <template #footer>
        <el-button @click="roleDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitRoles">确定</el-button>
      </template>
    </el-dialog>

    <!-- Excel 导入结果明细弹窗 -->
    <el-dialog v-model="importResultVisible" title="Excel 批量导入结果" width="640px">
      <div v-if="importResult" style="margin-bottom: 12px">
        共处理 <strong>{{ importResult.total_count }}</strong> 行，成功
        <el-tag type="success">{{ importResult.success_count }}</el-tag> 条，失败
        <el-tag type="danger">{{ importResult.failed_count }}</el-tag> 条。
      </div>
      <el-table v-if="importResult?.errors?.length" :data="importResult.errors" border size="small" max-height="300">
        <el-table-column prop="row" label="Excel 行号" width="100" />
        <el-table-column prop="username" label="用户名" width="140" />
        <el-table-column prop="reason" label="失败原因" />
      </el-table>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { userApi, type UserImportResult, type UserItem } from '@/api/user'
import { roleApi } from '@/api/role'
import { useAuthStore } from '@/stores/auth'
import type { RoleBrief } from '@/types/api'

const authStore = useAuthStore()
const loading = ref(false)
const submitting = ref(false)
const list = ref<UserItem[]>([])
const total = ref(0)
const allRoles = ref<RoleBrief[]>([])

const query = reactive<{
  page: number
  page_size: number
  keyword: string
  status?: number
  role_id?: number
}>({
  page: 1,
  page_size: 10,
  keyword: '',
  status: undefined,
  role_id: undefined,
})

const dialogVisible = ref(false)
const editingId = ref<number | null>(null)
const form = reactive({
  username: '',
  password: '',
  nickname: '',
  email: '',
  phone: '',
  role_ids: [] as number[],
})

const roleDialogVisible = ref(false)
const roleTargetUserId = ref<number>(0)
const selectedRoleIds = ref<number[]>([])

const importResultVisible = ref(false)
const importResult = ref<UserImportResult | null>(null)

async function loadData() {
  loading.value = true
  try {
    const res = await userApi.list(query)
    list.value = res.data.list || []
    total.value = res.data.total || 0
  } finally {
    loading.value = false
  }
}

async function loadRoles() {
  if (!authStore.hasPerm('sys:role:list')) return
  try {
    const res = await roleApi.listAll()
    allRoles.value = res.data || []
  } catch {
    // 无角色查询权限时忽略
  }
}

function handleSearch() {
  query.page = 1
  loadData()
}

function handleReset() {
  query.keyword = ''
  query.status = undefined
  query.role_id = undefined
  handleSearch()
}

function openForm(row?: UserItem) {
  editingId.value = row ? row.id : null
  form.username = row?.username || ''
  form.password = ''
  form.nickname = row?.nickname || ''
  form.email = row?.email || ''
  form.phone = row?.phone || ''
  form.role_ids = row ? row.roles.map((r) => r.id) : []
  dialogVisible.value = true
}

async function handleSubmit() {
  submitting.value = true
  try {
    if (editingId.value) {
      await userApi.update(editingId.value, {
        nickname: form.nickname,
        email: form.email,
        phone: form.phone,
        role_ids: form.role_ids,
      })
      ElMessage.success('更新成功')
    } else {
      await userApi.create(form)
      ElMessage.success('新增成功')
    }
    dialogVisible.value = false
    loadData()
  } finally {
    submitting.value = false
  }
}

async function handleStatusChange(row: UserItem, enabled: boolean) {
  await userApi.updateStatus(row.id, enabled ? 1 : 0)
  ElMessage.success(enabled ? '已启用' : '已禁用')
  loadData()
}

function openRoleDialog(row: UserItem) {
  roleTargetUserId.value = row.id
  selectedRoleIds.value = row.roles.map((r) => r.id)
  roleDialogVisible.value = true
}

async function submitRoles() {
  await userApi.assignRoles(roleTargetUserId.value, selectedRoleIds.value)
  ElMessage.success('角色分配成功')
  roleDialogVisible.value = false
  loadData()
}

async function handleResetPwd(row: UserItem) {
  const { value } = await ElMessageBox.prompt(`为用户 ${row.username} 设置新密码`, '重置密码', {
    inputType: 'password',
    inputPlaceholder: '请输入至少 6 位新密码',
  })
  if (!value || value.length < 6) {
    ElMessage.warning('密码长度不能少于 6 位')
    return
  }
  await userApi.resetPassword(row.id, value)
  ElMessage.success('密码重置成功')
}

async function handleDelete(row: UserItem) {
  await ElMessageBox.confirm(`确认删除用户 ${row.username} 吗？`, '确认删除', { type: 'warning' })
  await userApi.remove(row.id)
  ElMessage.success('删除成功')
  loadData()
}

function downloadBlob(blob: Blob, filename: string) {
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  a.click()
  URL.revokeObjectURL(url)
}

async function handleExport() {
  const res = await userApi.exportExcel(query)
  downloadBlob(new Blob([res.data]), '用户列表.xlsx')
}

async function handleDownloadTemplate() {
  const res = await userApi.downloadTemplate()
  downloadBlob(new Blob([res.data]), '用户导入模板.xlsx')
}

async function handleImportUpload(rawFile: File) {
  const res = await userApi.importExcel(rawFile)
  importResult.value = res.data
  importResultVisible.value = true
  loadData()
  return false
}

onMounted(() => {
  loadRoles()
  loadData()
})
</script>
