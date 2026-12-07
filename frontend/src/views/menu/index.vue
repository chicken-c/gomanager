<template>
  <div class="page-card">
    <div class="toolbar">
      <div class="toolbar-left">
        <el-input v-model="query.title" placeholder="按菜单标题搜索" clearable style="width: 220px" @keyup.enter="loadTree" />
        <el-button type="primary" @click="loadTree">查询</el-button>
      </div>
      <div class="toolbar-right">
        <el-button v-perm="'sys:menu:create'" type="primary" @click="openForm(undefined, 0)">新增根节点</el-button>
      </div>
    </div>

    <el-table v-loading="loading" :data="treeData" row-key="id" default-expand-all border>
      <el-table-column prop="title" label="名称" min-width="180" />
      <el-table-column label="类型" width="90">
        <template #default="{ row }">
          <el-tag :type="row.type === 1 ? 'info' : row.type === 2 ? 'primary' : 'warning'" size="small">
            {{ row.type === 1 ? '目录' : row.type === 2 ? '菜单' : '按钮' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="perms" label="权限码" min-width="170" />
      <el-table-column prop="path" label="路由路径" min-width="150" />
      <el-table-column prop="component" label="组件路径" min-width="170" show-overflow-tooltip />
      <el-table-column prop="sort" label="排序" width="70" />
      <el-table-column label="操作" width="200" fixed="right">
        <template #default="{ row }">
          <el-button v-perm="'sys:menu:create'" link type="primary" @click="openForm(undefined, row.id)">新增子项</el-button>
          <el-button v-perm="'sys:menu:update'" link type="primary" @click="openForm(row)">编辑</el-button>
          <el-button v-perm="'sys:menu:delete'" link type="danger" @click="handleDelete(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑菜单权限' : '新增菜单权限'" width="520px">
      <el-form :model="form" label-width="96px">
        <el-form-item label="父节点 ID">
          <el-input-number v-model="form.parent_id" :min="0" />
        </el-form-item>
        <el-form-item label="节点类型">
          <el-radio-group v-model="form.type">
            <el-radio :value="1">目录</el-radio>
            <el-radio :value="2">菜单页面</el-radio>
            <el-radio :value="3">按钮/接口权限</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="标题">
          <el-input v-model="form.title" />
        </el-form-item>
        <el-form-item label="权限码">
          <el-input v-model="form.perms" placeholder="如 sys:user:create" />
        </el-form-item>
        <el-form-item v-if="form.type !== 3" label="路由路径">
          <el-input v-model="form.path" placeholder="如 /system/users" />
        </el-form-item>
        <el-form-item v-if="form.type === 2" label="前端组件">
          <el-input v-model="form.component" placeholder="如 views/user/index" />
        </el-form-item>
        <el-form-item v-if="form.type !== 3" label="图标">
          <el-input v-model="form.icon" placeholder="Element Plus 图标名，如 User" />
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="form.sort" :min="0" />
        </el-form-item>
        <el-form-item label="状态">
          <el-radio-group v-model="form.status">
            <el-radio :value="1">启用</el-radio>
            <el-radio :value="0">禁用</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { menuApi } from '@/api/menu'
import type { MenuNode } from '@/types/api'

const loading = ref(false)
const treeData = ref<MenuNode[]>([])
const query = reactive({ title: '' })

const dialogVisible = ref(false)
const editingId = ref<number | null>(null)
const form = reactive({
  parent_id: 0,
  title: '',
  type: 2,
  path: '',
  component: '',
  perms: '',
  icon: '',
  sort: 0,
  visible: 1,
  status: 1,
})

async function loadTree() {
  loading.value = true
  try {
    const res = await menuApi.tree(query)
    treeData.value = res.data || []
  } finally {
    loading.value = false
  }
}

function openForm(row?: MenuNode, parentId = 0) {
  editingId.value = row ? row.id : null
  form.parent_id = row ? row.parent_id : parentId
  form.title = row?.title || ''
  form.type = row?.type || (parentId > 0 ? 3 : 2)
  form.path = row?.path || ''
  form.component = row?.component || ''
  form.perms = row?.perms || ''
  form.icon = row?.icon || ''
  form.sort = row?.sort ?? 0
  form.visible = row?.visible ?? 1
  form.status = row?.status ?? 1
  dialogVisible.value = true
}

async function handleSubmit() {
  if (editingId.value) {
    await menuApi.update(editingId.value, form)
    ElMessage.success('更新成功')
  } else {
    await menuApi.create(form)
    ElMessage.success('新增成功')
  }
  dialogVisible.value = false
  loadTree()
}

async function handleDelete(row: MenuNode) {
  await ElMessageBox.confirm(`确认删除节点「${row.title}」吗？`, '提示', { type: 'warning' })
  await menuApi.remove(row.id)
  ElMessage.success('删除成功')
  loadTree()
}

onMounted(loadTree)
</script>
