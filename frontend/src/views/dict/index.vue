<template>
  <el-row :gutter="16">
    <!-- 左侧：字典类型 -->
    <el-col :xs="24" :lg="10">
      <div class="page-card">
        <div class="toolbar">
          <div class="toolbar-left">
            <el-input v-model="typeQuery.keyword" placeholder="搜索字典编码/名称" clearable style="width: 180px" @keyup.enter="loadTypes" />
            <el-button type="primary" @click="loadTypes">查询</el-button>
          </div>
          <el-button v-perm="'sys:dict:create'" type="primary" @click="openTypeForm()">新增类型</el-button>
        </div>

        <el-table
          v-loading="typeLoading"
          :data="typeList"
          border
          highlight-current-row
          @current-change="handleSelectType"
        >
          <el-table-column prop="code" label="编码" min-width="120" />
          <el-table-column prop="name" label="名称" min-width="110" />
          <el-table-column label="操作" width="110">
            <template #default="{ row }">
              <el-button v-perm="'sys:dict:update'" link type="primary" @click.stop="openTypeForm(row)">编辑</el-button>
              <el-button v-perm="'sys:dict:delete'" link type="danger" @click.stop="deleteType(row)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </el-col>

    <!-- 右侧：字典项 -->
    <el-col :xs="24" :lg="14">
      <div class="page-card">
        <div class="toolbar">
          <div class="toolbar-left">
            <strong>
              字典项列表
              <span v-if="currentType" style="color: #2563eb">({{ currentType.name }} / {{ currentType.code }})</span>
            </strong>
          </div>
          <el-button v-perm="'sys:dict:create'" type="primary" :disabled="!currentType" @click="openItemForm()">
            新增字典项
          </el-button>
        </div>

        <el-table v-loading="itemLoading" :data="itemList" border stripe>
          <el-table-column prop="label" label="标签" width="120" />
          <el-table-column prop="value" label="键值" width="100" />
          <el-table-column label="预览样式" width="110">
            <template #default="{ row }">
              <el-tag :type="row.tag_type || 'info'">{{ row.label }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="sort" label="排序" width="70" />
          <el-table-column label="状态" width="80">
            <template #default="{ row }">
              <el-tag size="small" :type="row.status === 1 ? 'success' : 'danger'">
                {{ row.status === 1 ? '启用' : '禁用' }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="120">
            <template #default="{ row }">
              <el-button v-perm="'sys:dict:update'" link type="primary" @click="openItemForm(row)">编辑</el-button>
              <el-button v-perm="'sys:dict:delete'" link type="danger" @click="deleteItem(row)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </el-col>

    <el-dialog v-model="typeDialogVisible" :title="editingTypeId ? '编辑字典类型' : '新增字典类型'" width="440px">
      <el-form :model="typeForm" label-width="80px">
        <el-form-item label="编码"><el-input v-model="typeForm.code" /></el-form-item>
        <el-form-item label="名称"><el-input v-model="typeForm.name" /></el-form-item>
        <el-form-item label="状态">
          <el-radio-group v-model="typeForm.status">
            <el-radio :value="1">启用</el-radio>
            <el-radio :value="0">禁用</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="备注"><el-input v-model="typeForm.remark" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="typeDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitType">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="itemDialogVisible" :title="editingItemId ? '编辑字典项' : '新增字典项'" width="440px">
      <el-form :model="itemForm" label-width="80px">
        <el-form-item label="标签"><el-input v-model="itemForm.label" /></el-form-item>
        <el-form-item label="键值"><el-input v-model="itemForm.value" /></el-form-item>
        <el-form-item label="Tag 样式">
          <el-select v-model="itemForm.tag_type" clearable style="width: 100%">
            <el-option label="primary" value="primary" />
            <el-option label="success" value="success" />
            <el-option label="warning" value="warning" />
            <el-option label="danger" value="danger" />
            <el-option label="info" value="info" />
          </el-select>
        </el-form-item>
        <el-form-item label="排序"><el-input-number v-model="itemForm.sort" :min="0" /></el-form-item>
        <el-form-item label="状态">
          <el-radio-group v-model="itemForm.status">
            <el-radio :value="1">启用</el-radio>
            <el-radio :value="0">禁用</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="itemDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitItem">保存</el-button>
      </template>
    </el-dialog>
  </el-row>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { dictApi, type DictType } from '@/api/dict'
import type { DictItem } from '@/types/api'

const typeLoading = ref(false)
const itemLoading = ref(false)
const typeList = ref<DictType[]>([])
const itemList = ref<DictItem[]>([])
const currentType = ref<DictType | null>(null)
const typeQuery = reactive({ page: 1, page_size: 50, keyword: '' })

const typeDialogVisible = ref(false)
const editingTypeId = ref<number | null>(null)
const typeForm = reactive({ code: '', name: '', status: 1, remark: '' })

const itemDialogVisible = ref(false)
const editingItemId = ref<number | null>(null)
const itemForm = reactive({ type_id: 0, label: '', value: '', tag_type: 'primary', sort: 0, status: 1, remark: '' })

async function loadTypes() {
  typeLoading.value = true
  try {
    const res = await dictApi.listTypes(typeQuery)
    typeList.value = res.data.list || []
    if (typeList.value.length && !currentType.value) {
      handleSelectType(typeList.value[0])
    }
  } finally {
    typeLoading.value = false
  }
}

async function handleSelectType(row: DictType | null) {
  currentType.value = row
  if (!row) {
    itemList.value = []
    return
  }
  itemLoading.value = true
  try {
    const res = await dictApi.listItemsByTypeId(row.id)
    itemList.value = res.data || []
  } finally {
    itemLoading.value = false
  }
}

function openTypeForm(row?: DictType) {
  editingTypeId.value = row ? row.id : null
  typeForm.code = row?.code || ''
  typeForm.name = row?.name || ''
  typeForm.status = row?.status ?? 1
  typeForm.remark = row?.remark || ''
  typeDialogVisible.value = true
}

async function submitType() {
  if (editingTypeId.value) {
    await dictApi.updateType(editingTypeId.value, typeForm)
  } else {
    await dictApi.createType(typeForm)
  }
  ElMessage.success('保存成功')
  typeDialogVisible.value = false
  loadTypes()
}

async function deleteType(row: DictType) {
  await ElMessageBox.confirm(`确认删除字典类型 ${row.name} 吗？`, '提示', { type: 'warning' })
  await dictApi.removeType(row.id)
  ElMessage.success('删除成功')
  if (currentType.value?.id === row.id) currentType.value = null
  loadTypes()
}

function openItemForm(row?: DictItem) {
  editingItemId.value = row ? row.id : null
  itemForm.type_id = currentType.value?.id || 0
  itemForm.label = row?.label || ''
  itemForm.value = row?.value || ''
  itemForm.tag_type = row?.tag_type || 'primary'
  itemForm.sort = row?.sort ?? 0
  itemForm.status = row?.status ?? 1
  itemForm.remark = row?.remark || ''
  itemDialogVisible.value = true
}

async function submitItem() {
  if (editingItemId.value) {
    await dictApi.updateItem(editingItemId.value, itemForm)
  } else {
    await dictApi.createItem(itemForm)
  }
  ElMessage.success('保存成功，缓存已同步失效')
  itemDialogVisible.value = false
  if (currentType.value) handleSelectType(currentType.value)
}

async function deleteItem(row: DictItem) {
  await ElMessageBox.confirm(`确认删除字典项 ${row.label} 吗？`, '提示', { type: 'warning' })
  await dictApi.removeItem(row.id)
  ElMessage.success('删除成功')
  if (currentType.value) handleSelectType(currentType.value)
}

onMounted(loadTypes)
</script>
