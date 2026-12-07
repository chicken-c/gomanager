package service

import (
	"context"
	"strings"

	"github.com/gomanager/gomanager/internal/dto"
	"github.com/gomanager/gomanager/internal/model"
	"github.com/gomanager/gomanager/internal/repository"
	"github.com/gomanager/gomanager/pkg/cache"
	"github.com/gomanager/gomanager/pkg/errcode"
)

// MenuService 菜单与权限树业务接口
type MenuService interface {
	ListTree(ctx context.Context, q dto.MenuQuery) ([]dto.MenuNode, error)
	GetMyMenus(ctx context.Context, userID uint64) (*dto.MyMenusResp, error)
	Create(ctx context.Context, req dto.CreateMenuReq) (uint64, error)
	Update(ctx context.Context, id uint64, req dto.UpdateMenuReq) error
	Delete(ctx context.Context, id uint64) error
}

type menuService struct {
	menuRepo repository.MenuRepository
	cache    cache.Cache
}

func NewMenuService(menuRepo repository.MenuRepository, c cache.Cache) MenuService {
	return &menuService{menuRepo: menuRepo, cache: c}
}

func (s *menuService) ListTree(ctx context.Context, q dto.MenuQuery) ([]dto.MenuNode, error) {
	menus, err := s.menuRepo.List(ctx, q)
	if err != nil {
		return nil, errcode.ErrInternalServer.Wrap(err)
	}
	return buildMenuTree(menus), nil
}

func (s *menuService) GetMyMenus(ctx context.Context, userID uint64) (*dto.MyMenusResp, error) {
	roles, err := s.menuRepo.GetUserRoles(ctx, userID)
	if err != nil {
		return nil, errcode.ErrInternalServer.Wrap(err)
	}

	isSuper := false
	for _, r := range roles {
		if r.Code == model.RoleCodeSuperAdmin {
			isSuper = true
			break
		}
	}

	var menus []model.SysMenu
	if isSuper {
		menus, err = s.menuRepo.ListAllEnabled(ctx)
	} else {
		menus, err = s.menuRepo.ListByUserID(ctx, userID)
	}
	if err != nil {
		return nil, errcode.ErrInternalServer.Wrap(err)
	}

	navMenus := make([]model.SysMenu, 0, len(menus))
	seenPerms := make(map[string]struct{})
	perms := make([]string, 0)
	if isSuper {
		perms = append(perms, SuperAdminWildcardPerm)
		seenPerms[SuperAdminWildcardPerm] = struct{}{}
	}

	for _, m := range menus {
		if m.Perms != "" {
			if _, ok := seenPerms[m.Perms]; !ok {
				seenPerms[m.Perms] = struct{}{}
				perms = append(perms, m.Perms)
			}
		}
		if m.Type != model.MenuTypeButton && m.Visible == 1 {
			navMenus = append(navMenus, m)
		}
	}

	return &dto.MyMenusResp{
		Menus:       buildMenuTree(navMenus),
		Permissions: perms,
	}, nil
}

func (s *menuService) Create(ctx context.Context, req dto.CreateMenuReq) (uint64, error) {
	if err := validateMenuFields(req.Type, req.Path, req.Component, req.Perms); err != nil {
		return 0, err
	}
	if req.ParentID > 0 {
		if _, err := s.menuRepo.GetByID(ctx, req.ParentID); err != nil {
			if repository.IsNotFound(err) {
				return 0, errcode.ErrNotFound.WithMessage("父级菜单不存在")
			}
			return 0, errcode.ErrInternalServer.Wrap(err)
		}
	}

	visible := int8(1)
	if req.Visible != nil {
		visible = *req.Visible
	} else if req.Type == model.MenuTypeButton {
		visible = 0
	}
	status := int8(1)
	if req.Status != nil {
		status = *req.Status
	}

	m := &model.SysMenu{
		ParentID:  req.ParentID,
		Title:     strings.TrimSpace(req.Title),
		Type:      req.Type,
		Path:      strings.TrimSpace(req.Path),
		Component: strings.TrimSpace(req.Component),
		Perms:     strings.TrimSpace(req.Perms),
		Icon:      strings.TrimSpace(req.Icon),
		Sort:      req.Sort,
		Visible:   visible,
		Status:    status,
	}
	if err := s.menuRepo.Create(ctx, m); err != nil {
		return 0, errcode.ErrInternalServer.Wrap(err)
	}
	s.invalidateAllPermCache(ctx)
	return m.ID, nil
}

