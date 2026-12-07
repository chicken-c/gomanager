import request from '@/utils/request'
import type { ApiResponse, PageResult } from '@/types/api'

export interface NoticeItem {
  id: number
  title: string
  content: string
  notice_type: number
  status: number
  publisher_id: number
  publisher_name: string
  published_at?: string
  read_count: number
  created_at: string
}

export interface MyNoticeItem {
  id: number
  title: string
  content: string
  notice_type: number
  publisher_name: string
  published_at?: string
  is_read: boolean
}

export interface MyNoticesResp extends PageResult<MyNoticeItem> {
  unread_count: number
}

export const noticeApi = {
  list: (params: Record<string, any>) =>
    request.get<any, ApiResponse<PageResult<NoticeItem>>>('/notices', { params }),
  listMy: (params?: Record<string, any>) =>
    request.get<any, ApiResponse<MyNoticesResp>>('/notices/my', { params }),
  create: (data: Record<string, any>) =>
    request.post<any, ApiResponse<{ id: number }>>('/notices', data),
  update: (id: number, data: Record<string, any>) =>
    request.put<any, ApiResponse>(`/notices/${id}`, data),
  publish: (id: number) => request.put<any, ApiResponse>(`/notices/${id}/publish`),
  revoke: (id: number) => request.put<any, ApiResponse>(`/notices/${id}/revoke`),
  remove: (id: number) => request.delete<any, ApiResponse>(`/notices/${id}`),
  markRead: (id: number) => request.post<any, ApiResponse>(`/notices/${id}/read`),
}
