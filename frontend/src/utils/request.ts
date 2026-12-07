import axios, { AxiosError, InternalAxiosRequestConfig } from 'axios'
import { ElMessage } from 'element-plus'
import type { ApiResponse } from '@/types/api'

const ACCESS_TOKEN_KEY = 'gm_access_token'
const REFRESH_TOKEN_KEY = 'gm_refresh_token'

export const tokenStorage = {
  getAccess: () => localStorage.getItem(ACCESS_TOKEN_KEY) || '',
  getRefresh: () => localStorage.getItem(REFRESH_TOKEN_KEY) || '',
  setTokens: (access: string, refresh: string) => {
    localStorage.setItem(ACCESS_TOKEN_KEY, access)
    localStorage.setItem(REFRESH_TOKEN_KEY, refresh)
  },
  clear: () => {
    localStorage.removeItem(ACCESS_TOKEN_KEY)
    localStorage.removeItem(REFRESH_TOKEN_KEY)
  },
}

interface RetryableConfig extends InternalAxiosRequestConfig {
  _retry?: boolean
  silentError?: boolean
}

const service = axios.create({
  baseURL: '/api/v1',
  timeout: 20000,
})

let isRefreshing = false
let pendingQueue: Array<{
  resolve: (token: string) => void
  reject: (err: unknown) => void
}> = []

function flushQueue(err: unknown, newToken = '') {
  pendingQueue.forEach((p) => {
    if (err) {
      p.reject(err)
    } else {
      p.resolve(newToken)
    }
  })
  pendingQueue = []
}

function redirectToLogin() {
  tokenStorage.clear()
  if (window.location.pathname !== '/login') {
    window.location.href = '/login'
  }
}

service.interceptors.request.use((config) => {
  const token = tokenStorage.getAccess()
  if (token) {
    config.headers = config.headers || {}
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

service.interceptors.response.use(
  (response) => {
    if (response.config.responseType === 'blob') {
      return response
    }
    const body = response.data as ApiResponse
    if (body && typeof body.code === 'number' && body.code !== 0) {
      const traceHint = body.trace_id ? ` (Trace: ${body.trace_id.slice(0, 8)})` : ''
      ElMessage.error(`${body.message || '请求失败'}${traceHint}`)
      return Promise.reject(body)
    }
    return response.data
  },
  async (error: AxiosError<ApiResponse>) => {
    const originalReq = error.config as RetryableConfig | undefined
    const status = error.response?.status
    const body = error.response?.data

    // 处理 Access Token 过期（401 / 业务码 20002）：使用并发锁静默刷新令牌并重放请求队列
    const isAuthExpired =
      status === 401 &&
      (!body || body.code === 20002) &&
      originalReq &&
      !originalReq._retry &&
      !originalReq.url?.includes('/auth/login') &&
      !originalReq.url?.includes('/auth/refresh')

    if (isAuthExpired) {
      const refreshToken = tokenStorage.getRefresh()
      if (!refreshToken) {
        redirectToLogin()
        return Promise.reject(error)
      }

      if (isRefreshing) {
        return new Promise((resolve, reject) => {
          pendingQueue.push({
            resolve: (newToken: string) => {
              originalReq.headers.Authorization = `Bearer ${newToken}`
              resolve(service(originalReq))
            },
            reject,
          })
        })
      }

      originalReq._retry = true
      isRefreshing = true
      try {
        const res = await axios.post<ApiResponse<{ access_token: string; refresh_token: string }>>(
          '/api/v1/auth/refresh',
          { refresh_token: refreshToken },
        )
        const { access_token, refresh_token } = res.data.data
        tokenStorage.setTokens(access_token, refresh_token)
        flushQueue(null, access_token)
        originalReq.headers.Authorization = `Bearer ${access_token}`
        return service(originalReq)
      } catch (refreshErr) {
        flushQueue(refreshErr)
        ElMessage.warning('登录状态已失效，请重新登录')
        redirectToLogin()
        return Promise.reject(refreshErr)
      } finally {
        isRefreshing = false
      }
    }

    const msg = body?.message || error.message || '网络请求异常'
    const traceId = body?.trace_id || (error.response?.headers?.['x-trace-id'] as string)
    const traceHint = traceId ? ` [Trace: ${traceId.slice(0, 8)}]` : ''
    if (!originalReq?.silentError) {
      ElMessage.error(`${msg}${traceHint}`)
    }
    return Promise.reject(body || error)
  },
)

export default service
