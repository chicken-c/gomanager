<template>
  <div class="page-card">
    <div class="toolbar">
      <div class="toolbar-left">
        <el-input v-model="query.keyword" placeholder="搜索文件名或上传人" clearable style="width: 220px" @keyup.enter="loadData" />
        <el-button type="primary" @click="loadData">查询</el-button>
      </div>
      <div class="toolbar-right">
        <el-upload
          v-perm="'sys:file:upload'"
          :show-file-list="false"
          :before-upload="handleUpload"
        >
          <el-button type="primary">上传文件（≤10MB）</el-button>
        </el-upload>
      </div>
    </div>

    <el-table v-loading="loading" :data="list" border stripe>
      <el-table-column prop="id" label="ID" width="70" />
      <el-table-column label="预览" width="90">
        <template #default="{ row }">
          <el-image
            v-if="row.mime_type.startsWith('image/')"
            :src="row.url"
            :preview-src-list="[row.url]"
            style="width: 48px; height: 48px; border-radius: 6px"
            fit="cover"
            preview-teleported
          />
          <el-tag v-else size="small" type="info">文件</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="orig_name" label="原始文件名" min-width="180" show-overflow-tooltip />
      <el-table-column prop="storage_type" label="存储引擎" width="95" />
      <el-table-column label="大小" width="100">
        <template #default="{ row }">{{ formatSize(row.size) }}</template>
      </el-table-column>
      <el-table-column prop="uploader_name" label="上传人" width="110" />
      <el-table-column label="上传时间" width="165">
        <template #default="{ row }">{{ row.created_at.slice(0, 19).replace('T', ' ') }}</template>
      </el-table-column>
      <el-table-column label="操作" width="170" fixed="right">
        <template #default="{ row }">
          <el-button link type="primary" @click="copyUrl(row.url)">复制链接</el-button>
          <a :href="row.url" target="_blank" style="margin: 0 8px; color: #2563eb; text-decoration: none; font-size: 13px">
            下载
          </a>
          <el-button v-perm="'sys:file:delete'" link type="danger" @click="handleDelete(row)">删除</el-button>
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
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { fileApi, type FileItem } from '@/api/file'

const loading = ref(false)
const list = ref<FileItem[]>([])
const total = ref(0)
const query = reactive({ page: 1, page_size: 10, keyword: '' })

async function loadData() {
  loading.value = true
  try {
    const res = await fileApi.list(query)
    list.value = res.data.list || []
    total.value = res.data.total || 0
  } finally {
    loading.value = false
  }
}

async function handleUpload(rawFile: File) {
  await fileApi.upload(rawFile)
  ElMessage.success('上传成功')
  loadData()
  return false
}

async function handleDelete(row: FileItem) {
  await ElMessageBox.confirm(`确认删除文件「${row.orig_name}」及其底层存储对象吗？`, '提示', { type: 'warning' })
  await fileApi.remove(row.id)
  ElMessage.success('删除成功')
  loadData()
}

async function copyUrl(url: string) {
  const full = url.startsWith('http') ? url : `${window.location.origin}${url}`
  await navigator.clipboard.writeText(full)
  ElMessage.success('链接已复制到剪贴板')
}

function formatSize(bytes: number) {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(2)} MB`
}

onMounted(loadData)
</script>
