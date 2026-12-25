package models

import "xorm.io/xorm"

type TaskHost struct {
	Id     int `json:"id" xorm:"int pk autoincr"`
	TaskId int `json:"task_id" xorm:"int not null index"`
	HostId int `json:"host_id" xorm:"int not null index"`
}

type TaskHostDetail struct {
	TaskHost `xorm:"extends"`
	Name     string `json:"name"`
	Port     int    `json:"port"`
	Alias    string `json:"alias"`
}

func (TaskHostDetail) TableName() string {
	return TablePrefix + "task_host"
}

func hostTableName() []string {
	return []string{TablePrefix + "host", "h"}
}

func replaceTaskHosts(session *xorm.Session, taskId int, hostIds []int) error {
	if _, err := session.Where("task_id = ?", taskId).Delete(new(TaskHost)); err != nil {
		return err
	}
	if len(hostIds) > 0 {
		taskHosts := make([]TaskHost, len(hostIds))
		for i, id := range hostIds {
			taskHosts[i] = TaskHost{TaskId: taskId, HostId: id}
		}
		if _, err := session.Insert(&taskHosts); err != nil {
			return err
		}
	}
	return nil
}

func taskHosts(session *xorm.Session, ids []int) ([]TaskHostDetail, error) {
	list := make([]TaskHostDetail, 0)
	err := session.Alias("th").
		Join("INNER", hostTableName(), "th.host_id=h.id").
		In("th.task_id", ids).
		Select("th.id,th.task_id,th.host_id,h.alias,h.name,h.port").
		Asc("th.id").Find(&list)
	return list, err
}

// 判断主机id是否有引用
func (th *TaskHost) HostIdExist(hostId int) (bool, error) {
	count, err := Db.Where("host_id = ?", hostId).Count(th)

	return count > 0, err
}
