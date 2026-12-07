package scheduler

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/gomanager/gomanager/internal/dto"
	"github.com/gomanager/gomanager/internal/model"
	"github.com/gomanager/gomanager/internal/repository"
	"github.com/gomanager/gomanager/pkg/cache"
	"github.com/gomanager/gomanager/pkg/logger"
)

// JobFunc 定时任务处理器函数签名
type JobFunc func(ctx context.Context, payload string) (string, error)

type registeredHandler struct {
	key         string
	description string
	fn          JobFunc
}

// Scheduler 动态定时任务调度引擎（标准 5 位 Cron + SkipIfStillRunning + Panic 恢复）
type Scheduler struct {
	cron      *cron.Cron
	parser    cron.Parser
	jobRepo   repository.CronJobRepository
	mu        sync.RWMutex
	entries   map[uint64]cron.EntryID
	handlers  map[string]registeredHandler
	runningWg sync.WaitGroup
}

// New 创建调度器并注册内置安全白名单处理器
func New(
	jobRepo repository.CronJobRepository,
	auditRepo repository.AuditLogRepository,
	dashRepo repository.DashboardRepository,
	db *gorm.DB,
	c cache.Cache,
) *Scheduler {
	parser := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
	s := &Scheduler{
		cron:     cron.New(cron.WithParser(parser)),
		parser:   parser,
		jobRepo:  jobRepo,
		entries:  make(map[uint64]cron.EntryID),
		handlers: make(map[string]registeredHandler),
	}

	// 1. 清理历史审计日志
	s.Register("clean_audit_logs", "按 retention_days（默认 30 天）清理过期审计日志", func(ctx context.Context, payload string) (string, error) {
		cfg := struct {
			RetentionDays int `json:"retention_days"`
		}{RetentionDays: 30}
		if payload != "" {
			_ = json.Unmarshal([]byte(payload), &cfg)
		}
		if cfg.RetentionDays <= 0 {
			cfg.RetentionDays = 30
		}
		before := time.Now().AddDate(0, 0, -cfg.RetentionDays)
		if auditRepo == nil {
			return fmt.Sprintf("auditRepo 未配置，跳过清理（cutoff=%s）", before.Format(time.RFC3339)), nil
		}
		deleted, err := auditRepo.DeleteBefore(ctx, before)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("清理 %d 天前的审计日志完成，共删除 %d 条记录", cfg.RetentionDays, deleted), nil
	})

	// 2. 数据库与缓存健康探测
	s.Register("health_check_ping", "探测数据库与 Redis 连通性延迟并输出健康报告", func(ctx context.Context, _ string) (string, error) {
		dbStatus := "skipped"
		if db != nil {
			start := time.Now()
			sqlDB, err := db.DB()
			if err != nil {
				return "", fmt.Errorf("db handle error: %w", err)
			}
			if err := sqlDB.PingContext(ctx); err != nil {
				return "", fmt.Errorf("db ping failed: %w", err)
			}
			dbStatus = fmt.Sprintf("ok(%dms)", time.Since(start).Milliseconds())
		}

		cacheStatus := "skipped"
		if c != nil {
			start := time.Now()
			if err := c.Ping(ctx); err != nil {
				return "", fmt.Errorf("cache ping failed: %w", err)
			}
			cacheStatus = fmt.Sprintf("ok(%dms)", time.Since(start).Milliseconds())
		}
		return fmt.Sprintf("健康巡检通过: db=%s, cache=%s", dbStatus, cacheStatus), nil
	})

	// 3. 每日运营指标快照
	s.Register("daily_stats_snapshot", "汇总当前用户、角色及当日操作量并输出指标快照", func(ctx context.Context, _ string) (string, error) {
		if dashRepo == nil {
			return "dashboardRepo 未配置，跳过统计", nil
		}
		now := time.Now()
		todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		summary, err := dashRepo.GetSummary(ctx, todayStart)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("指标快照(%s): total_users=%d, active_users=%d, roles=%d, files=%d, today_audits=%d, running_jobs=%d",
			now.Format("2006-01-02 15:04:05"),
			summary.TotalUsers, summary.ActiveUsers, summary.TotalRoles,
			summary.TotalFiles, summary.TodayAuditCount, summary.RunningCronJobs), nil
	})

	return s
}

func (s *Scheduler) Register(key, description string, fn JobFunc) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.handlers[key] = registeredHandler{key: key, description: description, fn: fn}
}

func (s *Scheduler) ValidateExpr(expr string) error {
	_, err := s.parser.Parse(expr)
	return err
}

