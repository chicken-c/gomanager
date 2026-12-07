package repository

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/gomanager/gomanager/internal/dto"
)

// Paginate 返回 GORM 分页 Scope
func Paginate(q dto.PageQuery) func(db *gorm.DB) *gorm.DB {
	q.Normalize()
	return func(db *gorm.DB) *gorm.DB {
		return db.Offset(q.Offset()).Limit(q.PageSize)
	}
}

// ParseTimeRange 解析可选的起止时间字符串（支持 RFC3339 或 YYYY-MM-DD HH:MM:SS / YYYY-MM-DD）
func ParseTimeRange(startStr, endStr string) (*time.Time, *time.Time) {
	return parseTimePtr(startStr, false), parseTimePtr(endStr, true)
}

func parseTimePtr(s string, isEnd bool) *time.Time {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	layouts := []string{
		time.RFC3339,
		"2006-01-02 15:04:05",
		"2006-01-02",
	}
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			if layout == "2006-01-02" && isEnd {
				t = t.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
			}
			return &t
		}
	}
	return nil
}

// IsNotFound 判断是否为 GORM 记录不存在错误
func IsNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}
