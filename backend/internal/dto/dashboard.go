package dto

import "time"

type DashboardSummary struct {
	TotalUsers      int64 `json:"total_users"`
	ActiveUsers     int64 `json:"active_users"`
	TotalRoles      int64 `json:"total_roles"`
	TotalFiles      int64 `json:"total_files"`
	TodayAuditCount int64 `json:"today_audit_count"`
	RunningCronJobs int64 `json:"running_cron_jobs"`
}

type DailyCountItem struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

type ModuleCountItem struct {
	Module string `json:"module"`
	Count  int64  `json:"count"`
}

type DashboardNoticeItem struct {
	ID            uint64     `json:"id"`
	Title         string     `json:"title"`
	NoticeType    int8       `json:"notice_type"`
	PublisherName string     `json:"publisher_name"`
	PublishedAt   *time.Time `json:"published_at"`
}

type DashboardAuditItem struct {
	ID         uint64    `json:"id"`
	TraceID    string    `json:"trace_id"`
	Username   string    `json:"username"`
	Module     string    `json:"module"`
	Action     string    `json:"action"`
	Method     string    `json:"method"`
	Path       string    `json:"path"`
	BizCode    int       `json:"biz_code"`
	LatencyMs  int64     `json:"latency_ms"`
	CreatedAt  time.Time `json:"created_at"`
}

type DashboardOverviewResp struct {
	Summary               DashboardSummary      `json:"summary"`
	AuditTrend7D          []DailyCountItem      `json:"audit_trend_7d"`
	ModuleDistribution30D []ModuleCountItem     `json:"module_distribution_30d"`
	LatestNotices         []DashboardNoticeItem `json:"latest_notices"`
	RecentAudits          []DashboardAuditItem  `json:"recent_audits"`
}
