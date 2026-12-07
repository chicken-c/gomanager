package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/gomanager/gomanager/internal/dto"
	"github.com/gomanager/gomanager/internal/model"
	"github.com/gomanager/gomanager/pkg/cache"
	"github.com/gomanager/gomanager/pkg/errcode"
)

type mockDictRepo struct {
	types      map[uint64]*model.SysDictType
	items      map[uint64]*model.SysDictItem
	nextItemID uint64
	queryCalls int
}

func newMockDictRepo() *mockDictRepo {
	return &mockDictRepo{
		types: map[uint64]*model.SysDictType{
			1: {BaseModel: model.BaseModel{ID: 1}, Code: "common_status", Name: "通用状态", Status: 1},
		},
		items: map[uint64]*model.SysDictItem{
			1: {BaseModel: model.BaseModel{ID: 1}, TypeID: 1, TypeCode: "common_status", Label: "启用", Value: "1", Status: 1},
		},
		nextItemID: 10,
	}
}

func (m *mockDictRepo) ListTypes(context.Context, dto.DictTypeQuery) ([]model.SysDictType, int64, error) {
	return nil, 0, nil
}
func (m *mockDictRepo) GetTypeByID(_ context.Context, id uint64) (*model.SysDictType, error) {
	t, ok := m.types[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	cp := *t
	return &cp, nil
}
func (m *mockDictRepo) ExistsTypeCode(_ context.Context, code string, excludeID uint64) (bool, error) {
	for _, t := range m.types {
		if t.Code == code && t.ID != excludeID {
			return true, nil
		}
	}
	return false, nil
}
func (m *mockDictRepo) CreateType(_ context.Context, t *model.SysDictType) error {
	m.types[t.ID] = t
	return nil
}
func (m *mockDictRepo) UpdateType(_ context.Context, t *model.SysDictType, _ string) error {
	m.types[t.ID] = t
	return nil
}
func (m *mockDictRepo) DeleteType(_ context.Context, id uint64) error {
	delete(m.types, id)
	return nil
}
func (m *mockDictRepo) CountItemsByTypeID(_ context.Context, typeID uint64) (int64, error) {
	var c int64
	for _, it := range m.items {
		if it.TypeID == typeID {
			c++
		}
	}
	return c, nil
}
func (m *mockDictRepo) ListItemsByTypeID(_ context.Context, typeID uint64) ([]model.SysDictItem, error) {
	var res []model.SysDictItem
	for _, it := range m.items {
		if it.TypeID == typeID {
			res = append(res, *it)
		}
	}
	return res, nil
}
func (m *mockDictRepo) ListEnabledItemsByTypeCode(_ context.Context, typeCode string) ([]model.SysDictItem, error) {
	m.queryCalls++
	var res []model.SysDictItem
	for _, it := range m.items {
		if it.TypeCode == typeCode && it.Status == 1 {
			res = append(res, *it)
		}
	}
	return res, nil
}
func (m *mockDictRepo) GetItemByID(_ context.Context, id uint64) (*model.SysDictItem, error) {
	it, ok := m.items[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	cp := *it
	return &cp, nil
}
func (m *mockDictRepo) ExistsItemValue(_ context.Context, typeCode, value string, excludeID uint64) (bool, error) {
	for _, it := range m.items {
		if it.TypeCode == typeCode && it.Value == value && it.ID != excludeID {
			return true, nil
		}
	}
	return false, nil
}
func (m *mockDictRepo) CreateItem(_ context.Context, item *model.SysDictItem) error {
	m.nextItemID++
	item.ID = m.nextItemID
	cp := *item
	m.items[cp.ID] = &cp
	return nil
}
func (m *mockDictRepo) UpdateItem(_ context.Context, item *model.SysDictItem) error {
	cp := *item
	m.items[cp.ID] = &cp
	return nil
}
func (m *mockDictRepo) DeleteItem(_ context.Context, id uint64) error {
	delete(m.items, id)
	return nil
}

func TestDictService_CacheAsideAndProtection(t *testing.T) {
	ctx := context.Background()
	repo := newMockDictRepo()
	memCache := cache.NewMemoryCache()
	svc := NewDictService(repo, memCache)

	// 1. 首次查询未命中缓存，回源 DB（queryCalls == 1）
	items, err := svc.ListEnabledByCode(ctx, "common_status")
	require.NoError(t, err)
	assert.Len(t, items, 1)
	assert.Equal(t, 1, repo.queryCalls)

	// 2. 二次查询直接命中缓存（queryCalls 仍为 1）
	items2, err := svc.ListEnabledByCode(ctx, "common_status")
	require.NoError(t, err)
	assert.Len(t, items2, 1)
	assert.Equal(t, 1, repo.queryCalls)

	// 3. 新增字典项后缓存主动失效，再次查询回源拿到 2 条
	_, err = svc.CreateItem(ctx, dto.CreateDictItemReq{
		TypeID: 1,
		Label:  "禁用",
		Value:  "0",
	})
	require.NoError(t, err)

	items3, err := svc.ListEnabledByCode(ctx, "common_status")
	require.NoError(t, err)
	assert.Len(t, items3, 2)
	assert.Equal(t, 2, repo.queryCalls)

	// 4. 存在字典项时禁止删除字典类型（50004）
	err = svc.DeleteType(ctx, 1)
	assert.True(t, errors.Is(err, errcode.ErrDictTypeHasItem))
}
