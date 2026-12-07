package service

import (
	"context"

	"go.uber.org/zap"

	"github.com/gomanager/gomanager/internal/dto"
	"github.com/gomanager/gomanager/internal/model"
	"github.com/gomanager/gomanager/internal/repository"
	"github.com/gomanager/gomanager/pkg/errcode"
	"github.com/gomanager/gomanager/pkg/logger"
)

// AuditService 操作审计日志业务接口
type AuditService interface {
	Record(ctx context.Context, entry *model.SysAuditLog)
	List(ctx context.Context, q dto.AuditLogQuery) ([]dto.AuditLogResp, int64, error)
	GetByID(ctx context.Context, id uint64) (*dto.AuditLogResp, error)
}

type auditService struct {
	repo repository.AuditLogRepository
}

func NewAuditService(repo repository.AuditLogRepository) AuditService {
	return &auditService{repo: repo}
}

// Record 安全写入审计日志：失败仅记录结构化错误日志，绝不中断主业务请求
func (s *auditService) Record(ctx context.Context, entry *model.SysAuditLog) {
	if entry == nil || s.repo == nil {
		return
	}
	if err := s.repo.Create(ctx, entry); err != nil {
		logger.FromContext(ctx).Error("failed to persist audit log",
			zap.Error(err),
			zap.String("module", entry.Module),
			zap.String("action", entry.Action),
			zap.String("path", entry.Path),
		)
	}
}

func (s *auditService) List(ctx context.Context, q dto.AuditLogQuery) ([]dto.AuditLogResp, int64, error) {
	logs, total, err := s.repo.List(ctx, q)
	if err != nil {
		return nil, 0, errcode.ErrInternalServer.Wrap(err)
	}
	res := make([]dto.AuditLogResp, 0, len(logs))
	for i := range logs {
		res = append(res, toAuditResp(&logs[i]))
	}
	return res, total, nil
}

func (s *auditService) GetByID(ctx context.Context, id uint64) (*dto.AuditLogResp, error) {
	logEntry, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, errcode.ErrNotFound
		}
		return nil, errcode.ErrInternalServer.Wrap(err)
	}
	resp := toAuditResp(logEntry)
	return &resp, nil
}

func toAuditResp(m *model.SysAuditLog) dto.AuditLogResp {
	return dto.AuditLogResp{
		ID:          m.ID,
		TraceID:     m.TraceID,
		UserID:      m.UserID,
		Username:    m.Username,
		Module:      m.Module,
		Action:      m.Action,
		Method:      m.Method,
		Path:        m.Path,
		ClientIP:    m.ClientIP,
		UserAgent:   m.UserAgent,
		RequestBody: m.RequestBody,
		StatusCode:  m.StatusCode,
		BizCode:     m.BizCode,
		LatencyMs:   m.LatencyMs,
		ErrorMsg:    m.ErrorMsg,
		CreatedAt:   m.CreatedAt,
	}
}
