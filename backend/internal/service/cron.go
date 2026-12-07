package service

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/gomanager/gomanager/internal/dto"
	"github.com/gomanager/gomanager/internal/model"
	"github.com/gomanager/gomanager/internal/repository"
	"github.com/gomanager/gomanager/pkg/errcode"
)

// CronScheduler 定时任务调度引擎最小抽象接口
type CronScheduler interface {
	ValidateExpr(expr string) error
	HasHandler(key string) bool
	AvailableHandlers() []dto.CronHandlerInfo
	SyncJob(job *model.SysCronJob) error
	RemoveJob(jobID uint64)
	TriggerNow(job *model.SysCronJob)
}

// CronService 定时任务管理业务接口
type CronService interface {
	List(ctx context.Context, q dto.CronJobQuery) (*dto.CronJobListResp, error)
	Create(ctx context.Context, req dto.CreateCronJobReq) (uint64, error)
	Update(ctx context.Context, id uint64, req dto.UpdateCronJobReq) error
	UpdateStatus(ctx context.Context, id uint64, status int8) error
	Delete(ctx context.Context, id uint64) error
	RunNow(ctx context.Context, id uint64) error
	ListLogs(ctx context.Context, jobID uint64, q dto.PageQuery) ([]dto.CronJobLogResp, int64, error)
}

type cronService struct {
	repo repository.CronJobRepository
	sch  CronScheduler
}

func NewCronService(repo repository.CronJobRepository, sch CronScheduler) CronService {
	return &cronService{repo: repo, sch: sch}
}

func (s *cronService) List(ctx context.Context, q dto.CronJobQuery) (*dto.CronJobListResp, error) {
	q.Normalize()
	jobs, total, err := s.repo.List(ctx, q)
	if err != nil {
		return nil, errcode.ErrInternalServer.Wrap(err)
	}
	list := make([]dto.CronJobResp, 0, len(jobs))
	for _, j := range jobs {
		list = append(list, dto.CronJobResp{
			ID:        j.ID,
			Name:      j.Name,
			JobKey:    j.JobKey,
			CronExpr:  j.CronExpr,
			Payload:   j.Payload,
			Status:    j.Status,
			Remark:    j.Remark,
			LastRunAt: j.LastRunAt,
			CreatedAt: j.CreatedAt,
			UpdatedAt: j.UpdatedAt,
		})
	}
	var handlers []dto.CronHandlerInfo
	if s.sch != nil {
		handlers = s.sch.AvailableHandlers()
	}
	return &dto.CronJobListResp{
		List:              list,
		Total:             total,
		Page:              q.Page,
		PageSize:          q.PageSize,
		AvailableHandlers: handlers,
	}, nil
}

func (s *cronService) Create(ctx context.Context, req dto.CreateCronJobReq) (uint64, error) {
	if err := s.validateJobSpec(req.JobKey, req.CronExpr, req.Payload); err != nil {
		return 0, err
	}

	name := strings.TrimSpace(req.Name)
	exists, err := s.repo.ExistsByName(ctx, name, 0)
	if err != nil {
		return 0, errcode.ErrInternalServer.Wrap(err)
	}
	if exists {
		return 0, errcode.ErrConflict.WithMessage("任务名称已存在")
	}

	status := int8(0)
	if req.Status != nil {
		status = *req.Status
	}
	payload := strings.TrimSpace(req.Payload)
	if payload == "" {
		payload = "{}"
	}

	job := &model.SysCronJob{
		Name:     name,
		JobKey:   strings.TrimSpace(req.JobKey),
		CronExpr: strings.TrimSpace(req.CronExpr),
		Payload:  payload,
		Status:   status,
		Remark:   strings.TrimSpace(req.Remark),
	}
	if err := s.repo.Create(ctx, job); err != nil {
		return 0, errcode.ErrInternalServer.Wrap(err)
	}
	if s.sch != nil {
		_ = s.sch.SyncJob(job)
	}
	return job.ID, nil
}

