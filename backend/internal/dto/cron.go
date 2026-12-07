package dto

import "time"

type CronJobQuery struct {
	PageQuery
	Keyword string `form:"keyword"`
	Status  *int8  `form:"status"`
}

type CreateCronJobReq struct {
	Name     string `json:"name" binding:"required,min=2,max=64"`
	JobKey   string `json:"job_key" binding:"required,min=2,max=64"`
	CronExpr string `json:"cron_expr" binding:"required,min=9,max=64"`
	Payload  string `json:"payload"`
	Status   *int8  `json:"status" binding:"omitempty,oneof=0 1"`
	Remark   string `json:"remark" binding:"max=255"`
}

type UpdateCronJobReq struct {
	Name     string `json:"name" binding:"required,min=2,max=64"`
	JobKey   string `json:"job_key" binding:"required,min=2,max=64"`
	CronExpr string `json:"cron_expr" binding:"required,min=9,max=64"`
	Payload  string `json:"payload"`
	Status   *int8  `json:"status" binding:"omitempty,oneof=0 1"`
	Remark   string `json:"remark" binding:"max=255"`
}

type UpdateCronStatusReq struct {
	Status int8 `json:"status" binding:"oneof=0 1"`
}

type CronJobResp struct {
	ID        uint64     `json:"id"`
	Name      string     `json:"name"`
	JobKey    string     `json:"job_key"`
	CronExpr  string     `json:"cron_expr"`
	Payload   string     `json:"payload"`
	Status    int8       `json:"status"`
	Remark    string     `json:"remark"`
	LastRunAt *time.Time `json:"last_run_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type CronHandlerInfo struct {
	Key         string `json:"key"`
	Description string `json:"description"`
}

type CronJobListResp struct {
	List              []CronJobResp     `json:"list"`
	Total             int64             `json:"total"`
	Page              int               `json:"page"`
	PageSize          int               `json:"page_size"`
	AvailableHandlers []CronHandlerInfo `json:"available_handlers"`
}

type CronJobLogResp struct {
	ID         uint64    `json:"id"`
	JobID      uint64    `json:"job_id"`
	JobName    string    `json:"job_name"`
	JobKey     string    `json:"job_key"`
	Status     int8      `json:"status"`
	Output     string    `json:"output"`
	ErrorMsg   string    `json:"error_msg"`
	DurationMs int64     `json:"duration_ms"`
	StartedAt  time.Time `json:"started_at"`
	FinishedAt time.Time `json:"finished_at"`
}
