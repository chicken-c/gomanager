package service

import (
	"context"
	"strings"
	"time"

	"github.com/gomanager/gomanager/internal/dto"
	"github.com/gomanager/gomanager/internal/model"
	"github.com/gomanager/gomanager/internal/repository"
	"github.com/gomanager/gomanager/pkg/errcode"
)

// NoticeService 通知公告业务接口
type NoticeService interface {
	List(ctx context.Context, q dto.NoticeQuery) ([]dto.NoticeResp, int64, error)
	ListMy(ctx context.Context, userID uint64, q dto.PageQuery) (*dto.MyNoticesListResp, error)
	Create(ctx context.Context, req dto.CreateNoticeReq) (uint64, error)
	Update(ctx context.Context, id uint64, req dto.UpdateNoticeReq) error
	Publish(ctx context.Context, id uint64, publisherID uint64, publisherName string) error
	Revoke(ctx context.Context, id uint64) error
	Delete(ctx context.Context, id uint64) error
	MarkRead(ctx context.Context, noticeID, userID uint64) error
}

type noticeService struct {
	repo repository.NoticeRepository
}

func NewNoticeService(repo repository.NoticeRepository) NoticeService {
	return &noticeService{repo: repo}
}

func (s *noticeService) List(ctx context.Context, q dto.NoticeQuery) ([]dto.NoticeResp, int64, error) {
	list, total, err := s.repo.List(ctx, q)
	if err != nil {
		return nil, 0, errcode.ErrInternalServer.Wrap(err)
	}
	ids := make([]uint64, 0, len(list))
	for _, n := range list {
		ids = append(ids, n.ID)
	}
	readCounts, err := s.repo.CountReadsByNoticeIDs(ctx, ids)
	if err != nil {
		return nil, 0, errcode.ErrInternalServer.Wrap(err)
	}

	res := make([]dto.NoticeResp, 0, len(list))
	for _, n := range list {
		res = append(res, dto.NoticeResp{
			ID:            n.ID,
			Title:         n.Title,
			Content:       n.Content,
			NoticeType:    n.NoticeType,
			Status:        n.Status,
			PublisherID:   n.PublisherID,
			PublisherName: n.PublisherName,
			PublishedAt:   n.PublishedAt,
			ReadCount:     readCounts[n.ID],
			CreatedAt:     n.CreatedAt,
			UpdatedAt:     n.UpdatedAt,
		})
	}
	return res, total, nil
}

func (s *noticeService) ListMy(ctx context.Context, userID uint64, q dto.PageQuery) (*dto.MyNoticesListResp, error) {
	q.Normalize()
	list, total, err := s.repo.ListPublished(ctx, q)
	if err != nil {
		return nil, errcode.ErrInternalServer.Wrap(err)
	}
	ids := make([]uint64, 0, len(list))
	for _, n := range list {
		ids = append(ids, n.ID)
	}
	readSet, err := s.repo.GetReadNoticeIDSet(ctx, userID, ids)
	if err != nil {
		return nil, errcode.ErrInternalServer.Wrap(err)
	}
	unreadCount, err := s.repo.CountUnreadForUser(ctx, userID)
	if err != nil {
		return nil, errcode.ErrInternalServer.Wrap(err)
	}

	res := make([]dto.MyNoticeResp, 0, len(list))
	for _, n := range list {
		res = append(res, dto.MyNoticeResp{
			ID:            n.ID,
			Title:         n.Title,
			Content:       n.Content,
			NoticeType:    n.NoticeType,
			PublisherName: n.PublisherName,
			PublishedAt:   n.PublishedAt,
			IsRead:        readSet[n.ID],
		})
	}
	return &dto.MyNoticesListResp{
		List:        res,
		Total:       total,
		UnreadCount: unreadCount,
		Page:        q.Page,
		PageSize:    q.PageSize,
	}, nil
}

func (s *noticeService) Create(ctx context.Context, req dto.CreateNoticeReq) (uint64, error) {
	n := &model.SysNotice{
		Title:      strings.TrimSpace(req.Title),
		Content:    strings.TrimSpace(req.Content),
		NoticeType: req.NoticeType,
		Status:     model.NoticeStatusDraft,
	}
	if err := s.repo.Create(ctx, n); err != nil {
		return 0, errcode.ErrInternalServer.Wrap(err)
	}
	return n.ID, nil
}

func (s *noticeService) Update(ctx context.Context, id uint64, req dto.UpdateNoticeReq) error {
	n, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			return errcode.ErrNotFound
		}
		return errcode.ErrInternalServer.Wrap(err)
	}
	if n.Status == model.NoticeStatusPublished {
		return errcode.ErrInvalidNoticeStatus.WithMessage("已发布公告不可直接编辑，请先撤回")
	}

	n.Title = strings.TrimSpace(req.Title)
	n.Content = strings.TrimSpace(req.Content)
	n.NoticeType = req.NoticeType
	if err := s.repo.Update(ctx, n); err != nil {
		return errcode.ErrInternalServer.Wrap(err)
	}
	return nil
}

func (s *noticeService) Publish(ctx context.Context, id uint64, publisherID uint64, publisherName string) error {
	n, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			return errcode.ErrNotFound
		}
		return errcode.ErrInternalServer.Wrap(err)
	}
	if n.Status == model.NoticeStatusPublished {
		return errcode.ErrInvalidNoticeStatus.WithMessage("公告已处于发布状态")
	}
	now := time.Now()
	if err := s.repo.UpdateStatus(ctx, id, model.NoticeStatusPublished, publisherID, publisherName, &now); err != nil {
		return errcode.ErrInternalServer.Wrap(err)
	}
	return nil
}

func (s *noticeService) Revoke(ctx context.Context, id uint64) error {
	n, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			return errcode.ErrNotFound
		}
		return errcode.ErrInternalServer.Wrap(err)
	}
	if n.Status != model.NoticeStatusPublished {
		return errcode.ErrInvalidNoticeStatus.WithMessage("仅已发布的公告可以执行撤回")
	}
	if err := s.repo.UpdateStatus(ctx, id, model.NoticeStatusRevoked, 0, "", nil); err != nil {
		return errcode.ErrInternalServer.Wrap(err)
	}
	return nil
}

func (s *noticeService) Delete(ctx context.Context, id uint64) error {
	if _, err := s.repo.GetByID(ctx, id); err != nil {
		if repository.IsNotFound(err) {
			return errcode.ErrNotFound
		}
		return errcode.ErrInternalServer.Wrap(err)
	}
	if err := s.repo.SoftDelete(ctx, id); err != nil {
		return errcode.ErrInternalServer.Wrap(err)
	}
	return nil
}

func (s *noticeService) MarkRead(ctx context.Context, noticeID, userID uint64) error {
	n, err := s.repo.GetByID(ctx, noticeID)
	if err != nil {
		if repository.IsNotFound(err) {
			return errcode.ErrNotFound
		}
		return errcode.ErrInternalServer.Wrap(err)
	}
	if n.Status != model.NoticeStatusPublished {
		return errcode.ErrInvalidNoticeStatus.WithMessage("仅可标记已发布公告为已读")
	}
	if err := s.repo.MarkRead(ctx, noticeID, userID); err != nil {
		return errcode.ErrInternalServer.Wrap(err)
	}
	return nil
}
