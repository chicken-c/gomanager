package service

import (
	"context"
	"fmt"
	"io"
	"net/mail"
	"path/filepath"
	"strings"

	"github.com/xuri/excelize/v2"
	"golang.org/x/crypto/bcrypt"

	"github.com/gomanager/gomanager/internal/dto"
	"github.com/gomanager/gomanager/internal/model"
	"github.com/gomanager/gomanager/internal/repository"
	"github.com/gomanager/gomanager/pkg/errcode"
)

// UserExcelService 用户 Excel 导出、模板生成与行级校验批量导入接口
type UserExcelService interface {
	ExportUsers(ctx context.Context, q dto.UserQuery) (*excelize.File, error)
	BuildImportTemplate() (*excelize.File, error)
	ImportUsers(ctx context.Context, filename string, reader io.Reader) (*dto.UserImportResp, error)
}

type userExcelService struct {
	userRepo        repository.UserRepository
	roleRepo        repository.RoleRepository
	maxImportRows   int
	defaultPassword string
}

func NewUserExcelService(
	userRepo repository.UserRepository,
	roleRepo repository.RoleRepository,
	maxImportRows int,
	defaultPassword string,
) UserExcelService {
	if maxImportRows <= 0 {
		maxImportRows = 1000
	}
	if defaultPassword == "" {
		defaultPassword = "Init@123456"
	}
	return &userExcelService{
		userRepo:        userRepo,
		roleRepo:        roleRepo,
		maxImportRows:   maxImportRows,
		defaultPassword: defaultPassword,
	}
}

func (s *userExcelService) ExportUsers(ctx context.Context, q dto.UserQuery) (*excelize.File, error) {
	users, err := s.userRepo.ListAllForExport(ctx, q)
	if err != nil {
		return nil, errcode.ErrInternalServer.Wrap(err)
	}

	f := excelize.NewFile()
	sheet := "用户列表"
	_ = f.SetSheetName("Sheet1", sheet)

	sw, err := f.NewStreamWriter(sheet)
	if err != nil {
		return nil, errcode.ErrInternalServer.Wrap(err)
	}

	headers := []any{"ID", "用户名", "昵称", "邮箱", "手机号", "状态", "角色编码", "创建时间", "最近登录时间"}
	if err := sw.SetRow("A1", headers); err != nil {
		return nil, errcode.ErrInternalServer.Wrap(err)
	}

	for idx, u := range users {
		statusText := "启用"
		if u.Status == 0 {
			statusText = "禁用"
		}
		roleCodes := make([]string, 0, len(u.Roles))
		for _, r := range u.Roles {
			roleCodes = append(roleCodes, r.Code)
		}
		lastLogin := ""
		if u.LastLoginAt != nil {
			lastLogin = u.LastLoginAt.Format("2006-01-02 15:04:05")
		}
		cell, _ := excelize.CoordinatesToCellName(1, idx+2)
		row := []any{
			u.ID,
			u.Username,
			u.Nickname,
			u.Email,
			u.Phone,
			statusText,
			strings.Join(roleCodes, ","),
			u.CreatedAt.Format("2006-01-02 15:04:05"),
			lastLogin,
		}
		if err := sw.SetRow(cell, row); err != nil {
			return nil, errcode.ErrInternalServer.Wrap(err)
		}
	}

	if err := sw.Flush(); err != nil {
		return nil, errcode.ErrInternalServer.Wrap(err)
	}
	return f, nil
}

func (s *userExcelService) BuildImportTemplate() (*excelize.File, error) {
	f := excelize.NewFile()
	sheet := "用户导入模板"
	_ = f.SetSheetName("Sheet1", sheet)

	headers := []string{"用户名*", "昵称", "邮箱", "手机号", "初始密码(留空默认Init@123456)", "角色编码(多个逗号分隔)"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue(sheet, cell, h)
	}

	example := []string{"demo_user01", "示例用户", "demo01@example.com", "13900001111", "", "operator"}
	for i, v := range example {
		cell, _ := excelize.CoordinatesToCellName(i+1, 2)
		_ = f.SetCellValue(sheet, cell, v)
	}

	_ = f.AddComment(sheet, excelize.Comment{
		Cell:   "A1",
		Author: "GoManager",
		Text:   "必填，3-32位字母/数字/下划线，不可与已有用户重复",
	})
	_ = f.AddComment(sheet, excelize.Comment{
		Cell:   "F1",
		Author: "GoManager",
		Text:   "填写系统已存在的角色编码，如 operator,auditor",
	})
	_ = f.SetColWidth(sheet, "A", "F", 24)
	return f, nil
}