func (s *menuService) Update(ctx context.Context, id uint64, req dto.UpdateMenuReq) error {
	m, err := s.menuRepo.GetByID(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			return errcode.ErrNotFound
		}
		return errcode.ErrInternalServer.Wrap(err)
	}

	if err := validateMenuFields(req.Type, req.Path, req.Component, req.Perms); err != nil {
		return err
	}

	// 防止将 parent_id 设为自身或其子孙节点成环
	if req.ParentID == id {
		return errcode.ErrInvalidParam.WithMessage("父级菜单不能为自身")
	}
	if req.ParentID > 0 {
		if _, err := s.menuRepo.GetByID(ctx, req.ParentID); err != nil {
			if repository.IsNotFound(err) {
				return errcode.ErrNotFound.WithMessage("父级菜单不存在")
			}
			return errcode.ErrInternalServer.Wrap(err)
		}
		all, err := s.menuRepo.List(ctx, dto.MenuQuery{})
		if err != nil {
			return errcode.ErrInternalServer.Wrap(err)
		}
		if isDescendant(all, id, req.ParentID) {
			return errcode.ErrInvalidParam.WithMessage("父级菜单不能设置为自身的子节点")
		}
	}

	m.ParentID = req.ParentID
	m.Title = strings.TrimSpace(req.Title)
	m.Type = req.Type
	m.Path = strings.TrimSpace(req.Path)
	m.Component = strings.TrimSpace(req.Component)
	m.Perms = strings.TrimSpace(req.Perms)
	m.Icon = strings.TrimSpace(req.Icon)
	m.Sort = req.Sort
	if req.Visible != nil {
		m.Visible = *req.Visible
	}
	if req.Status != nil {
		m.Status = *req.Status
	}

	if err := s.menuRepo.Update(ctx, m); err != nil {
		return errcode.ErrInternalServer.Wrap(err)
	}
	s.invalidateAllPermCache(ctx)
	return nil
}

func (s *menuService) Delete(ctx context.Context, id uint64) error {
	if _, err := s.menuRepo.GetByID(ctx, id); err != nil {
		if repository.IsNotFound(err) {
			return errcode.ErrNotFound
		}
		return errcode.ErrInternalServer.Wrap(err)
	}
	children, err := s.menuRepo.CountChildren(ctx, id)
	if err != nil {
		return errcode.ErrInternalServer.Wrap(err)
	}
	if children > 0 {
		return errcode.ErrMenuHasChildren
	}
	if err := s.menuRepo.SoftDelete(ctx, id); err != nil {
		return errcode.ErrInternalServer.Wrap(err)
	}
	s.invalidateAllPermCache(ctx)
	return nil
}

func (s *menuService) invalidateAllPermCache(ctx context.Context) {
	if s.cache != nil {
		_ = s.cache.DelByPrefix(ctx, cache.RBACPermsPrefix())
	}
}

func validateMenuFields(menuType int8, path, component, perms string) error {
	switch menuType {
	case model.MenuTypeButton:
		if strings.TrimSpace(perms) == "" {
			return errcode.ErrInvalidParam.WithMessage("按钮/接口权限节点必须填写权限码 perms")
		}
	case model.MenuTypePage:
		if strings.TrimSpace(path) == "" || strings.TrimSpace(component) == "" {
			return errcode.ErrInvalidParam.WithMessage("菜单页面节点必须填写路由 path 与前端组件路径 component")
		}
	}
	return nil
}

// isDescendant 判断 targetParentID 是否位于 nodeID 的子树中
func isDescendant(all []model.SysMenu, nodeID, targetParentID uint64) bool {
	parentMap := make(map[uint64]uint64, len(all))
	for _, m := range all {
		parentMap[m.ID] = m.ParentID
	}
	cur := targetParentID
	for cur != 0 {
		if cur == nodeID {
			return true
		}
		next, ok := parentMap[cur]
		if !ok {
			break
		}
		cur = next
	}
	return false
}

func buildMenuTree(menus []model.SysMenu) []dto.MenuNode {
	if len(menus) == 0 {
		return []dto.MenuNode{}
	}
	idSet := make(map[uint64]struct{}, len(menus))
	childrenMap := make(map[uint64][]model.SysMenu)
	for _, m := range menus {
		idSet[m.ID] = struct{}{}
	}

	roots := make([]model.SysMenu, 0)
	for _, m := range menus {
		if m.ParentID == 0 {
			roots = append(roots, m)
			continue
		}
		if _, hasParent := idSet[m.ParentID]; !hasParent {
			roots = append(roots, m)
			continue
		}
		childrenMap[m.ParentID] = append(childrenMap[m.ParentID], m)
	}

	var build func(m model.SysMenu) dto.MenuNode
	build = func(m model.SysMenu) dto.MenuNode {
		node := dto.MenuNode{
			ID:        m.ID,
			ParentID:  m.ParentID,
			Title:     m.Title,
			Type:      m.Type,
			Path:      m.Path,
			Component: m.Component,
			Perms:     m.Perms,
			Icon:      m.Icon,
			Sort:      m.Sort,
			Visible:   m.Visible,
			Status:    m.Status,
			CreatedAt: m.CreatedAt,
		}
		if kids := childrenMap[m.ID]; len(kids) > 0 {
			node.Children = make([]dto.MenuNode, 0, len(kids))
			for _, k := range kids {
				node.Children = append(node.Children, build(k))
			}
		}
		return node
	}

	res := make([]dto.MenuNode, 0, len(roots))
	for _, r := range roots {
		res = append(res, build(r))
	}
	return res
}
