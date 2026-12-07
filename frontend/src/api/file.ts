import request from '@/utils/request'
import type { ApiResponse, PageResult } from '@/types/api'

export interface FileItem {
  id: number
  orig_name: string
  storage_key: string
  storage_type: string
  mime_type: string
  size: number
  url: string
  uploader_id: number
  uploader_name: string
  created_at: string
}

export const fileApi = {
  list: (params: Record<string, any>) =>
    request.get<any, ApiResponse<PageResult<FileItem>>>('/files', { params }),
  upload: (file: File) => {
    const fd = new FormData()
    fd.append('file', file)
    return request.post<any, ApiResponse<FileItem>>('/files/upload', fd, {
      headers: { 'Content-Type': 'multipart/form-data' },
    })
  },
  remove: (id: number) => request.delete<any, ApiResponse>(`/files/${id}`),
}
