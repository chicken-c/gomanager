<template>
  <div v-loading="loading" class="dashboard-wrap">
    <el-row :gutter="16" class="mb-16">
      <el-col :xs="12" :sm="8" :lg="4" v-for="card in statCards" :key="card.label">
        <div class="stat-card">
          <div class="stat-label">{{ card.label }}</div>
          <div class="stat-value" :style="{ color: card.color }">{{ card.value }}</div>
          <div class="stat-sub">{{ card.sub }}</div>
        </div>
      </el-col>
    </el-row>

    <el-row :gutter="16" class="mb-16">
      <el-col :xs="24" :lg="15">
        <div class="page-card">
          <div class="card-title">近 7 天操作审计趋势</div>
          <div ref="trendChartRef" style="height: 300px; width: 100%" />
        </div>
      </el-col>
      <el-col :xs="24" :lg="9">
        <div class="page-card">
          <div class="card-title">近 30 天模块操作分布</div>
          <div ref="moduleChartRef" style="height: 300px; width: 100%" />
        </div>
      </el-col>
    </el-row>

    <el-row :gutter="16">
      <el-col :xs="24" :lg="10">
        <div class="page-card">
          <div class="card-title">最新系统公告</div>
          <el-table :data="overview?.latest_notices || []" size="small" stripe>
            <el-table-column prop="title" label="标题" show-overflow-tooltip />
            <el-table-column prop="publisher_name" label="发布人" width="100" />
            <el-table-column label="发布时间" width="150">
              <template #default="{ row }">{{ formatDate(row.published_at) }}</template>
            </el-table-column>
          </el-table>
        </div>
      </el-col>
      <el-col :xs="24" :lg="14">
        <div class="page-card">
          <div class="card-title">最近操作动态</div>
          <el-table :data="overview?.recent_audits || []" size="small" stripe>
            <el-table-column prop="username" label="操作人" width="100" />
            <el-table-column prop="module" label="模块" width="90" />
            <el-table-column prop="action" label="动作" width="120" />
            <el-table-column prop="path" label="路径" show-overflow-tooltip />
            <el-table-column label="状态" width="76">
              <template #default="{ row }">
                <el-tag size="small" :type="row.biz_code === 0 ? 'success' : 'danger'">
                  {{ row.biz_code === 0 ? '成功' : row.biz_code }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column label="耗时" width="76">
              <template #default="{ row }">{{ row.latency_ms }}ms</template>
            </el-table-column>
          </el-table>
        </div>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import * as echarts from 'echarts'
import { dashboardApi, type DashboardOverview } from '@/api/dashboard'

const loading = ref(false)
const overview = ref<DashboardOverview | null>(null)
const trendChartRef = ref<HTMLElement>()
const moduleChartRef = ref<HTMLElement>()

let trendChart: echarts.ECharts | null = null
let moduleChart: echarts.ECharts | null = null

const statCards = computed(() => {
  const s = overview.value?.summary
  return [
    { label: '用户总数', value: s?.total_users ?? 0, sub: `启用中 ${s?.active_users ?? 0}`, color: '#2563eb' },
    { label: '启用用户', value: s?.active_users ?? 0, sub: '正常活跃状态', color: '#059669' },
    { label: '系统角色', value: s?.total_roles ?? 0, sub: 'RBAC 角色配置', color: '#7c3aed' },
    { label: '托管文件', value: s?.total_files ?? 0, sub: 'Local / S3 存储', color: '#0284c7' },
    { label: '今日操作', value: s?.today_audit_count ?? 0, sub: '全链路审计追踪', color: '#ea580c' },
    { label: '运行中任务', value: s?.running_cron_jobs ?? 0, sub: 'Cron 动态调度', color: '#0d9488' },
  ]
})

function formatDate(v?: string) {
  return v ? v.slice(0, 19).replace('T', ' ') : '-'
}

function renderCharts() {
  if (!overview.value) return
  if (trendChartRef.value) {
    trendChart = trendChart || echarts.init(trendChartRef.value)
    trendChart.setOption({
      tooltip: { trigger: 'axis' },
      grid: { left: 40, right: 20, top: 20, bottom: 30 },
      xAxis: {
        type: 'category',
        data: overview.value.audit_trend_7d.map((i) => i.date.slice(5)),
      },
      yAxis: { type: 'value', minInterval: 1 },
      series: [
        {
          name: '操作次数',
          type: 'line',
          smooth: true,
          areaStyle: { color: 'rgba(37, 99, 235, 0.14)' },
          itemStyle: { color: '#2563eb' },
          data: overview.value.audit_trend_7d.map((i) => i.count),
        },
      ],
    })
  }

  if (moduleChartRef.value) {
    moduleChart = moduleChart || echarts.init(moduleChartRef.value)
    moduleChart.setOption({
      tooltip: { trigger: 'item' },
      legend: { bottom: 0, type: 'scroll' },
      series: [
        {
          name: '模块分布',
          type: 'pie',
          radius: ['42%', '70%'],
          center: ['50%', '44%'],
          data: overview.value.module_distribution_30d.map((m) => ({
            name: m.module,
            value: m.count,
          })),
        },
      ],
    })
  }
}

function handleResize() {
  trendChart?.resize()
  moduleChart?.resize()
}

onMounted(async () => {
  loading.value = true
  try {
    const res = await dashboardApi.overview()
    overview.value = res.data
    await nextTick()
    renderCharts()
    window.addEventListener('resize', handleResize)
  } finally {
    loading.value = false
  }
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', handleResize)
  trendChart?.dispose()
  moduleChart?.dispose()
})
</script>

<style scoped>
.mb-16 {
  margin-bottom: 16px;
}

.stat-card {
  background: #ffffff;
  border-radius: 10px;
  padding: 16px 18px;
  margin-bottom: 12px;
  box-shadow: 0 1px 3px rgba(15, 23, 42, 0.06);
}

.stat-label {
  font-size: 13px;
  color: #64748b;
}

.stat-value {
  font-size: 26px;
  font-weight: 700;
  margin: 6px 0 4px;
}

.stat-sub {
  font-size: 12px;
  color: #94a3b8;
}

.card-title {
  font-size: 15px;
  font-weight: 600;
  color: #0f172a;
  margin-bottom: 14px;
}
</style>
