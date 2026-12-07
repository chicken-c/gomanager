package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/gomanager/gomanager/internal/dto"
	"github.com/gomanager/gomanager/internal/model"
	"github.com/gomanager/gomanager/internal/repository"
	"github.com/gomanager/gomanager/pkg/cache"
	"github.com/gomanager/gomanager/pkg/errcode"
)

const dictCacheTTL = 30 * time.Minute

// DictService 数据字典业务接口（含 Cache-Aside 缓存一致性）
type DictService interface {
	ListTypes(ctx context.Context, q dto.DictTypeQuery) ([]dto.DictTypeResp, int64, error)
	CreateType(ctx context.Context, req dto.CreateDictTypeReq) (uint64, error)
	UpdateType(ctx context.Context, id uint64, req dto.UpdateDictTypeReq) error
	DeleteType(ctx context.Context, id uint64) error

	ListItemsByTypeID(ctx context.Context, typeID uint64) ([]dto.DictItemResp, error)
	ListEnabledByCode(ctx context.Context, typeCode string) ([]dto.DictItemResp, error)
	CreateItem(ctx context.Context, req dto.CreateDictItemReq) (uint64, error)
	UpdateItem(ctx context.Context, id uint64, req dto.UpdateDictItemReq) error
	DeleteItem(ctx context.Context, id uint64) error
}

type dictService struct {
	repo  repository.DictRepository
	cache cache.Cache
}

func NewDictService(repo repository.DictRepository, c cache.Cache) DictService {
	return &dictService{repo: repo, cache: c}
}

func (s *dictService) ListTypes(ctx context.Context, q dto.DictTypeQuery) ([]dto.DictTypeResp, int64, error) {
	list, total, err := s.repo.ListTypes(ctx, q)
	if err != nil {
		return nil, 0, errcode.ErrInternalServer.Wrap(err)
	}
	res := make([]dto.DictTypeResp, 0, len(list))
	for _, t := range list {
		res = append(res, dto.DictTypeResp{
			ID:        t.ID,
			Code:      t.Code,
			Name:      t.Name,
			Status:    t.Status,
			Remark:    t.Remark,
			CreatedAt: t.CreatedAt,
			UpdatedAt: t.UpdatedAt,
		})
	}
	return res, total, nil
}

func (s *dictService) CreateType(ctx context.Context, req dto.CreateDictTypeReq) (uint64, error) {
	code := strings.TrimSpace(req.Code)
	exists, err := s.repo.ExistsTypeCode(ctx, code, 0)
	if err != nil {
		return 0, errcode.ErrInternalServer.Wrap(err)
	}
	if exists {
		return 0, errcode.ErrDictDuplicate
	}
	status := int8(1)
	if req.Status != nil {
		status = *req.Status
	}
	t := &model.SysDictType{
		Code:   code,
		Name:   strings.TrimSpace(req.Name),
		Status: status,
		Remark: strings.TrimSpace(req.Remark),
	}
	if err := s.repo.CreateType(ctx, t); err != nil {
		return 0, errcode.ErrInternalServer.Wrap(err)
	}
	s.evictDictCache(ctx, code)
	return t.ID, nil
}

func (s *dictService) UpdateType(ctx context.Context, id uint64, req dto.UpdateDictTypeReq) error {
	t, err := s.repo.GetTypeByID(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			return errcode.ErrNotFound
		}
		return errcode.ErrInternalServer.Wrap(err)
	}

	oldCode := t.Code
	newCode := strings.TrimSpace(req.Code)
	exists, err := s.repo.ExistsTypeCode(ctx, newCode, id)
	if err != nil {
		return errcode.ErrInternalServer.Wrap(err)
	}
	if exists {
		return errcode.ErrDictDuplicate
	}

	t.Code = newCode
	t.Name = strings.TrimSpace(req.Name)
	t.Remark = strings.TrimSpace(req.Remark)
	if req.Status != nil {
		t.Status = *req.Status
	}

	if err := s.repo.UpdateType(ctx, t, oldCode); err != nil {
		return errcode.ErrInternalServer.Wrap(err)
	}
	s.evictDictCache(ctx, oldCode, newCode)
	return nil
}

func (s *dictService) DeleteType(ctx context.Context, id uint64) error {
	t, err := s.repo.GetTypeByID(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			return errcode.ErrNotFound
		}
		return errcode.ErrInternalServer.Wrap(err)
	}

	cnt, err := s.repo.CountItemsByTypeID(ctx, id)
	if err != nil {
		return errcode.ErrInternalServer.Wrap(err)
	}
	if cnt > 0 {
		return errcode.ErrDictTypeHasItem
	}

	if err := s.repo.DeleteType(ctx, id); err != nil {
		return errcode.ErrInternalServer.Wrap(err)
	}
	s.evictDictCache(ctx, t.Code)
	return nil
}

func (s *dictService) ListItemsByTypeID(ctx context.Context, typeID uint64) ([]dto.DictItemResp, error) {
	if _, err := s.repo.GetTypeByID(ctx, typeID); err != nil {
		if repository.IsNotFound(err) {
			return nil, errcode.ErrNotFound
		}
		return nil, errcode.ErrInternalServer.Wrap(err)
	}
	items, err := s.repo.ListItemsByTypeID(ctx, typeID)
	if err != nil {
		return nil, errcode.ErrInternalServer.Wrap(err)
	}
	return toDictItemResps(items), nil
}

