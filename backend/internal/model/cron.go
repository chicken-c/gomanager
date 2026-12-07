package model

import "time"

// SysCronJob 定时任务配置模型
type SysCronJob struct {
	BaseModel
	Name      string     `gorm:"size:64;uniqueIndex:uk_name;not null" json:"name"`
	JobKey    string     `gorm:"size:64;not null" json:"job_key"`
	CronExpr  string     `gorm:"size:64;not null" json:"cron_expr"`
	Payload   string     `gorm:"type:text" json:"payload"`
	Status    int8       `gorm:"not null;default:0;index:idx_cron_jobs_status" json:"status"`
	Remark    string     `gorm:"size:255;not null;default:''" json:"remark"`
	LastRunAt *time.Time `json:"last_run_at"`
}

func (SysCronJob) TableName() string { return "sys_cron_jobs" }

// SysCronJobLog 定时任务执行日志模型
type SysCronJobLog struct {
	ID         uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	JobID      uint64    `gorm:"not null;index:idx_job_started,priority:1" json:"job_id"`
	JobName    string    `gorm:"size:64;not null;default:''" json:"job_name"`
	JobKey     string    `gorm:"size:64;not null;default:''" json:"job_key"`
	Status     int8      `gorm:"not null;default:1" json:"status"`
	Output     string    `gorm:"type:text" json:"output"`
	ErrorMsg   string    `gorm:"type:text" json:"error_msg"`
	DurationMs int64     `gorm:"not null;default:0" json:"duration_ms"`
	StartedAt  time.Time `gorm:"not null;index:idx_job_started,priority:2" json:"started_at"`
	FinishedAt time.Time `gorm:"not null" json:"finished_at"`
}

func (SysCronJobLog) TableName() string { return "sys_cron_job_logs" }
