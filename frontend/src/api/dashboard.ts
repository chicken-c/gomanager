import request from '@/utils/request'
import type { ApiResponse } from '@/types/api'

export interface DashboardOverview {
  summary: {
    total_users: number
    active_users: number
    total_roles: number
    total_files: number
    today_audit_count: number
    running_cron_jobs: number
  }
  audit_trend_7d: Array<{ date: string; count: number }>
  module_distribution_30d: Array<{ module: string; count: number }>
  latest_notices: Array<{
    id: number
    title: string
    notice_type: number
    publisher_name: string
    published_at?: string
  }>
  recent_audits: Array<{
    id: number
    trace_id: string
    username: string
    module: string
    action: string
    method: string
    path: string
    biz_code: number
    latency_ms: number
    created_at: string
  }>
}

export const dashboardApi = {
  overview: () => request.get<any, ApiResponse<DashboardOverview>>('/dashboard/overview'),
}
