package models

import (
	"testing"
	"time"
	_ "time/tzdata"

	"xorm.io/xorm/names"
)

func TestOverviewAt(t *testing.T) {
	dst, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	for _, start := range []time.Time{
		time.Date(2026, 9, 1, 0, 0, 0, 0, time.FixedZone("CST", 8*3600)),
		time.Date(2026, 3, 8, 0, 0, 0, 0, dst),
		time.Date(2026, 11, 1, 0, 0, 0, 0, dst),
	} {
		t.Run(start.Format("2006-01-02"), func(t *testing.T) {
			openTestDB(t)
			if err := new(Migration).InstallAdmin(nil); err != nil {
				t.Fatal(err)
			}
			now := start.Add(12 * time.Hour)
			if got, err := OverviewAt(now); err != nil || got != (TaskOverview{Now: now}) {
				t.Fatalf("empty overview: %+v, %v", got, err)
			}

			tasks := []Task{{Name: "enabled"}, {Name: "paused"}, {Name: "deleted"}}
			for i := range tasks {
				tasks[i].Protocol = TaskHTTP
				if err := tasks[i].SaveWithHosts(nil); err != nil {
					t.Fatal(err)
				}
			}
			if err := tasks[1].SetStatus(tasks[1].Id, Disabled); err != nil {
				t.Fatal(err)
			}
			if err := tasks[2].Delete(tasks[2].Id); err != nil {
				t.Fatal(err)
			}

			// 按实际模型写入，覆盖当地零点和次日零点两侧，以及夏令时长短日。
			end := start.AddDate(0, 0, 1)
			logs := []TaskLog{
				{TaskId: tasks[0].Id, StartTime: start.Add(-time.Second), Status: Failure},
				{TaskId: tasks[0].Id, StartTime: start, Status: Failure},
				{TaskId: tasks[0].Id, StartTime: now, Status: Running},
				{TaskId: tasks[1].Id, StartTime: now, Status: Cancel},
				{TaskId: tasks[0].Id, StartTime: end.Add(-time.Second), Status: Finish},
				{TaskId: tasks[0].Id, StartTime: end, Status: Failure},
			}
			if _, err := Db.NoAutoTime().Insert(&logs); err != nil {
				t.Fatal(err)
			}
			want := TaskOverview{Now: now, Total: 2, Enabled: 1, Paused: 1, Today: 4, Failures: 1}
			if got, err := OverviewAt(now); err != nil || got != want {
				t.Fatalf("overview: %+v, %v, want %+v", got, err, want)
			}
		})
	}
}

func TestLatestRuns(t *testing.T) {
	openTestDB(t)
	TablePrefix = "gc_"
	t.Cleanup(func() { TablePrefix = "" })
	Db.SetTableMapper(names.NewPrefixMapper(names.SnakeMapper{}, TablePrefix))
	if err := new(Migration).InstallAdmin(nil); err != nil {
		t.Fatal(err)
	}

	tasks := []Task{{Name: "one"}, {Name: "two"}, {Name: "three"}, {Name: "other page"}}
	for i := range tasks {
		if _, err := Db.Insert(&tasks[i]); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now().Truncate(time.Second)
	logs := []TaskLog{
		{TaskId: tasks[0].Id, StartTime: now.Add(-time.Minute), Status: Finish},
		{TaskId: tasks[2].Id, StartTime: now, Status: Failure},
		{TaskId: tasks[2].Id, StartTime: now, Status: Running},
		{TaskId: tasks[3].Id, StartTime: now, Status: Cancel},
	}
	if _, err := Db.NoAutoTime().Insert(&logs); err != nil {
		t.Fatal(err)
	}
	if err := LatestRuns(nil); err != nil {
		t.Fatal(err)
	}
	page := []Task{tasks[2], tasks[1], tasks[0]}
	if err := LatestRuns(page); err != nil {
		t.Fatal(err)
	}
	if got := page[0].LastRun; got == nil || got.Status != Running || !got.Time.Equal(now) {
		t.Fatalf("latest of two records within one second: %+v", got)
	}
	if got := page[1].LastRun; got != nil {
		t.Fatalf("unexecuted task: %+v", got)
	}
	if got := page[2].LastRun; got == nil || got.Status != Finish || !got.Time.Equal(logs[0].StartTime) {
		t.Fatalf("earlier task: %+v", got)
	}
	if _, err := new(TaskLog).Clear(); err != nil {
		t.Fatal(err)
	}
	if err := LatestRuns(page); err != nil || page[0].LastRun != nil || page[2].LastRun != nil {
		t.Fatalf("stale records after clearing logs: %+v, %v", page, err)
	}
}

func TestTaskLogIndexOnInstall(t *testing.T) {
	openTestDB(t)
	if err := new(Migration).InstallAdmin(nil); err != nil {
		t.Fatal(err)
	}
	columns, err := Db.Query("PRAGMA index_info(task_log_start_status)")
	if err != nil || len(columns) != 2 || string(columns[0]["name"]) != "start_time" || string(columns[1]["name"]) != "status" {
		t.Fatalf("index columns: %+v, %v", columns, err)
	}
}
