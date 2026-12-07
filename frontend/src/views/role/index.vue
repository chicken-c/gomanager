<template>
  <div class="page-card">
    <div class="toolbar">
      <div class="toolbar-left">
        <el-input v-model="query.keyword" placeholder="搜索角色名称/编码" clearable style="width: 220px" @keyup.enter="loadData" />
        <el-button type="primary" @click="loadData">查询</el-button>
      </div>
      <div class="toolbar-right">
        <el-button v-perm="'sys:role:create'" type="primary" @click="openForm()">新增角色</el-button>
      </div>
    </div>

    <el-table v-loading="loading" :data="list" border stripe>
      <el-table-column prop="id" label="ID" width="70" />
      <el-table-column prop="code" label="角色编码" width="160" />
      <el-table-column prop="name" label="角色名称" width="160" />
      <el-table-column prop="sort" label="排序" width="80" />
      <el-table-column label="状态" width="90">
        <template #default="{ row }">
          <el-tag :type="row.status === 1 ? 'success' : 'danger'">{{ row.status === 1 ? '启用' : '禁用' }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="remark" label="备注" show-overflow-tooltip />
      <el-table-column label="操作" width="210" fixed="right">
        <template #default="{ row }">
          <el-button v-perm="'sys:role:assign-menu'" link type="primary" @click="openPermDrawer(row)">分配权限</el-button>
          <el-button v-perm="'sys:role:update'" link type="primary" @click="openForm(row)">编辑</el-button>
          <el-button
            v-perm="'sys:role:delete'"
            link
            type="danger"
            :disabled="row.code === 'super_admin'"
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
        layout="total, prev, pager, next"
        @current-change="loadData"
      />
    </div>

    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑角色' : '新增角色'" width="460px">
      <el-form :model="form" label-width="86px">
        <el-form-item label="角色编码">
          <el-input v-model="form.code" :disabled="form.code === 'super_admin'" placeholder="如 operator" />
        </el-form-item>
        <el-form-item label="角色名称">
          <el-input v-model="form.name" />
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
        <el-form-item label="备注">
          <el-input v-model="form.remark" type="textarea" rows="2" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit">保存</el-button>
      </template>
    </el-dialog>

    <!-- 角色菜单权限分配抽屉 -->
    <el-drawer v-model="permDrawerVisible" :title="`分配权限：${permRoleName}`" size="420px">
      <el-tree
        ref="menuTreeRef"
        :data="menuTree"
        show-checkbox
        node-key="id"
        default-expand-all
        check-strictly
        :props="{ label: 'title', children: 'children' }"
      >
        <template #default="{ data }">
          <span>{{ data.title }}</span>
          <el-tag v-if="data.perms" size="small" type="info" style="margin-left: 8px">{{ data.perms }}</el-tag>
        </template>
      </el-tree>
      <template #footer>
        <el-button @click="permDrawerVisible = false">取消</el-button>
        <el-button type="primary" @click="saveRoleMenus">保存权限</el-button>
      </template>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { nextTick, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox, type ElTree } from 'element-plus'
import { roleApi, type RoleItem } from '@/api/role'
import { menuApi } from '@/api/menu'
import type { MenuNode } from '@/types/api'

const loading = ref(false)
const list = ref<RoleItem[]>([])
const total = ref(0)
const query = reactive({ page: 1, page_size: 10, keyword: '' })

const dialogVisible = ref(false)
const editingId = ref<number | null>(null)
const form = reactive({ code: '', name: '', sort: 0, status: 1, remark: '' })

const permDrawerVisible = ref(false)
const permRoleId = ref(0)
const permRoleName = ref('')
const menuTree = ref<MenuNode[]>([])
const menuTreeRef = ref<InstanceType<typeof ElTree>>()

async function loadData() {
  loading.value = true
  try {
    const res = await roleApi.list(query)
    list.value = res.data.list || []
    total.value = res.data.total || 0
  } finally {
    loading.value = false
  }
}

function openForm(row?: RoleItem) {
  editingId.value = row ? row.id : null
  form.code = row?.code || ''
  form.name = row?.name || ''
  form.sort = row?.sort ?? 0
  form.status = row?.status ?? 1
  form.remark = row?.remark || ''
  dialogVisible.value = true
}

async function handleSubmit() {
  if (editingId.value) {
    await roleApi.update(editingId.value, form)
    ElMessage.success('更新成功')
  } else {
    await roleApi.create(form)
    ElMessage.success('新增成功')
  }
  dialogVisible.value = false
  loadData()
}

async function handleDelete(row: RoleItem) {
  await ElMessageBox.confirm(`确认删除角色 ${row.name} 吗？`, '提示', { type: 'warning' })
  await roleApi.remove(row.id)
  ElMessage.success('删除成功')
  loadData()
}

async function openPermDrawer(row: RoleItem) {
  permRoleId.value = row.id
  permRoleName.value = row.name
  const [treeRes, idsRes] = await Promise.all([menuApi.tree(), roleApi.getMenus(row.id)])
  menuTree.value = treeRes.data || []
  permDrawerVisible.value = true
  await nextTick()
  menuTreeRef.value?.setCheckedKeys(idsRes.data || [], false)
}

async function saveRoleMenus() {
  const checked = (menuTreeRef.value?.getCheckedKeys(false) || []) as number[]
  await roleApi.assignMenus(permRoleId.value, checked)
  ElMessage.success('权限分配已生效')
  permDrawerVisible.value = false
}

onMounted(loadData)
</script>
