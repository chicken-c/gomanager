import request from '@/utils/request'
import type { ApiResponse, PageResult } from '@/types/api'

export interface CronJobItem {
  id: number
  name: string
  job_key: string
  cron_expr: string
  payload: string
  status: number
  remark: string
  last_run_at?: string
  created_at: string
}

export interface CronHandlerInfo {
  key: string
  description: string
}

export interface CronJobListResp extends PageResult<CronJobItem> {
  available_handlers: CronHandlerInfo[]
}

export interface CronJobLogItem {
  id: number
  job_id: number
  job_name: string
  job_key: string
  status: number
  output: string
  error_msg: string
  duration_ms: number
  started_at: string
  finished_at: string
}

export const cronApi = {
  list: (params: Record<string, any>) =>
    request.get<any, ApiResponse<CronJobListResp>>('/cron-jobs', { params }),
  create: (data: Record<string, any>) =>
    request.post<any, ApiResponse<{ id: number }>>('/cron-jobs', data),
  update: (id: number, data: Record<string, any>) =>
    request.put<any, ApiResponse>(`/cron-jobs/${id}`, data),
  remove: (id: number) => request.delete<any, ApiResponse>(`/cron-jobs/${id}`),
  updateStatus: (id: number, status: number) =>
    request.put<any, ApiResponse>(`/cron-jobs/${id}/status`, { status }),
  runNow: (id: number) => request.post<any, ApiResponse>(`/cron-jobs/${id}/run`),
  listLogs: (id: number, params: Record<string, any>) =>
    request.get<any, ApiResponse<PageResult<CronJobLogItem>>>(`/cron-jobs/${id}/logs`, { params }),
}
