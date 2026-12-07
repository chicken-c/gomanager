import request from '@/utils/request'
import type { ApiResponse, PageResult, RoleBrief } from '@/types/api'

export interface RoleItem {
  id: number
  code: string
  name: string
  status: number
  sort: number
  remark: string
  created_at: string
}

export const roleApi = {
  list: (params: Record<string, any>) =>
    request.get<any, ApiResponse<PageResult<RoleItem>>>('/roles', { params }),
  listAll: () => request.get<any, ApiResponse<RoleBrief[]>>('/roles/all'),
  create: (data: Record<string, any>) =>
    request.post<any, ApiResponse<{ id: number }>>('/roles', data),
  update: (id: number, data: Record<string, any>) =>
    request.put<any, ApiResponse>(`/roles/${id}`, data),
  remove: (id: number) => request.delete<any, ApiResponse>(`/roles/${id}`),
  getMenus: (id: number) => request.get<any, ApiResponse<number[]>>(`/roles/${id}/menus`),
  assignMenus: (id: number, menu_ids: number[]) =>
    request.put<any, ApiResponse>(`/roles/${id}/menus`, { menu_ids }),
}
