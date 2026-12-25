package base

import (
	"sync"

	"github.com/ouqiang/gocron/internal/models"
	"gopkg.in/macaron.v1"
)

// ScheduleMu 保证任务和主机的写入顺序与调度器更新顺序一致。
var ScheduleMu sync.Mutex

// ParsePageAndPageSize 解析查询参数中的页数和每页数量
func ParsePageAndPageSize(ctx *macaron.Context, params models.CommonMap) {
	page := ctx.QueryInt("page")
	pageSize := ctx.QueryInt("page_size")
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = models.PageSize
	}

	params["Page"] = page
	params["PageSize"] = pageSize
}
