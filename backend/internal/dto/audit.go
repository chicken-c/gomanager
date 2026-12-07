package dto

import "time"

type AuditLogQuery struct {
	PageQuery
	Username  string `form:"username"`
	Module    string `form:"module"`
	TraceID   string `form:"trace_id"`
	Status    *int8  `form:"status"` // 1=成功(biz_code=0) 0=失败(biz_code!=0)
	StartTime string `form:"start_time"`
	EndTime   string `form:"end_time"`
}

type AuditLogResp struct {
	ID          uint64    `json:"id"`
	TraceID     string    `json:"trace_id"`
	UserID      uint64    `json:"user_id"`
	Username    string    `json:"username"`
	Module      string    `json:"module"`
	Action      string    `json:"action"`
	Method      string    `json:"method"`
	Path        string    `json:"path"`
	ClientIP    string    `json:"client_ip"`
	UserAgent   string    `json:"user_agent"`
	RequestBody string    `json:"request_body"`
	StatusCode  int       `json:"status_code"`
	BizCode     int       `json:"biz_code"`
	LatencyMs   int64     `json:"latency_ms"`
	ErrorMsg    string    `json:"error_msg"`
	CreatedAt   time.Time `json:"created_at"`
}
