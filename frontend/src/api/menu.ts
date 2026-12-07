import request from '@/utils/request'
import type { ApiResponse, MenuNode } from '@/types/api'

export const menuApi = {
  my: () =>
    request.get<any, ApiResponse<{ menus: MenuNode[]; permissions: string[] }>>('/menus/my'),
  tree: (params?: Record<string, any>) =>
    request.get<any, ApiResponse<MenuNode[]>>('/menus/tree', { params }),
  create: (data: Record<string, any>) =>
    request.post<any, ApiResponse<{ id: number }>>('/menus', data),
  update: (id: number, data: Record<string, any>) =>
    request.put<any, ApiResponse>(`/menus/${id}`, data),
  remove: (id: number) => request.delete<any, ApiResponse>(`/menus/${id}`),
}
