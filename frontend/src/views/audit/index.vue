<template>
  <div class="page-card">
    <div class="toolbar">
      <div class="toolbar-left">
        <el-input v-model="query.username" placeholder="操作人用户名" clearable style="width: 150px" />
        <el-input v-model="query.module" placeholder="业务模块（如 user/auth）" clearable style="width: 170px" />
        <el-input v-model="query.trace_id" placeholder="Trace ID 精确查询" clearable style="width: 240px" />
        <el-select v-model="query.status" placeholder="执行结果" clearable style="width: 110px">
          <el-option label="成功" :value="1" />
          <el-option label="失败" :value="0" />
        </el-select>
        <el-button type="primary" @click="handleSearch">查询</el-button>
        <el-button @click="handleReset">重置</el-button>
      </div>
    </div>

    <el-table v-loading="loading" :data="list" border stripe>
      <el-table-column prop="id" label="ID" width="70" />
      <el-table-column prop="trace_id" label="Trace ID" width="150" show-overflow-tooltip />
      <el-table-column prop="username" label="操作人" width="105" />
      <el-table-column prop="module" label="模块" width="90" />
      <el-table-column prop="action" label="动作" width="125" />
      <el-table-column prop="method" label="方法" width="76" />
      <el-table-column prop="path" label="路径" min-width="170" show-overflow-tooltip />
      <el-table-column label="业务码" width="84">
        <template #default="{ row }">
          <el-tag size="small" :type="row.biz_code === 0 ? 'success' : 'danger'">{{ row.biz_code }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="耗时" width="78">
        <template #default="{ row }">{{ row.latency_ms }}ms</template>
      </el-table-column>
      <el-table-column label="时间" width="165">
        <template #default="{ row }">{{ row.created_at.slice(0, 19).replace('T', ' ') }}</template>
      </el-table-column>
      <el-table-column label="详情" width="76" fixed="right">
        <template #default="{ row }">
          <el-button link type="primary" @click="openDetail(row)">查看</el-button>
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

    <el-dialog v-model="detailVisible" title="审计日志详情（敏感字段已脱敏）" width="640px">
      <el-descriptions v-if="currentLog" :column="2" border size="small">
        <el-descriptions-item label="Trace ID" :span="2">{{ currentLog.trace_id }}</el-descriptions-item>
        <el-descriptions-item label="操作人">{{ currentLog.username }} (ID: {{ currentLog.user_id }})</el-descriptions-item>
        <el-descriptions-item label="客户端 IP">{{ currentLog.client_ip }}</el-descriptions-item>
        <el-descriptions-item label="模块 / 动作">{{ currentLog.module }} / {{ currentLog.action }}</el-descriptions-item>
        <el-descriptions-item label="HTTP / 业务码">{{ currentLog.status_code }} / {{ currentLog.biz_code }}</el-descriptions-item>
        <el-descriptions-item label="请求路径" :span="2">{{ currentLog.method }} {{ currentLog.path }}</el-descriptions-item>
        <el-descriptions-item label="错误信息" :span="2">{{ currentLog.error_msg || '-' }}</el-descriptions-item>
        <el-descriptions-item label="脱敏请求体" :span="2">
          <pre class="json-box">{{ formatJSON(currentLog.request_body) }}</pre>
        </el-descriptions-item>
      </el-descriptions>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { auditApi, type AuditLogItem } from '@/api/audit'

const loading = ref(false)
const list = ref<AuditLogItem[]>([])
const total = ref(0)
const query = reactive<{
  page: number
  page_size: number
  username: string
  module: string
  trace_id: string
  status?: number
}>({
  page: 1,
  page_size: 10,
  username: '',
  module: '',
  trace_id: '',
  status: undefined,
})

const detailVisible = ref(false)
const currentLog = ref<AuditLogItem | null>(null)

async function loadData() {
  loading.value = true
  try {
    const res = await auditApi.list(query)
    list.value = res.data.list || []
    total.value = res.data.total || 0
  } finally {
    loading.value = false
  }
}

function handleSearch() {
  query.page = 1
  loadData()
}

function handleReset() {
  query.username = ''
  query.module = ''
  query.trace_id = ''
  query.status = undefined
  handleSearch()
}

function openDetail(row: AuditLogItem) {
  currentLog.value = row
  detailVisible.value = true
}

function formatJSON(raw: string) {
  if (!raw) return '(empty)'
  try {
    return JSON.stringify(JSON.parse(raw), null, 2)
  } catch {
    return raw
  }
}

onMounted(loadData)
</script>

<style scoped>
.json-box {
  margin: 0;
  padding: 10px;
  background: #0f172a;
  color: #e2e8f0;
  border-radius: 6px;
  font-size: 12px;
  max-height: 260px;
  overflow: auto;
  white-space: pre-wrap;
  word-break: break-all;
}
</style>
