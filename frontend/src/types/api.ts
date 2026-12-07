export interface ApiResponse<T = any> {
  code: number
  message: string
  data: T
  trace_id: string
}

export interface PageResult<T> {
  list: T[]
  total: number
  page: number
  page_size: number
}

export interface RoleBrief {
  id: number
  code: string
  name: string
}

export interface CurrentUser {
  id: number
  username: string
  nickname: string
  email: string
  phone: string
  avatar: string
  status: number
  last_login_at?: string
  last_login_ip?: string
  roles: RoleBrief[]
  permissions: string[]
}

export interface MenuNode {
  id: number
  parent_id: number
  title: string
  type: number
  path: string
  component: string
  perms: string
  icon: string
  sort: number
  visible: number
  status: number
  created_at?: string
  children?: MenuNode[]
}

export interface DictItem {
  id: number
  type_id: number
  type_code: string
  label: string
  value: string
  tag_type: '' | 'primary' | 'success' | 'info' | 'warning' | 'danger'
  sort: number
  status: number
  remark: string
}