func (s *userExcelService) ImportUsers(ctx context.Context, filename string, reader io.Reader) (*dto.UserImportResp, error) {
	if !strings.EqualFold(filepath.Ext(filename), ".xlsx") {
		return nil, errcode.ErrInvalidExcel.WithMessage("仅支持 .xlsx 格式文件")
	}

	f, err := excelize.OpenReader(reader)
	if err != nil {
		return nil, errcode.ErrInvalidExcel.WithMessage("无法解析 Excel 文件: " + err.Error())
	}
	defer f.Close()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, errcode.ErrInvalidExcel.WithMessage("Excel 中不包含有效工作表")
	}

	rows, err := f.GetRows(sheets[0])
	if err != nil {
		return nil, errcode.ErrInvalidExcel.WithMessage("读取工作表内容失败")
	}
	if len(rows) < 2 {
		return nil, errcode.ErrInvalidExcel.WithMessage("Excel 缺少表头或没有可导入的数据行")
	}
	if len(rows[0]) == 0 || !strings.Contains(rows[0][0], "用户名") {
		return nil, errcode.ErrInvalidExcel.WithMessage("表头格式错误，第一列必须为用户名")
	}

	dataRows := rows[1:]
	if len(dataRows) > s.maxImportRows {
		return nil, errcode.ErrInvalidExcel.WithMessagef("单次导入最多允许 %d 行，当前共 %d 行", s.maxImportRows, len(dataRows))
	}

	// 预加载全部启用角色映射表，减少逐行查询数据库
	allRoles, err := s.roleRepo.ListAllEnabled(ctx)
	if err != nil {
		return nil, errcode.ErrInternalServer.Wrap(err)
	}
	roleCodeToID := make(map[string]uint64, len(allRoles))
	for _, r := range allRoles {
		roleCodeToID[r.Code] = r.ID
	}

	resp := &dto.UserImportResp{
		Errors: make([]dto.ImportErrorRow, 0),
	}
	seenInBatch := make(map[string]struct{})

	for idx, row := range dataRows {
		rowNum := idx + 2
		username := strings.TrimSpace(getCell(row, 0))
		nickname := strings.TrimSpace(getCell(row, 1))
		email := strings.TrimSpace(getCell(row, 2))
		phone := strings.TrimSpace(getCell(row, 3))
		password := strings.TrimSpace(getCell(row, 4))
		roleCodesRaw := strings.TrimSpace(getCell(row, 5))

		// 跳过整行全空的尾行
		if username == "" && nickname == "" && email == "" && phone == "" && password == "" && roleCodesRaw == "" {
			continue
		}
		resp.TotalCount++

		recordErr := func(reason string) {
			resp.FailedCount++
			resp.Errors = append(resp.Errors, dto.ImportErrorRow{
				Row:      rowNum,
				Username: username,
				Reason:   reason,
			})
		}

		if !usernameRegexp.MatchString(username) {
			recordErr("用户名必填且仅允许 3-32 位字母、数字或下划线")
			continue
		}
		if _, dup := seenInBatch[username]; dup {
			recordErr("同一文件内用户名重复")
			continue
		}
		exists, err := s.userRepo.ExistsByUsername(ctx, username, 0)
		if err != nil {
			recordErr("检查用户名唯一性失败")
			continue
		}
		if exists {
			recordErr("用户名已存在")
			continue
		}

		if email != "" {
			if _, err := mail.ParseAddress(email); err != nil {
				recordErr("邮箱格式不正确")
				continue
			}
		}
		if phone != "" && (len(phone) < 7 || len(phone) > 20) {
			recordErr("手机号长度应为 7-20 位")
			continue
		}

		if password == "" {
			password = s.defaultPassword
		} else if len(password) < 6 || len(password) > 64 {
			recordErr("密码长度必须为 6-64 位")
			continue
		}

		var roleIDs []uint64
		if roleCodesRaw != "" {
			parts := strings.Split(roleCodesRaw, ",")
			var missingCodes []string
			for _, p := range parts {
				code := strings.TrimSpace(p)
				if code == "" {
					continue
				}
				if rid, ok := roleCodeToID[code]; ok {
					roleIDs = append(roleIDs, rid)
				} else {
					missingCodes = append(missingCodes, code)
				}
			}
			if len(missingCodes) > 0 {
				recordErr(fmt.Sprintf("存在无效角色编码: %s", strings.Join(missingCodes, ",")))
				continue
			}
		}

		hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			recordErr("密码加密失败")
			continue
		}
		if nickname == "" {
			nickname = username
		}

		user := &model.SysUser{
			Username:     username,
			PasswordHash: string(hashed),
			Nickname:     nickname,
			Email:        email,
			Phone:        phone,
			Status:       1,
		}
		if err := s.userRepo.CreateWithRoles(ctx, user, dedupUint64(roleIDs)); err != nil {
			recordErr("写入数据库失败: " + err.Error())
			continue
		}
		seenInBatch[username] = struct{}{}
		resp.SuccessCount++
	}

	return resp, nil
}

func getCell(row []string, idx int) string {
	if idx < len(row) {
		return row[idx]
	}
	return ""
}
