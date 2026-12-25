package models

import (
	"fmt"
	"time"
)

type TaskOverview struct {
	Total    int64     `json:"total"`
	Enabled  int64     `json:"enabled"`
	Paused   int64     `json:"paused"`
	Today    int64     `json:"today"`
	Failures int64     `json:"failures"`
	Now      time.Time `json:"now"`
}

// OverviewAt 统计全部未删除任务和当天执行记录，不受任务列表筛选和分页影响。
func OverviewAt(now time.Time) (TaskOverview, error) {
	summary := TaskOverview{Now: now}
	// 一次读取任务总数、启用数，避免两次查询之间发生增删导致统计不一致。
	_, err := Db.Table(new(Task)).
		Select(fmt.Sprintf("COUNT(*), COUNT(*) FILTER (WHERE status = %d)", Enabled)).
		Get(&summary.Total, &summary.Enabled)
	if err != nil {
		return summary, err
	}
	summary.Paused = summary.Total - summary.Enabled

	// 以调度器当地的日历日划分，再按 XORM 的 SQLite 存储时区转换边界。
	// 直接比较原始时间列可使用索引，夏令时切换日也不能简单加 24 小时。
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	end := start.AddDate(0, 0, 1)
	zone := Db.GetTZDatabase()
	_, err = Db.Table(new(TaskLog)).
		Select(fmt.Sprintf("COUNT(*), COUNT(*) FILTER (WHERE status = %d)", Failure)).
		Where("start_time >= ? AND start_time < ?", start.In(zone).Format(DefaultTimeFormat), end.In(zone).Format(DefaultTimeFormat)).
		Get(&summary.Today, &summary.Failures)
	return summary, err
}

type RunSummary struct {
	Time   time.Time `json:"time"`
	Status Status    `json:"status"`
}

// LatestRuns 以本页任务为起点，按 task_id 索引反向查找每个任务的最新一条日志。
// 避免遍历任务的全部历史记录，也不需要将命令和输出载入内存。
func LatestRuns(tasks []Task) error {
	if len(tasks) == 0 {
		return nil
	}
	ids := make([]int, len(tasks))
	index := make(map[int]int, len(tasks))
	for i := range tasks {
		ids[i] = tasks[i].Id
		index[ids[i]] = i
		tasks[i].LastRun = nil
	}
	table := Db.Quote(TablePrefix + "task_log")
	var logs []TaskLog
	err := Db.Alias("l").
		Join("INNER", []string{TablePrefix + "task", "t"},
			"l.id = (SELECT id FROM "+table+" WHERE task_id = t.id ORDER BY id DESC LIMIT 1)").
		In("t.id", ids).
		Select("l.task_id,l.start_time,l.status").Find(&logs)
	if err != nil {
		return err
	}
	for _, log := range logs {
		tasks[index[log.TaskId]].LastRun = &RunSummary{Time: log.StartTime, Status: log.Status}
	}
	return nil
}