func (s *cronService) Update(ctx context.Context, id uint64, req dto.UpdateCronJobReq) error {
	job, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			return errcode.ErrNotFound
		}
		return errcode.ErrInternalServer.Wrap(err)
	}
	if err := s.validateJobSpec(req.JobKey, req.CronExpr, req.Payload); err != nil {
		return err
	}

	name := strings.TrimSpace(req.Name)
	exists, err := s.repo.ExistsByName(ctx, name, id)
	if err != nil {
		return errcode.ErrInternalServer.Wrap(err)
	}
	if exists {
		return errcode.ErrConflict.WithMessage("任务名称已存在")
	}

	payload := strings.TrimSpace(req.Payload)
	if payload == "" {
		payload = "{}"
	}

	job.Name = name
	job.JobKey = strings.TrimSpace(req.JobKey)
	job.CronExpr = strings.TrimSpace(req.CronExpr)
	job.Payload = payload
	job.Remark = strings.TrimSpace(req.Remark)
	if req.Status != nil {
		job.Status = *req.Status
	}

	if err := s.repo.Update(ctx, job); err != nil {
		return errcode.ErrInternalServer.Wrap(err)
	}
	if s.sch != nil {
		_ = s.sch.SyncJob(job)
	}
	return nil
}

func (s *cronService) UpdateStatus(ctx context.Context, id uint64, status int8) error {
	job, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			return errcode.ErrNotFound
		}
		return errcode.ErrInternalServer.Wrap(err)
	}
	if err := s.repo.UpdateStatus(ctx, id, status); err != nil {
		return errcode.ErrInternalServer.Wrap(err)
	}
	job.Status = status
	if s.sch != nil {
		_ = s.sch.SyncJob(job)
	}
	return nil
}

func (s *cronService) Delete(ctx context.Context, id uint64) error {
	if _, err := s.repo.GetByID(ctx, id); err != nil {
		if repository.IsNotFound(err) {
			return errcode.ErrNotFound
		}
		return errcode.ErrInternalServer.Wrap(err)
	}
	if s.sch != nil {
		s.sch.RemoveJob(id)
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		return errcode.ErrInternalServer.Wrap(err)
	}
	return nil
}

func (s *cronService) RunNow(ctx context.Context, id uint64) error {
	job, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			return errcode.ErrNotFound
		}
		return errcode.ErrInternalServer.Wrap(err)
	}
	if s.sch == nil || !s.sch.HasHandler(job.JobKey) {
		return errcode.ErrUnknownJobHandler
	}
	s.sch.TriggerNow(job)
	return nil
}

func (s *cronService) ListLogs(ctx context.Context, jobID uint64, q dto.PageQuery) ([]dto.CronJobLogResp, int64, error) {
	if _, err := s.repo.GetByID(ctx, jobID); err != nil {
		if repository.IsNotFound(err) {
			return nil, 0, errcode.ErrNotFound
		}
		return nil, 0, errcode.ErrInternalServer.Wrap(err)
	}
	logs, total, err := s.repo.ListLogs(ctx, jobID, q)
	if err != nil {
		return nil, 0, errcode.ErrInternalServer.Wrap(err)
	}
	res := make([]dto.CronJobLogResp, 0, len(logs))
	for _, l := range logs {
		res = append(res, dto.CronJobLogResp{
			ID:         l.ID,
			JobID:      l.JobID,
			JobName:    l.JobName,
			JobKey:     l.JobKey,
			Status:     l.Status,
			Output:     l.Output,
			ErrorMsg:   l.ErrorMsg,
			DurationMs: l.DurationMs,
			StartedAt:  l.StartedAt,
			FinishedAt: l.FinishedAt,
		})
	}
	return res, total, nil
}

func (s *cronService) validateJobSpec(jobKey, cronExpr, payload string) error {
	jobKey = strings.TrimSpace(jobKey)
	cronExpr = strings.TrimSpace(cronExpr)

	if s.sch != nil {
		if !s.sch.HasHandler(jobKey) {
			return errcode.ErrUnknownJobHandler.WithMessage("未知的定时任务处理器: " + jobKey)
		}
		if err := s.sch.ValidateExpr(cronExpr); err != nil {
			return errcode.ErrInvalidCronExpr.WithMessage("Cron 表达式无效（仅支持标准 5 位表达式）: " + err.Error())
		}
	}

	if trimmed := strings.TrimSpace(payload); trimmed != "" {
		if !json.Valid([]byte(trimmed)) {
			return errcode.ErrInvalidParam.WithMessage("payload 必须是合法 JSON 字符串")
		}
	}
	return nil
}
