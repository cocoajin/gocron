package models

import (
	"database/sql"
	"errors"
	"fmt"
	"testing"
)

func prepareTasks(t *testing.T) []int {
	t.Helper()
	openTestDB(t)
	if err := Db.Sync(new(Task), new(TaskHost), new(Host)); err != nil {
		t.Fatal(err)
	}
	hosts := []Host{{Name: "one", Port: 5921}, {Name: "two", Port: 5922}}
	var ids []int
	for i := range hosts {
		id, err := hosts[i].Create()
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	return ids
}

func TestTaskSaveRollback(t *testing.T) {
	hosts := prepareTasks(t)
	task := Task{Name: "parent", Level: TaskLevelParent, Protocol: TaskRPC, Command: "original"}
	for _, invalid := range [][]int{nil, {hosts[0], hosts[0]}, {hosts[0] + 65536}} {
		if err := task.SaveWithHosts(invalid); !errors.Is(err, ErrInvalidHosts) {
			t.Fatalf("invalid hosts accepted: %v, %v", invalid, err)
		}
	}
	if err := task.SaveWithHosts(hosts[:1]); err != nil {
		t.Fatal(err)
	}
	if err := task.SetStatus(task.Id, Disabled); err != nil {
		t.Fatal(err)
	}
	// 在写入节点时制造数据库错误，检查前面的任务写入和节点删除是否都回滚。
	if _, err := Db.Exec("CREATE TRIGGER reject_host BEFORE INSERT ON task_host BEGIN SELECT RAISE(ABORT, 'host error'); END"); err != nil {
		t.Fatal(err)
	}
	task.Command = "changed"
	if err := task.SaveWithHosts(hosts[1:]); err == nil {
		t.Fatal("expected update failure")
	}
	fresh := Task{Name: "new", Level: TaskLevelParent, Protocol: TaskRPC}
	if err := fresh.SaveWithHosts(hosts); err == nil || fresh.Id != 0 {
		t.Fatalf("invalid create result: %+v, %v", fresh, err)
	}
	list, err := task.List(CommonMap{})
	if err != nil || len(list) != 1 || list[0].Command != "original" || len(list[0].Hosts) != 1 || list[0].Hosts[0].HostId != hosts[0] {
		t.Fatalf("partial write: %+v, %v", list, err)
	}
	if _, err := Db.Exec("DROP TRIGGER reject_host"); err != nil {
		t.Fatal(err)
	}
	if err := task.SaveWithHosts(hosts); err != nil || task.Status != Disabled || len(task.Hosts) != 2 {
		t.Fatalf("disabled task edit: %+v, %v", task, err)
	}
	if err := task.Delete(task.Id); err != nil {
		t.Fatal(err)
	}
	if n, err := Db.Count(new(TaskHost)); err != nil || n != 0 {
		t.Fatalf("orphaned host references: %d, %v", n, err)
	}
	if err := task.SetStatus(task.Id, Enabled); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("deleted task enabled: %v", err)
	}
	if err := task.SaveWithHosts(hosts); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("deleted task edited: %v", err)
	}
}

func TestTaskListAndDependencies(t *testing.T) {
	hosts := prepareTasks(t)
	parent := Task{Name: "parent", Level: TaskLevelParent, Protocol: TaskRPC}
	child := Task{Name: "child", Level: TaskLevelChild, Protocol: TaskRPC}
	other := Task{Name: "other", Level: TaskLevelChild, Protocol: TaskHTTP}
	if err := parent.SaveWithHosts(hosts); err != nil {
		t.Fatal(err)
	}
	if err := child.SaveWithHosts(hosts[1:]); err != nil {
		t.Fatal(err)
	}
	if err := other.SaveWithHosts(nil); err != nil {
		t.Fatal(err)
	}
	params := CommonMap{"HostId": hosts[1], "Page": 2, "PageSize": 1}
	if total, err := parent.Total(params); err != nil || total != 2 {
		t.Fatalf("filtered total: %d, %v", total, err)
	}
	list, err := parent.List(params)
	if err != nil || len(list) != 1 || list[0].Id != parent.Id || len(list[0].Hosts) != 2 || list[0].Hosts[1].Port != 5922 {
		t.Fatalf("filtered list: %+v, %v", list, err)
	}
	list, err = parent.List(CommonMap{"Page": 1, "PageSize": 20})
	if err != nil || len(list) != 3 || list[0].Hosts == nil || len(list[1].Hosts) != 1 || list[1].Hosts[0].Name != "two" || len(list[2].Hosts) != 2 {
		t.Fatalf("grouped hosts: %+v, %v", list, err)
	}
	active, err := parent.ActiveListByHostId(hosts[1])
	if err != nil || len(active) != 1 || active[0].Id != parent.Id || len(active[0].Hosts) != 2 {
		t.Fatalf("active by host: %+v, %v", active, err)
	}
	if err := child.SetStatus(child.Id, Disabled); err != nil {
		t.Fatal(err)
	}
	ids := fmt.Sprintf("%d,%d,%d", parent.Id, child.Id, other.Id)
	deps, err := parent.GetDependencyTaskList(ids)
	if err != nil || len(deps) != 1 || deps[0].Id != other.Id {
		t.Fatalf("unexpected dependencies: %+v, %v", deps, err)
	}
}
