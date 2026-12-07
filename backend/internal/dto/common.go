package dto

// PageQuery 通用分页请求参数
type PageQuery struct {
	Page     int `form:"page" json:"page"`
	PageSize int `form:"page_size" json:"page_size"`
}

// Normalize 规范化分页默认值与上限（默认 1/10，每页上限 100）
func (p *PageQuery) Normalize() {
	if p.Page <= 0 {
		p.Page = 1
	}
	if p.PageSize <= 0 {
		p.PageSize = 10
	}
	if p.PageSize > 100 {
		p.PageSize = 100
	}
}

func (p PageQuery) Offset() int {
	return (p.Page - 1) * p.PageSize
}

// IDResp 创建资源后返回主键
type IDResp struct {
	ID uint64 `json:"id"`
}
