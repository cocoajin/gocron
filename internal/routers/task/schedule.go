package task

import (
	"time"

	"github.com/ouqiang/gocron/internal/models"
	"github.com/ouqiang/gocron/internal/modules/utils"
	"github.com/ouqiang/gocron/internal/service"
	"gopkg.in/macaron.v1"
)

type schedulePreview struct {
	Times    []time.Time `json:"times"`
	Timezone string      `json:"timezone"`
	Error    string      `json:"error"`
}

// 与调度服务使用同一个解析器和时区，避免前端和实际执行时间不一致。
func previewAt(spec string, now time.Time) schedulePreview {
	p := schedulePreview{Times: []time.Time{}, Timezone: now.Format("MST (UTC-07:00)")}
	schedule, err := service.ParseSchedule(spec)
	if err != nil {
		p.Error = "请检查 Cron 表达式的字段、范围和间隔"
		return p
	}
	for range 3 {
		next := schedule.Next(now)
		if next.IsZero() || !next.After(now) {
			if len(p.Times) == 0 {
				p.Error = "该规则没有可执行的日期，请检查月份和日期"
			}
			break
		}
		p.Times = append(p.Times, next)
		now = next
	}
	return p
}

func Preview(ctx *macaron.Context) string {
	return new(utils.JsonResponse).Success("", previewAt(ctx.QueryTrim("spec"), time.Now()))
}

func Overview(ctx *macaron.Context) string {
	summary, err := models.OverviewAt(time.Now())
	if err != nil {
		return new(utils.JsonResponse).CommonFailure(utils.FailureContent, err)
	}
	return new(utils.JsonResponse).Success("", summary)
}
