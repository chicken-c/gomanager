package model

import "time"

// SysAuditLog 操作审计日志模型
type SysAuditLog struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	TraceID     string    `gorm:"size:64;not null;default:'';index:idx_trace_id" json:"trace_id"`
	UserID      uint64    `gorm:"not null;default:0;index:idx_user_time,priority:1" json:"user_id"`
	Username    string    `gorm:"size:64;not null;default:''" json:"username"`
	Module      string    `gorm:"size:64;not null;default:'';index:idx_module_time,priority:1" json:"module"`
	Action      string    `gorm:"size:64;not null;default:''" json:"action"`
	Method      string    `gorm:"size:16;not null;default:''" json:"method"`
	Path        string    `gorm:"size:255;not null;default:''" json:"path"`
	ClientIP    string    `gorm:"size:64;not null;default:''" json:"client_ip"`
	UserAgent   string    `gorm:"size:255;not null;default:''" json:"user_agent"`
	RequestBody string    `gorm:"type:text" json:"request_body"`
	StatusCode  int       `gorm:"not null;default:200" json:"status_code"`
	BizCode     int       `gorm:"not null;default:0" json:"biz_code"`
	LatencyMs   int64     `gorm:"not null;default:0" json:"latency_ms"`
	ErrorMsg    string    `gorm:"size:512;not null;default:''" json:"error_msg"`
	CreatedAt   time.Time `gorm:"autoCreateTime;index:idx_user_time,priority:2;index:idx_module_time,priority:2" json:"created_at"`
}

func (SysAuditLog) TableName() string { return "sys_audit_logs" }