func (s *dictService) ListEnabledByCode(ctx context.Context, typeCode string) ([]dto.DictItemResp, error) {
	typeCode = strings.TrimSpace(typeCode)
	key := cache.DictItemsKey(typeCode)

	if s.cache != nil {
		if raw, err := s.cache.Get(ctx, key); err == nil {
			var cached []dto.DictItemResp
			if json.Unmarshal([]byte(raw), &cached) == nil {
				return cached, nil
			}
		} else if !errors.Is(err, cache.ErrCacheMiss) {
			// 缓存不可用时降级查库
		}
	}

	items, err := s.repo.ListEnabledItemsByTypeCode(ctx, typeCode)
	if err != nil {
		return nil, errcode.ErrInternalServer.Wrap(err)
	}
	res := toDictItemResps(items)

	if s.cache != nil {
		if b, err := json.Marshal(res); err == nil {
			_ = s.cache.Set(ctx, key, string(b), dictCacheTTL)
		}
	}
	return res, nil
}

func (s *dictService) CreateItem(ctx context.Context, req dto.CreateDictItemReq) (uint64, error) {
	dictType, err := s.repo.GetTypeByID(ctx, req.TypeID)
	if err != nil {
		if repository.IsNotFound(err) {
			return 0, errcode.ErrNotFound.WithMessage("字典类型不存在")
		}
		return 0, errcode.ErrInternalServer.Wrap(err)
	}

	val := strings.TrimSpace(req.Value)
	exists, err := s.repo.ExistsItemValue(ctx, dictType.Code, val, 0)
	if err != nil {
		return 0, errcode.ErrInternalServer.Wrap(err)
	}
	if exists {
		return 0, errcode.ErrDictDuplicate
	}

	status := int8(1)
	if req.Status != nil {
		status = *req.Status
	}

	item := &model.SysDictItem{
		TypeID:   dictType.ID,
		TypeCode: dictType.Code,
		Label:    strings.TrimSpace(req.Label),
		Value:    val,
		TagType:  strings.TrimSpace(req.TagType),
		Sort:     req.Sort,
		Status:   status,
		Remark:   strings.TrimSpace(req.Remark),
	}
	if err := s.repo.CreateItem(ctx, item); err != nil {
		return 0, errcode.ErrInternalServer.Wrap(err)
	}
	s.evictDictCache(ctx, dictType.Code)
	return item.ID, nil
}

func (s *dictService) UpdateItem(ctx context.Context, id uint64, req dto.UpdateDictItemReq) error {
	item, err := s.repo.GetItemByID(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			return errcode.ErrNotFound
		}
		return errcode.ErrInternalServer.Wrap(err)
	}

	val := strings.TrimSpace(req.Value)
	exists, err := s.repo.ExistsItemValue(ctx, item.TypeCode, val, id)
	if err != nil {
		return errcode.ErrInternalServer.Wrap(err)
	}
	if exists {
		return errcode.ErrDictDuplicate
	}

	item.Label = strings.TrimSpace(req.Label)
	item.Value = val
	item.TagType = strings.TrimSpace(req.TagType)
	item.Sort = req.Sort
	item.Remark = strings.TrimSpace(req.Remark)
	if req.Status != nil {
		item.Status = *req.Status
	}

	if err := s.repo.UpdateItem(ctx, item); err != nil {
		return errcode.ErrInternalServer.Wrap(err)
	}
	s.evictDictCache(ctx, item.TypeCode)
	return nil
}

func (s *dictService) DeleteItem(ctx context.Context, id uint64) error {
	item, err := s.repo.GetItemByID(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			return errcode.ErrNotFound
		}
		return errcode.ErrInternalServer.Wrap(err)
	}
	if err := s.repo.DeleteItem(ctx, id); err != nil {
		return errcode.ErrInternalServer.Wrap(err)
	}
	s.evictDictCache(ctx, item.TypeCode)
	return nil
}

func (s *dictService) evictDictCache(ctx context.Context, codes ...string) {
	if s.cache == nil {
		return
	}
	keys := make([]string, 0, len(codes))
	for _, code := range codes {
		if code != "" {
			keys = append(keys, cache.DictItemsKey(code))
		}
	}
	if len(keys) > 0 {
		_ = s.cache.Del(ctx, keys...)
	}
}

func toDictItemResps(items []model.SysDictItem) []dto.DictItemResp {
	res := make([]dto.DictItemResp, 0, len(items))
	for _, it := range items {
		res = append(res, dto.DictItemResp{
			ID:        it.ID,
			TypeID:    it.TypeID,
			TypeCode:  it.TypeCode,
			Label:     it.Label,
			Value:     it.Value,
			TagType:   it.TagType,
			Sort:      it.Sort,
			Status:    it.Status,
			Remark:    it.Remark,
			CreatedAt: it.CreatedAt,
			UpdatedAt: it.UpdatedAt,
		})
	}
	return res
}
