import request from '@/utils/request'
import type { ApiResponse, PageResult } from '@/types/api'

export interface AuditLogItem {
  id: number
  trace_id: string
  user_id: number
  username: string
  module: string
  action: string
  method: string
  path: string
  client_ip: string
  user_agent: string
  request_body: string
  status_code: number
  biz_code: number
  latency_ms: number
  error_msg: string
  created_at: string
}

export const auditApi = {
  list: (params: Record<string, any>) =>
    request.get<any, ApiResponse<PageResult<AuditLogItem>>>('/audit-logs', { params }),
  getById: (id: number) => request.get<any, ApiResponse<AuditLogItem>>(`/audit-logs/${id}`),
}