func (s *Scheduler) HasHandler(key string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.handlers[key]
	return ok
}

func (s *Scheduler) AvailableHandlers() []dto.CronHandlerInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]dto.CronHandlerInfo, 0, len(s.handlers))
	for _, h := range s.handlers {
		list = append(list, dto.CronHandlerInfo{Key: h.key, Description: h.description})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Key < list[j].Key })
	return list
}

// Start 从数据库加载全部启用任务并启动定时调度循环
func (s *Scheduler) Start(ctx context.Context) error {
	if s.jobRepo != nil {
		jobs, err := s.jobRepo.ListEnabled(ctx)
		if err != nil {
			return err
		}
		for i := range jobs {
			if err := s.SyncJob(&jobs[i]); err != nil {
				logger.L().Warn("register cron job failed on startup",
					zap.Uint64("job_id", jobs[i].ID),
					zap.String("job_name", jobs[i].Name),
					zap.Error(err),
				)
			}
		}
	}
	s.cron.Start()
	return nil
}

// Stop 平滑停止调度器并等待所有正在执行的手动/定时任务结束
func (s *Scheduler) Stop() {
	stopCtx := s.cron.Stop()
	<-stopCtx.Done()
	s.runningWg.Wait()
}

// SyncJob 同步单条任务到内存调度器（启用则注册/重建，暂停则移除）
func (s *Scheduler) SyncJob(job *model.SysCronJob) error {
	if job == nil {
		return nil
	}
	s.RemoveJob(job.ID)
	if job.Status != 1 {
		return nil
	}
	if !s.HasHandler(job.JobKey) {
		return fmt.Errorf("unknown job handler: %s", job.JobKey)
	}

	jobSnapshot := *job
	wrapped := cron.NewChain(cron.SkipIfStillRunning(cron.DiscardLogger)).Then(cron.FuncJob(func() {
		s.execute(context.Background(), &jobSnapshot)
	}))

	entryID, err := s.cron.AddJob(job.CronExpr, wrapped)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.entries[job.ID] = entryID
	s.mu.Unlock()
	return nil
}

// RemoveJob 从调度器移除指定任务
func (s *Scheduler) RemoveJob(jobID uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if entryID, ok := s.entries[jobID]; ok {
		s.cron.Remove(entryID)
		delete(s.entries, jobID)
	}
}

// TriggerNow 异步立即触发一次任务执行，结果写入 sys_cron_job_logs
func (s *Scheduler) TriggerNow(job *model.SysCronJob) {
	if job == nil {
		return
	}
	snapshot := *job
	s.runningWg.Add(1)
	go func() {
		defer s.runningWg.Done()
		s.execute(context.Background(), &snapshot)
	}()
}

// ExecuteSync 同步执行一次任务（方便单元测试直接验证执行结果与 Panic 恢复）
func (s *Scheduler) ExecuteSync(ctx context.Context, job *model.SysCronJob) *model.SysCronJobLog {
	return s.execute(ctx, job)
}

func (s *Scheduler) execute(ctx context.Context, job *model.SysCronJob) *model.SysCronJobLog {
	started := time.Now()
	status := int8(1)
	var output, errMsg string

	s.mu.RLock()
	h, ok := s.handlers[job.JobKey]
	s.mu.RUnlock()

	if !ok {
		status = 0
		errMsg = "unknown job handler: " + job.JobKey
	} else {
		func() {
			defer func() {
				if rec := recover(); rec != nil {
					status = 0
					errMsg = fmt.Sprintf("job panic recovered: %v", rec)
					logger.L().Error("cron job panic recovered",
						zap.Uint64("job_id", job.ID),
						zap.String("job_key", job.JobKey),
						zap.Any("panic", rec),
					)
				}
			}()
			runCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
			defer cancel()
			out, err := h.fn(runCtx, job.Payload)
			output = out
			if err != nil {
				status = 0
				errMsg = err.Error()
			}
		}()
	}

	finished := time.Now()
	logEntry := &model.SysCronJobLog{
		JobID:      job.ID,
		JobName:    job.Name,
		JobKey:     job.JobKey,
		Status:     status,
		Output:     output,
		ErrorMsg:   errMsg,
		DurationMs: finished.Sub(started).Milliseconds(),
		StartedAt:  started,
		FinishedAt: finished,
	}

	if s.jobRepo != nil {
		_ = s.jobRepo.CreateLog(context.Background(), logEntry)
		_ = s.jobRepo.UpdateLastRunAt(context.Background(), job.ID, started)
	}
	return logEntry
}
