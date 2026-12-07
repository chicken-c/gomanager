package service

import (
	"context"
	"time"

	"github.com/gomanager/gomanager/internal/dto"
	"github.com/gomanager/gomanager/internal/repository"
	"github.com/gomanager/gomanager/pkg/errcode"
)

// DashboardService 数据统计看板业务接口
type DashboardService interface {
	Overview(ctx context.Context) (*dto.DashboardOverviewResp, error)
}

type dashboardService struct {
	repo repository.DashboardRepository
}

func NewDashboardService(repo repository.DashboardRepository) DashboardService {
	return &dashboardService{repo: repo}
}

func (s *dashboardService) Overview(ctx context.Context) (*dto.DashboardOverviewResp, error) {
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	sevenDaysStart := todayStart.AddDate(0, 0, -6)
	thirtyDaysStart := todayStart.AddDate(0, 0, -29)

	summary, err := s.repo.GetSummary(ctx, todayStart)
	if err != nil {
		return nil, errcode.ErrInternalServer.Wrap(err)
	}

	auditTimes, err := s.repo.ListAuditTimesSince(ctx, sevenDaysStart)
	if err != nil {
		return nil, errcode.ErrInternalServer.Wrap(err)
	}
	dayCounter := make(map[string]int64, 7)
	for _, t := range auditTimes {
		key := t.In(now.Location()).Format("2006-01-02")
		dayCounter[key]++
	}
	trend := make([]dto.DailyCountItem, 0, 7)
	for i := 0; i < 7; i++ {
		d := sevenDaysStart.AddDate(0, 0, i).Format("2006-01-02")
		trend = append(trend, dto.DailyCountItem{
			Date:  d,
			Count: dayCounter[d],
		})
	}

	moduleDist, err := s.repo.CountAuditByModuleSince(ctx, thirtyDaysStart)
	if err != nil {
		return nil, errcode.ErrInternalServer.Wrap(err)
	}
	if moduleDist == nil {
		moduleDist = []dto.ModuleCountItem{}
	}

	notices, err := s.repo.LatestPublishedNotices(ctx, 5)
	if err != nil {
		return nil, errcode.ErrInternalServer.Wrap(err)
	}
	latestNotices := make([]dto.DashboardNoticeItem, 0, len(notices))
	for _, n := range notices {
		latestNotices = append(latestNotices, dto.DashboardNoticeItem{
			ID:            n.ID,
			Title:         n.Title,
			NoticeType:    n.NoticeType,
			PublisherName: n.PublisherName,
			PublishedAt:   n.PublishedAt,
		})
	}

	audits, err := s.repo.RecentAuditLogs(ctx, 10)
	if err != nil {
		return nil, errcode.ErrInternalServer.Wrap(err)
	}
	recentAudits := make([]dto.DashboardAuditItem, 0, len(audits))
	for _, a := range audits {
		recentAudits = append(recentAudits, dto.DashboardAuditItem{
			ID:        a.ID,
			TraceID:   a.TraceID,
			Username:  a.Username,
			Module:    a.Module,
			Action:    a.Action,
			Method:    a.Method,
			Path:      a.Path,
			BizCode:   a.BizCode,
			LatencyMs: a.LatencyMs,
			CreatedAt: a.CreatedAt,
		})
	}

	return &dto.DashboardOverviewResp{
		Summary:               summary,
		AuditTrend7D:          trend,
		ModuleDistribution30D: moduleDist,
		LatestNotices:         latestNotices,
		RecentAudits:          recentAudits,
	}, nil
}
