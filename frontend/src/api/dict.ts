import request from '@/utils/request'
import type { ApiResponse, DictItem, PageResult } from '@/types/api'

export interface DictType {
  id: number
  code: string
  name: string
  status: number
  remark: string
  created_at: string
}

export const dictApi = {
  listTypes: (params: Record<string, any>) =>
    request.get<any, ApiResponse<PageResult<DictType>>>('/dict/types', { params }),
  createType: (data: Record<string, any>) =>
    request.post<any, ApiResponse<{ id: number }>>('/dict/types', data),
  updateType: (id: number, data: Record<string, any>) =>
    request.put<any, ApiResponse>(`/dict/types/${id}`, data),
  removeType: (id: number) => request.delete<any, ApiResponse>(`/dict/types/${id}`),

  listItemsByTypeId: (typeId: number) =>
    request.get<any, ApiResponse<DictItem[]>>(`/dict/types/${typeId}/items`),
  listItemsByCode: (typeCode: string) =>
    request.get<any, ApiResponse<DictItem[]>>(`/dict/items/${typeCode}`),
  createItem: (data: Record<string, any>) =>
    request.post<any, ApiResponse<{ id: number }>>('/dict/items', data),
  updateItem: (id: number, data: Record<string, any>) =>
    request.put<any, ApiResponse>(`/dict/items/${id}`, data),
  removeItem: (id: number) => request.delete<any, ApiResponse>(`/dict/items/${id}`),
}
