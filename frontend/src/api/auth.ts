import request from '@/utils/request'
import type { ApiResponse, CurrentUser } from '@/types/api'

export interface LoginResp {
  access_token: string
  refresh_token: string
  expires_at: string
  expires_in: number
  user: CurrentUser
}

export const authApi = {
  login: (data: { username: string; password: string }) =>
    request.post<any, ApiResponse<LoginResp>>('/auth/login', data),
  logout: (refresh_token?: string) =>
    request.post<any, ApiResponse>('/auth/logout', { refresh_token }),
  me: () => request.get<any, ApiResponse<CurrentUser>>('/auth/me'),
  changePassword: (data: { old_password: string; new_password: string }) =>
    request.put<any, ApiResponse>('/auth/password', data),
}
