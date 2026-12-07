import request from '@/utils/request'
import type { ApiResponse, PageResult, RoleBrief } from '@/types/api'

export interface UserItem {
  id: number
  username: string
  nickname: string
  email: string
  phone: string
  avatar: string
  status: number
  last_login_at?: string
  last_login_ip?: string
  created_at: string
  roles: RoleBrief[]
}

export interface UserImportResult {
  total_count: number
  success_count: number
  failed_count: number
  errors: Array<{ row: number; username: string; reason: string }>
}

export const userApi = {
  list: (params: Record<string, any>) =>
    request.get<any, ApiResponse<PageResult<UserItem>>>('/users', { params }),
  create: (data: Record<string, any>) =>
    request.post<any, ApiResponse<{ id: number }>>('/users', data),
  update: (id: number, data: Record<string, any>) =>
    request.put<any, ApiResponse>(`/users/${id}`, data),
  remove: (id: number) => request.delete<any, ApiResponse>(`/users/${id}`),
  updateStatus: (id: number, status: number) =>
    request.put<any, ApiResponse>(`/users/${id}/status`, { status }),
  resetPassword: (id: number, new_password: string) =>
    request.put<any, ApiResponse>(`/users/${id}/reset-password`, { new_password }),
  assignRoles: (id: number, role_ids: number[]) =>
    request.put<any, ApiResponse>(`/users/${id}/roles`, { role_ids }),
  exportExcel: (params: Record<string, any>) =>
    request.get('/users/export', { params, responseType: 'blob' }),
  downloadTemplate: () =>
    request.get('/users/import-template', { responseType: 'blob' }),
  importExcel: (file: File) => {
    const fd = new FormData()
    fd.append('file', file)
    return request.post<any, ApiResponse<UserImportResult>>('/users/import', fd, {
      headers: { 'Content-Type': 'multipart/form-data' },
    })
  },
}
