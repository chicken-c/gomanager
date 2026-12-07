package dto

import "time"

type UserQuery struct {
	PageQuery
	Keyword   string `form:"keyword"`
	Status    *int8  `form:"status"`
	RoleID    uint64 `form:"role_id"`
	StartTime string `form:"start_time"`
	EndTime   string `form:"end_time"`
}

type CreateUserReq struct {
	Username string   `json:"username" binding:"required,min=3,max=32"`
	Password string   `json:"password" binding:"required,min=6,max=64"`
	Nickname string   `json:"nickname" binding:"max=64"`
	Email    string   `json:"email" binding:"omitempty,email,max=128"`
	Phone    string   `json:"phone" binding:"omitempty,min=7,max=20"`
	Avatar   string   `json:"avatar" binding:"omitempty,max=255"`
	Status   *int8    `json:"status" binding:"omitempty,oneof=0 1"`
	RoleIDs  []uint64 `json:"role_ids"`
}

type UpdateUserReq struct {
	Nickname string   `json:"nickname" binding:"max=64"`
	Email    string   `json:"email" binding:"omitempty,email,max=128"`
	Phone    string   `json:"phone" binding:"omitempty,min=7,max=20"`
	Avatar   string   `json:"avatar" binding:"omitempty,max=255"`
	Status   *int8    `json:"status" binding:"omitempty,oneof=0 1"`
	RoleIDs  []uint64 `json:"role_ids"`
}

type UpdateUserStatusReq struct {
	Status int8 `json:"status" binding:"oneof=0 1"`
}

type ResetPasswordReq struct {
	NewPassword string `json:"new_password" binding:"required,min=6,max=64"`
}

type AssignRolesReq struct {
	RoleIDs []uint64 `json:"role_ids"`
}

type UserResp struct {
	ID          uint64      `json:"id"`
	Username    string      `json:"username"`
	Nickname    string      `json:"nickname"`
	Email       string      `json:"email"`
	Phone       string      `json:"phone"`
	Avatar      string      `json:"avatar"`
	Status      int8        `json:"status"`
	LastLoginAt *time.Time  `json:"last_login_at"`
	LastLoginIP string      `json:"last_login_ip"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
	Roles       []RoleBrief `json:"roles"`
}

type ImportErrorRow struct {
	Row      int    `json:"row"`
	Username string `json:"username"`
	Reason   string `json:"reason"`
}

type UserImportResp struct {
	TotalCount   int              `json:"total_count"`
	SuccessCount int              `json:"success_count"`
	FailedCount  int              `json:"failed_count"`
	Errors       []ImportErrorRow `json:"errors"`
}
