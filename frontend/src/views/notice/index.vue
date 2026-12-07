<template>
  <div class="page-card">
    <div class="toolbar">
      <div class="toolbar-left">
        <el-input v-model="query.keyword" placeholder="搜索公告标题/正文" clearable style="width: 220px" @keyup.enter="loadData" />
        <el-select v-model="query.status" placeholder="状态" clearable style="width: 120px">
          <el-option label="草稿" :value="0" />
          <el-option label="已发布" :value="1" />
          <el-option label="已撤回" :value="2" />
        </el-select>
        <el-button type="primary" @click="loadData">查询</el-button>
      </div>
      <div class="toolbar-right">
        <el-button v-perm="'sys:notice:create'" type="primary" @click="openForm()">新增公告</el-button>
      </div>
    </div>

    <el-table v-loading="loading" :data="list" border stripe>
      <el-table-column prop="id" label="ID" width="70" />
      <el-table-column prop="title" label="标题" min-width="200" show-overflow-tooltip />
      <el-table-column label="类型" width="90">
        <template #default="{ row }">
          <el-tag :type="row.notice_type === 2 ? 'warning' : 'primary'" size="small">
            {{ row.notice_type === 2 ? '平台公告' : '系统通知' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="状态" width="90">
        <template #default="{ row }">
          <el-tag size="small" :type="row.status === 1 ? 'success' : row.status === 2 ? 'warning' : 'info'">
            {{ row.status === 1 ? '已发布' : row.status === 2 ? '已撤回' : '草稿' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="read_count" label="已读人数" width="90" />
      <el-table-column prop="publisher_name" label="发布人" width="110" />
      <el-table-column label="发布时间" width="165">
        <template #default="{ row }">{{ row.published_at ? row.published_at.slice(0, 19).replace('T', ' ') : '-' }}</template>
      </el-table-column>
      <el-table-column label="操作" width="220" fixed="right">
        <template #default="{ row }">
          <el-button v-if="row.status !== 1" v-perm="'sys:notice:publish'" link type="success" @click="handlePublish(row)">
            发布
          </el-button>
          <el-button v-if="row.status === 1" v-perm="'sys:notice:publish'" link type="warning" @click="handleRevoke(row)">
            撤回
          </el-button>
          <el-button v-perm="'sys:notice:update'" link type="primary" :disabled="row.status === 1" @click="openForm(row)">
            编辑
          </el-button>
          <el-button v-perm="'sys:notice:delete'" link type="danger" @click="handleDelete(row)">删除</el-button>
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

    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑公告' : '新增公告（草稿）'" width="560px">
      <el-form :model="form" label-width="80px">
        <el-form-item label="标题"><el-input v-model="form.title" /></el-form-item>
        <el-form-item label="类型">
          <el-radio-group v-model="form.notice_type">
            <el-radio :value="1">系统通知</el-radio>
            <el-radio :value="2">平台公告</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="正文">
          <el-input v-model="form.content" type="textarea" rows="5" />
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
import { noticeApi, type NoticeItem } from '@/api/notice'

const loading = ref(false)
const list = ref<NoticeItem[]>([])
const total = ref(0)
const query = reactive<{ page: number; page_size: number; keyword: string; status?: number }>({
  page: 1,
  page_size: 10,
  keyword: '',
  status: undefined,
})

const dialogVisible = ref(false)
const editingId = ref<number | null>(null)
const form = reactive({ title: '', content: '', notice_type: 1 })

async function loadData() {
  loading.value = true
  try {
    const res = await noticeApi.list(query)
    list.value = res.data.list || []
    total.value = res.data.total || 0
  } finally {
    loading.value = false
  }
}

function openForm(row?: NoticeItem) {
  editingId.value = row ? row.id : null
  form.title = row?.title || ''
  form.content = row?.content || ''
  form.notice_type = row?.notice_type ?? 1
  dialogVisible.value = true
}

async function handleSubmit() {
  if (editingId.value) {
    await noticeApi.update(editingId.value, form)
  } else {
    await noticeApi.create(form)
  }
  ElMessage.success('保存成功')
  dialogVisible.value = false
  loadData()
}

async function handlePublish(row: NoticeItem) {
  await noticeApi.publish(row.id)
  ElMessage.success('公告已发布')
  loadData()
}

async function handleRevoke(row: NoticeItem) {
  await noticeApi.revoke(row.id)
  ElMessage.success('公告已撤回')
  loadData()
}

async function handleDelete(row: NoticeItem) {
  await ElMessageBox.confirm(`确认删除公告「${row.title}」吗？`, '提示', { type: 'warning' })
  await noticeApi.remove(row.id)
  ElMessage.success('删除成功')
  loadData()
}

onMounted(loadData)
</script>
