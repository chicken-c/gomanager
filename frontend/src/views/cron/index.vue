<template>
  <div class="page-card">
    <div class="toolbar">
      <div class="toolbar-left">
        <el-input v-model="query.keyword" placeholder="搜索任务名/处理器" clearable style="width: 220px" @keyup.enter="loadData" />
        <el-button type="primary" @click="loadData">查询</el-button>
      </div>
      <div class="toolbar-right">
        <el-button v-perm="'sys:job:create'" type="primary" @click="openForm()">新增任务</el-button>
      </div>
    </div>

    <el-table v-loading="loading" :data="list" border stripe>
      <el-table-column prop="id" label="ID" width="66" />
      <el-table-column prop="name" label="任务名称" min-width="150" />
      <el-table-column prop="job_key" label="处理器 Key" width="175" />
      <el-table-column prop="cron_expr" label="5 位 Cron 表达式" width="140" />
      <el-table-column label="运行状态" width="95">
        <template #default="{ row }">
          <el-switch
            :model-value="row.status === 1"
            :disabled="!authStore.hasPerm('sys:job:update')"
            @change="(v: string | number | boolean) => handleToggleStatus(row, Boolean(v))"
          />
        </template>
      </el-table-column>
      <el-table-column label="上次执行" width="165">
        <template #default="{ row }">{{ row.last_run_at ? row.last_run_at.slice(0, 19).replace('T', ' ') : '-' }}</template>
      </el-table-column>
      <el-table-column prop="remark" label="备注" show-overflow-tooltip />
      <el-table-column label="操作" width="240" fixed="right">
        <template #default="{ row }">
          <el-button v-perm="'sys:job:run'" link type="success" @click="handleRunNow(row)">立即执行</el-button>
          <el-button link type="primary" @click="openLogDrawer(row)">执行日志</el-button>
          <el-button v-perm="'sys:job:update'" link type="primary" @click="openForm(row)">编辑</el-button>
          <el-button v-perm="'sys:job:delete'" link type="danger" @click="handleDelete(row)">删除</el-button>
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

    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑定时任务' : '新增定时任务'" width="520px">
      <el-form :model="form" label-width="105px">
        <el-form-item label="任务名称"><el-input v-model="form.name" /></el-form-item>
        <el-form-item label="内置处理器">
          <el-select v-model="form.job_key" style="width: 100%">
            <el-option
              v-for="h in availableHandlers"
              :key="h.key"
              :label="`${h.key} — ${h.description}`"
              :value="h.key"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="Cron 表达式">
          <el-input v-model="form.cron_expr" placeholder="标准 5 位：分 时 日 月 周，如 */5 * * * *" />
        </el-form-item>
        <el-form-item label="Payload JSON">
          <el-input v-model="form.payload" type="textarea" rows="3" placeholder='如 {"retention_days": 30}' />
        </el-form-item>
        <el-form-item label="状态">
          <el-radio-group v-model="form.status">
            <el-radio :value="1">启用</el-radio>
            <el-radio :value="0">暂停</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="备注"><el-input v-model="form.remark" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit">保存</el-button>
      </template>
    </el-dialog>

    <el-drawer v-model="logDrawerVisible" :title="`执行日志：${logJobName}`" size="680px">
      <div style="margin-bottom: 12px; text-align: right">
        <el-button size="small" @click="loadJobLogs">刷新日志</el-button>
      </div>
      <el-table v-loading="logLoading" :data="logList" border size="small">
        <el-table-column label="状态" width="70">
          <template #default="{ row }">
            <el-tag size="small" :type="row.status === 1 ? 'success' : 'danger'">
              {{ row.status === 1 ? '成功' : '失败' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="耗时" width="76">
          <template #default="{ row }">{{ row.duration_ms }}ms</template>
        </el-table-column>
        <el-table-column label="开始时间" width="155">
          <template #default="{ row }">{{ row.started_at.slice(0, 19).replace('T', ' ') }}</template>
        </el-table-column>
        <el-table-column label="输出 / 错误信息" min-width="260">
          <template #default="{ row }">{{ row.output || row.error_msg || '-' }}</template>
        </el-table-column>
      </el-table>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { cronApi, type CronHandlerInfo, type CronJobItem, type CronJobLogItem } from '@/api/cron'
import { useAuthStore } from '@/stores/auth'

const authStore = useAuthStore()
const loading = ref(false)
const list = ref<CronJobItem[]>([])
const total = ref(0)
const availableHandlers = ref<CronHandlerInfo[]>([])
const query = reactive({ page: 1, page_size: 10, keyword: '' })

const dialogVisible = ref(false)
const editingId = ref<number | null>(null)
const form = reactive({
  name: '',
  job_key: 'health_check_ping',
  cron_expr: '*/5 * * * *',
  payload: '{}',
  status: 0,
  remark: '',
})

const logDrawerVisible = ref(false)
const logLoading = ref(false)
const logJobId = ref(0)
const logJobName = ref('')
const logList = ref<CronJobLogItem[]>([])

async function loadData() {
  loading.value = true
  try {
    const res = await cronApi.list(query)
    list.value = res.data.list || []
    total.value = res.data.total || 0
    availableHandlers.value = res.data.available_handlers || []
  } finally {
    loading.value = false
  }
}

function openForm(row?: CronJobItem) {
  editingId.value = row ? row.id : null
  form.name = row?.name || ''
  form.job_key = row?.job_key || availableHandlers.value[0]?.key || 'health_check_ping'
  form.cron_expr = row?.cron_expr || '*/5 * * * *'
  form.payload = row?.payload || '{}'
  form.status = row?.status ?? 0
  form.remark = row?.remark || ''
  dialogVisible.value = true
}

async function handleSubmit() {
  if (editingId.value) {
    await cronApi.update(editingId.value, form)
  } else {
    await cronApi.create(form)
  }
  ElMessage.success('保存成功')
  dialogVisible.value = false
  loadData()
}

async function handleToggleStatus(row: CronJobItem, enabled: boolean) {
  await cronApi.updateStatus(row.id, enabled ? 1 : 0)
  ElMessage.success(enabled ? '任务已启用' : '任务已暂停')
  loadData()
}

async function handleRunNow(row: CronJobItem) {
  await cronApi.runNow(row.id)
  ElMessage.success('已触发异步执行，请稍后查看执行日志')
}

async function handleDelete(row: CronJobItem) {
  await ElMessageBox.confirm(`确认删除定时任务「${row.name}」吗？`, '提示', { type: 'warning' })
  await cronApi.remove(row.id)
  ElMessage.success('删除成功')
  loadData()
}

async function openLogDrawer(row: CronJobItem) {
  logJobId.value = row.id
  logJobName.value = row.name
  logDrawerVisible.value = true
  await loadJobLogs()
}

async function loadJobLogs() {
  logLoading.value = true
  try {
    const res = await cronApi.listLogs(logJobId.value, { page: 1, page_size: 30 })
    logList.value = res.data.list || []
  } finally {
    logLoading.value = false
  }
}

onMounted(loadData)
</script>
