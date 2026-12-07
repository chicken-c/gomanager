// Package docs 提供 GoManager OpenAPI / Swagger 2.0 静态元数据注册。
// 可通过 `make swagger` 使用 swag CLI 重新生成。
package docs

import "github.com/swaggo/swag"

const docTemplate = `{
  "swagger": "2.0",
  "info": {
    "title": "GoManager 后台管理系统 API",
    "description": "基于 Go + Gin + GORM + MySQL + Redis 构建的生产级后台管理系统接口文档（完整覆盖 P0/P1/P2 模块）。",
    "version": "1.0.0"
  },
  "basePath": "/",
  "schemes": [
    "http",
    "https"
  ],
  "consumes": [
    "application/json"
  ],
  "produces": [
    "application/json"
  ],
  "securityDefinitions": {
    "BearerAuth": {
      "type": "apiKey",
      "name": "Authorization",
      "in": "header",
      "description": "输入格式：Bearer <access_token>"
    }
  },
  "definitions": {
    "ResponseBody": {
      "type": "object",
      "properties": {
        "code": {
          "type": "integer",
          "example": 0
        },
        "message": {
          "type": "string",
          "example": "ok"
        },
        "data": {
          "type": "object"
        },
        "trace_id": {
          "type": "string",
          "example": "7b2e1f9a-5d2c-4e8a-9f11-0a2b3c4d5e6f"
        }
      }
    },
    "LoginReq": {
      "type": "object",
      "required": [
        "username",
        "password"
      ],
      "properties": {
        "username": {
          "type": "string",
          "example": "admin"
        },
        "password": {
          "type": "string",
          "example": "Admin@123"
        }
      }
    },
    "RefreshTokenReq": {
      "type": "object",
      "required": [
        "refresh_token"
      ],
      "properties": {
        "refresh_token": {
          "type": "string"
        }
      }
    },
    "ChangePasswordReq": {
      "type": "object",
      "required": [
        "old_password",
        "new_password"
      ],
      "properties": {
        "old_password": {
          "type": "string"
        },
        "new_password": {
          "type": "string"
        }
      }
    },
    "CreateUserReq": {
      "type": "object",
      "required": [
        "username",
        "password"
      ],
      "properties": {
        "username": {
          "type": "string"
        },
        "password": {
          "type": "string"
        },
        "nickname": {
          "type": "string"
        },
        "email": {
          "type": "string"
        },
        "phone": {
          "type": "string"
        },
        "status": {
          "type": "integer"
        },
        "role_ids": {
          "type": "array",
          "items": {
            "type": "integer"
          }
        }
      }
    },
    "CreateRoleReq": {
      "type": "object",
      "required": [
        "code",
        "name"
      ],
      "properties": {
        "code": {
          "type": "string"
        },
        "name": {
          "type": "string"
        },
        "status": {
          "type": "integer"
        },
        "sort": {
          "type": "integer"
        },
        "remark": {
          "type": "string"
        }
      }
    },
    "CreateMenuReq": {
      "type": "object",
      "required": [
        "title",
        "type"
      ],
      "properties": {
        "parent_id": {
          "type": "integer"
        },
        "title": {
          "type": "string"
        },
        "type": {
          "type": "integer",
          "description": "1=目录 2=菜单 3=按钮权限"
        },
        "path": {
          "type": "string"
        },
        "component": {
          "type": "string"
        },
        "perms": {
          "type": "string"
        },
        "icon": {
          "type": "string"
        },
        "sort": {
          "type": "integer"
        },
        "visible": {
          "type": "integer"
        },
        "status": {
          "type": "integer"
        }
      }
    },
    "CreateNoticeReq": {
      "type": "object",
      "required": [
        "title",
        "content",
        "notice_type"
      ],
      "properties": {
        "title": {
          "type": "string"
        },
        "content": {
          "type": "string"
        },
        "notice_type": {
          "type": "integer"
        }
      }
    },
    "CreateCronJobReq": {
      "type": "object",
      "required": [
        "name",
        "job_key",
        "cron_expr"
      ],
      "properties": {
        "name": {
          "type": "string"
        },
        "job_key": {
          "type": "string"
        },
        "cron_expr": {
          "type": "string"
        },
        "payload": {
          "type": "string"
        },
        "status": {
          "type": "integer"
        },
        "remark": {
          "type": "string"
        }
      }
    }
  },
  "paths": {
    "/healthz": {
      "get": {
        "tags": [
          "系统健康"
        ],
        "summary": "存活探针",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        }
      }
    },
    "/readyz": {
      "get": {
        "tags": [
          "系统健康"
        ],
        "summary": "就绪探针（校验 MySQL + Redis）",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        }
      }
    },
    "/api/v1/auth/login": {
      "post": {
        "tags": [
          "认证管理"
        ],
        "summary": "账密登录并签发双令牌",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "parameters": [
          {
            "name": "body",
            "in": "body",
            "required": true,
            "schema": {
              "$ref": "#/definitions/LoginReq"
            }
          }
        ]
      }
    },
    "/api/v1/auth/refresh": {
      "post": {
        "tags": [
          "认证管理"
        ],
        "summary": "刷新令牌对（旧 Refresh Token 轮换拉黑）",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "parameters": [
          {
            "name": "body",
            "in": "body",
            "required": true,
            "schema": {
              "$ref": "#/definitions/RefreshTokenReq"
            }
          }
        ]
      }
    },
    "/api/v1/auth/logout": {
      "post": {
        "tags": [
          "认证管理"
        ],
        "summary": "登出并将令牌加入黑名单",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ]
      }
    },
    "/api/v1/auth/me": {
      "get": {
        "tags": [
          "认证管理"
        ],
        "summary": "获取当前用户资料、角色与权限码",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ]
      }
    },
    "/api/v1/auth/password": {
      "put": {
        "tags": [
          "认证管理"
        ],
        "summary": "修改本人密码并吊销当前令牌",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "body",
            "in": "body",
            "required": true,
            "schema": {
              "$ref": "#/definitions/ChangePasswordReq"
            }
          }
        ]
      }
    },
    "/api/v1/menus/my": {
      "get": {
        "tags": [
          "菜单管理"
        ],
        "summary": "获取当前用户的动态菜单树与按钮权限码",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ]
      }
    },
    "/api/v1/notices/my": {
      "get": {
        "tags": [
          "通知公告"
        ],
        "summary": "获取已发布公告及当前用户已读状态",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ]
      }
    },
    "/api/v1/notices/{id}/read": {
      "post": {
        "tags": [
          "通知公告"
        ],
        "summary": "标记指定公告为已读",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer"
          }
        ]
      }
    },
    "/api/v1/dict/items/{typeCode}": {
      "get": {
        "tags": [
          "数据字典"
        ],
        "summary": "按编码获取启用字典项（Redis 缓存）",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "typeCode",
            "in": "path",
            "required": true,
            "type": "string"
          }
        ]
      }
    },
    "/api/v1/users": {
      "get": {
        "tags": [
          "用户管理"
        ],
        "summary": "分页搜索用户列表 [sys:user:list]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ]
      },
      "post": {
        "tags": [
          "用户管理"
        ],
        "summary": "新增用户 [sys:user:create]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "body",
            "in": "body",
            "required": true,
            "schema": {
              "$ref": "#/definitions/CreateUserReq"
            }
          }
        ]
      }
    },
    "/api/v1/users/{id}": {
      "get": {
        "tags": [
          "用户管理"
        ],
        "summary": "查询用户详情及角色 [sys:user:list]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer"
          }
        ]
      },
      "put": {
        "tags": [
          "用户管理"
        ],
        "summary": "编辑用户信息 [sys:user:update]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer"
          }
        ]
      },
      "delete": {
        "tags": [
          "用户管理"
        ],
        "summary": "软删除用户 [sys:user:delete]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer"
          }
        ]
      }
    },
    "/api/v1/users/{id}/status": {
      "put": {
        "tags": [
          "用户管理"
        ],
        "summary": "启用/禁用用户 [sys:user:update]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer"
          }
        ]
      }
    },
    "/api/v1/users/{id}/reset-password": {
      "put": {
        "tags": [
          "用户管理"
        ],
        "summary": "管理员重置用户密码 [sys:user:reset-pwd]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer"
          }
        ]
      }
    },
    "/api/v1/users/{id}/roles": {
      "put": {
        "tags": [
          "用户管理"
        ],
        "summary": "分配用户角色 [sys:user:assign-role]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer"
          }
        ]
      }
    },
    "/api/v1/users/export": {
      "get": {
        "tags": [
          "用户管理"
        ],
        "summary": "导出用户 Excel [sys:user:export]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ]
      }
    },
    "/api/v1/users/import-template": {
      "get": {
        "tags": [
          "用户管理"
        ],
        "summary": "下载用户导入模板 [sys:user:import]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ]
      }
    },
    "/api/v1/users/import": {
      "post": {
        "tags": [
          "用户管理"
        ],
        "summary": "批量上传 Excel 导入用户 [sys:user:import]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ]
      }
    },
    "/api/v1/roles": {
      "get": {
        "tags": [
          "角色管理"
        ],
        "summary": "分页查询角色 [sys:role:list]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ]
      },
      "post": {
        "tags": [
          "角色管理"
        ],
        "summary": "新增角色 [sys:role:create]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "body",
            "in": "body",
            "required": true,
            "schema": {
              "$ref": "#/definitions/CreateRoleReq"
            }
          }
        ]
      }
    },
    "/api/v1/roles/all": {
      "get": {
        "tags": [
          "角色管理"
        ],
        "summary": "获取全部启用角色 [sys:role:list]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ]
      }
    },
    "/api/v1/roles/{id}": {
      "put": {
        "tags": [
          "角色管理"
        ],
        "summary": "编辑角色 [sys:role:update]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer"
          }
        ]
      },
      "delete": {
        "tags": [
          "角色管理"
        ],
        "summary": "删除角色 [sys:role:delete]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer"
          }
        ]
      }
    },
    "/api/v1/roles/{id}/menus": {
      "get": {
        "tags": [
          "角色管理"
        ],
        "summary": "获取角色绑定的菜单 ID 列表 [sys:role:list]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer"
          }
        ]
      },
      "put": {
        "tags": [
          "角色管理"
        ],
        "summary": "为角色分配菜单权限 [sys:role:assign-menu]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer"
          }
        ]
      }
    },
    "/api/v1/menus/tree": {
      "get": {
        "tags": [
          "菜单管理"
        ],
        "summary": "获取完整菜单权限树 [sys:menu:list]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ]
      }
    },
    "/api/v1/menus": {
      "post": {
        "tags": [
          "菜单管理"
        ],
        "summary": "新增菜单/目录/按钮权限 [sys:menu:create]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "body",
            "in": "body",
            "required": true,
            "schema": {
              "$ref": "#/definitions/CreateMenuReq"
            }
          }
        ]
      }
    },
    "/api/v1/menus/{id}": {
      "put": {
        "tags": [
          "菜单管理"
        ],
        "summary": "编辑菜单 [sys:menu:update]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer"
          }
        ]
      },
      "delete": {
        "tags": [
          "菜单管理"
        ],
        "summary": "删除菜单 [sys:menu:delete]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer"
          }
        ]
      }
    },
    "/api/v1/audit-logs": {
      "get": {
        "tags": [
          "审计日志"
        ],
        "summary": "分页检索操作审计日志 [sys:audit:list]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ]
      }
    },
    "/api/v1/audit-logs/{id}": {
      "get": {
        "tags": [
          "审计日志"
        ],
        "summary": "查看操作审计日志详情 [sys:audit:list]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer"
          }
        ]
      }
    },
    "/api/v1/dict/types": {
      "get": {
        "tags": [
          "数据字典"
        ],
        "summary": "分页查询字典类型 [sys:dict:list]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ]
      },
      "post": {
        "tags": [
          "数据字典"
        ],
        "summary": "新增字典类型 [sys:dict:create]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ]
      }
    },
    "/api/v1/dict/types/{id}": {
      "put": {
        "tags": [
          "数据字典"
        ],
        "summary": "编辑字典类型 [sys:dict:update]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer"
          }
        ]
      },
      "delete": {
        "tags": [
          "数据字典"
        ],
        "summary": "删除字典类型 [sys:dict:delete]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer"
          }
        ]
      }
    },
    "/api/v1/dict/types/{typeId}/items": {
      "get": {
        "tags": [
          "数据字典"
        ],
        "summary": "查询指定类型下所有字典项 [sys:dict:list]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "typeId",
            "in": "path",
            "required": true,
            "type": "integer"
          }
        ]
      }
    },
    "/api/v1/dict/items": {
      "post": {
        "tags": [
          "数据字典"
        ],
        "summary": "新增字典项 [sys:dict:create]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ]
      }
    },
    "/api/v1/dict/items/{id}": {
      "put": {
        "tags": [
          "数据字典"
        ],
        "summary": "编辑字典项 [sys:dict:update]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer"
          }
        ]
      },
      "delete": {
        "tags": [
          "数据字典"
        ],
        "summary": "删除字典项 [sys:dict:delete]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer"
          }
        ]
      }
    },
    "/api/v1/files/upload": {
      "post": {
        "tags": [
          "文件管理"
        ],
        "summary": "上传文件（multipart/form-data）[sys:file:upload]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ]
      }
    },
    "/api/v1/files": {
      "get": {
        "tags": [
          "文件管理"
        ],
        "summary": "分页查询文件列表 [sys:file:list]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ]
      }
    },
    "/api/v1/files/{id}": {
      "delete": {
        "tags": [
          "文件管理"
        ],
        "summary": "删除文件及存储对象 [sys:file:delete]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer"
          }
        ]
      }
    },
    "/api/v1/notices": {
      "get": {
        "tags": [
          "通知公告"
        ],
        "summary": "分页管理公告 [sys:notice:list]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ]
      },
      "post": {
        "tags": [
          "通知公告"
        ],
        "summary": "新增公告（草稿）[sys:notice:create]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "body",
            "in": "body",
            "required": true,
            "schema": {
              "$ref": "#/definitions/CreateNoticeReq"
            }
          }
        ]
      }
    },
    "/api/v1/notices/{id}": {
      "put": {
        "tags": [
          "通知公告"
        ],
        "summary": "编辑公告 [sys:notice:update]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer"
          }
        ]
      },
      "delete": {
        "tags": [
          "通知公告"
        ],
        "summary": "删除公告 [sys:notice:delete]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer"
          }
        ]
      }
    },
    "/api/v1/notices/{id}/publish": {
      "put": {
        "tags": [
          "通知公告"
        ],
        "summary": "发布公告 [sys:notice:publish]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer"
          }
        ]
      }
    },
    "/api/v1/notices/{id}/revoke": {
      "put": {
        "tags": [
          "通知公告"
        ],
        "summary": "撤回公告 [sys:notice:publish]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer"
          }
        ]
      }
    },
    "/api/v1/cron-jobs": {
      "get": {
        "tags": [
          "定时任务"
        ],
        "summary": "分页查询定时任务及可用处理器 [sys:job:list]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ]
      },
      "post": {
        "tags": [
          "定时任务"
        ],
        "summary": "新增定时任务 [sys:job:create]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "body",
            "in": "body",
            "required": true,
            "schema": {
              "$ref": "#/definitions/CreateCronJobReq"
            }
          }
        ]
      }
    },
    "/api/v1/cron-jobs/{id}": {
      "put": {
        "tags": [
          "定时任务"
        ],
        "summary": "编辑定时任务（热更新调度器）[sys:job:update]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer"
          }
        ]
      },
      "delete": {
        "tags": [
          "定时任务"
        ],
        "summary": "删除定时任务 [sys:job:delete]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer"
          }
        ]
      }
    },
    "/api/v1/cron-jobs/{id}/status": {
      "put": {
        "tags": [
          "定时任务"
        ],
        "summary": "启用/暂停定时任务 [sys:job:update]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer"
          }
        ]
      }
    },
    "/api/v1/cron-jobs/{id}/run": {
      "post": {
        "tags": [
          "定时任务"
        ],
        "summary": "手动立即执行一次 [sys:job:run]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer"
          }
        ]
      }
    },
    "/api/v1/cron-jobs/{id}/logs": {
      "get": {
        "tags": [
          "定时任务"
        ],
        "summary": "分页查询任务执行日志 [sys:job:list]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ],
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "type": "integer"
          }
        ]
      }
    },
    "/api/v1/dashboard/overview": {
      "get": {
        "tags": [
          "数据看板"
        ],
        "summary": "获取统计看板全量聚合数据 [sys:dashboard:view]",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {
              "$ref": "#/definitions/ResponseBody"
            }
          }
        },
        "security": [
          {
            "BearerAuth": []
          }
        ]
      }
    }
  }
}`

// SwaggerInfo 保存导出给 gin-swagger 的文档元信息
var SwaggerInfo = &swag.Spec{
	Version:          "1.0.0",
	Host:             "",
	BasePath:         "/",
	Schemes:          []string{"http", "https"},
	Title:            "GoManager 后台管理系统 API",
	Description:      "基于 Go + Gin + GORM + MySQL + Redis 构建的生产级后台管理系统接口文档。",
	InfoInstanceName: "swagger",
	SwaggerTemplate:  docTemplate,
}

func init() {
	swag.Register(SwaggerInfo.InstanceName(), SwaggerInfo)
}
