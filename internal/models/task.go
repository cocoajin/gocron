package models

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"xorm.io/xorm"
)

type TaskProtocol int8

const (
	TaskHTTP TaskProtocol = iota + 1 // HTTP协议
	TaskRPC                          // RPC方式执行命令
)

type TaskLevel int8

const (
	TaskLevelParent TaskLevel = 1 // 父任务
	TaskLevelChild  TaskLevel = 2 // 子任务(依赖任务)
)

type TaskDependencyStatus int8

const (
	TaskDependencyStatusStrong TaskDependencyStatus = 1 // 强依赖
	TaskDependencyStatusWeak   TaskDependencyStatus = 2 // 弱依赖
)

type TaskHTTPMethod int8

const (
	TaskHTTPMethodGet  TaskHTTPMethod = 1
	TaskHttpMethodPost TaskHTTPMethod = 2
)

// 任务
type Task struct {
	Id               int                  `json:"id" xorm:"int pk autoincr"`
	Name             string               `json:"name" xorm:"varchar(32) notnull"`                            // 任务名称
	Level            TaskLevel            `json:"level" xorm:"tinyint notnull index default 1"`               // 任务等级 1: 主任务 2: 依赖任务
	DependencyTaskId string               `json:"dependency_task_id" xorm:"varchar(64) notnull default ''"`   // 依赖任务ID,多个ID逗号分隔
	DependencyStatus TaskDependencyStatus `json:"dependency_status" xorm:"tinyint notnull default 1"`         // 依赖关系 1:强依赖 主任务执行成功, 依赖任务才会被执行 2:弱依赖
	Spec             string               `json:"spec" xorm:"varchar(64) notnull"`                            // crontab
	Protocol         TaskProtocol         `json:"protocol" xorm:"tinyint notnull index"`                      // 协议 1:http 2:系统命令
	Command          string               `json:"command" xorm:"varchar(256) notnull"`                        // URL地址或shell命令
	HttpMethod       TaskHTTPMethod       `json:"http_method" xorm:"tinyint notnull default 1"`               // http请求方法
	Timeout          int                  `json:"timeout" xorm:"mediumint notnull default 0"`                 // 任务执行超时时间(单位秒),0不限制
	Multi            int8                 `json:"multi" xorm:"tinyint notnull default 1"`                     // 是否允许多实例运行
	RetryTimes       int8                 `json:"retry_times" xorm:"tinyint notnull default 0"`               // 重试次数
	RetryInterval    int16                `json:"retry_interval" xorm:"smallint notnull default 0"`           // 重试间隔时间
	NotifyStatus     int8                 `json:"notify_status" xorm:"tinyint notnull default 1"`             // 任务执行结束是否通知 0: 不通知 1: 失败通知 2: 执行结束通知 3: 任务执行结果关键字匹配通知
	NotifyType       int8                 `json:"notify_type" xorm:"tinyint notnull default 0"`               // 通知类型 1: 邮件 2: slack 3: webhook
	NotifyReceiverId string               `json:"notify_receiver_id" xorm:"varchar(256) notnull default '' "` // 通知接受者ID, setting表主键ID，多个ID逗号分隔
	NotifyKeyword    string               `json:"notify_keyword" xorm:"varchar(128) notnull default '' "`
	Tag              string               `json:"tag" xorm:"varchar(32) notnull default ''"`
	Remark           string               `json:"remark" xorm:"varchar(100) notnull default ''"` // 备注
	Status           Status               `json:"status" xorm:"tinyint notnull index default 0"` // 状态 1:正常 0:停止
	Created          time.Time            `json:"created" xorm:"datetime notnull created"`       // 创建时间
	Deleted          time.Time            `json:"deleted" xorm:"datetime deleted"`               // 删除时间
	BaseModel        `json:"-" xorm:"-"`
	Hosts            []TaskHostDetail `json:"hosts" xorm:"-"`
	NextRunTime      time.Time        `json:"next_run_time" xorm:"-"`
	LastRun          *RunSummary      `json:"last_run" xorm:"-"`
}

var (
	ErrTaskNameExists = errors.New("任务名称已存在")
	ErrInvalidHosts   = errors.New("主机不存在或重复")
)

// 保存任务及节点映射，事务成功后才将调度所需的完整数据返回给调用方。
func (task *Task) SaveWithHosts(hostIDs []int) error {
	session := Db.NewSession()
	defer session.Close()
	if err := session.Begin(); err != nil {
		return err
	}
	defer session.Rollback()

	saved := *task
	if saved.Protocol == TaskRPC {
		if len(hostIDs) == 0 {
			return ErrInvalidHosts
		}
		count, err := session.In("id", hostIDs).Count(new(Host))
		if err != nil {
			return err
		}
		if count != int64(len(hostIDs)) {
			return ErrInvalidHosts
		}
	} else {
		hostIDs = nil
	}

	exists, err := session.Where("name = ? AND status = ? AND id != ?", saved.Name, Enabled, saved.Id).Exist(new(Task))
	if err != nil {
		return err
	}
	if exists {
		return ErrTaskNameExists
	}
	if saved.Id == 0 {
		saved.Status = Enabled
		if _, err := session.Insert(&saved); err != nil {
			return err
		}
	} else {
		// 编辑时保留原有启停状态，不能把主任务改成子任务或反向转换。
		var current Task
		found, err := session.ID(saved.Id).Cols("level", "status").Get(&current)
		if err != nil {
			return err
		}
		if !found || current.Level != saved.Level {
			return sql.ErrNoRows
		}
		saved.Status = current.Status
		_, err = session.ID(saved.Id).Cols("name", "spec", "protocol", "command", "timeout", "multi",
			"retry_times", "retry_interval", "remark", "notify_status", "notify_type", "notify_receiver_id",
			"dependency_task_id", "dependency_status", "tag", "http_method", "notify_keyword").Update(&saved)
		if err != nil {
			return err
		}
	}

	if err := replaceTaskHosts(session, saved.Id, hostIDs); err != nil {
		return err
	}
	saved.Hosts, err = taskHosts(session, []int{saved.Id})
	if err != nil {
		return err
	}
	if err := session.Commit(); err != nil {
		return err
	}
	*task = saved
	return nil
}

func (task *Task) SetStatus(id int, status Status) error {
	n, err := Db.ID(id).Cols("status").Update(&Task{Status: status})
	if err == nil && n == 0 {
		return sql.ErrNoRows
	}
	return err
}

// 软删除任务时一并释放节点引用。
func (task *Task) Delete(id int) error {
	_, err := Db.Transaction(func(session *xorm.Session) (any, error) {
		n, err := session.ID(id).Delete(new(Task))
		if err != nil {
			return nil, err
		}
		if n == 0 {
			return nil, sql.ErrNoRows
		}
		return nil, replaceTaskHosts(session, id, nil)
	})
	return err
}

// 获取所有激活任务
func (task *Task) ActiveList(page, pageSize int) ([]Task, error) {
	params := CommonMap{"Page": page, "PageSize": pageSize}
	task.parsePageAndPageSize(params)
	list := make([]Task, 0)
	err := Db.Where("status = ? AND level = ?", Enabled, TaskLevelParent).Asc("id").Limit(task.PageSize, task.pageLimitOffset()).
		Find(&list)

	if err != nil {
		return list, err
	}

	return task.setHostsForTasks(list)
}

// 使用子查询过滤节点，避免多节点任务在分页或计数时产生重复行。
func taskHostFilter() string {
	return "id IN (SELECT task_id FROM " + Db.Quote(TablePrefix+"task_host") + " WHERE host_id = ?)"
}

func (task *Task) ActiveListByHostId(hostId int) ([]Task, error) {
	list := make([]Task, 0)
	err := Db.Where("status = ? AND level = ?", Enabled, TaskLevelParent).
		And(taskHostFilter(), hostId).Find(&list)
	if err != nil {
		return nil, err
	}
	return task.setHostsForTasks(list)
}

func (task *Task) setHostsForTasks(tasks []Task) ([]Task, error) {
	ids := make([]int, 0, len(tasks))
	index := make(map[int]int)
	for i := range tasks {
		tasks[i].Hosts = []TaskHostDetail{}
		if tasks[i].Protocol == TaskRPC {
			ids = append(ids, tasks[i].Id)
			index[tasks[i].Id] = i
		}
	}
	session := Db.NewSession()
	defer session.Close()
	// 主机变更时可能需要同时刷新多页任务，分批查询以限制 SQL 参数数量。
	for len(ids) > 0 {
		n := min(len(ids), MaxPageSize)
		hosts, err := taskHosts(session, ids[:n])
		if err != nil {
			return nil, err
		}
		for _, host := range hosts {
			i := index[host.TaskId]
			tasks[i].Hosts = append(tasks[i].Hosts, host)
		}
		ids = ids[n:]
	}
	return tasks, nil
}

func (task *Task) Detail(id int) (Task, error) {
	var t Task
	session := Db.NewSession()
	defer session.Close()
	found, err := session.ID(id).Get(&t)
	if err != nil {
		return t, err
	}
	if !found {
		return t, sql.ErrNoRows
	}
	t.Hosts, err = taskHosts(session, []int{id})
	return t, err
}

func (task *Task) List(params CommonMap) ([]Task, error) {
	task.parsePageAndPageSize(params)
	list := make([]Task, 0)
	session := Db.NewSession()
	defer session.Close()
	task.parseWhere(session, params)
	err := session.Desc("id").Limit(task.PageSize, task.pageLimitOffset()).Find(&list)
	if err != nil {
		return nil, err
	}
	return task.setHostsForTasks(list)
}

// 只触发仍启用的子任务。
func (task *Task) GetDependencyTaskList(ids string) ([]Task, error) {
	list := make([]Task, 0)
	if ids == "" {
		return list, nil
	}
	err := Db.Where("level = ? AND status = ?", TaskLevelChild, Enabled).
		In("id", strings.Split(ids, ",")).Find(&list)
	if err != nil {
		return nil, err
	}
	return task.setHostsForTasks(list)
}

func (task *Task) Total(params CommonMap) (int64, error) {
	session := Db.NewSession()
	defer session.Close()
	task.parseWhere(session, params)
	return session.Count(new(Task))
}

// 解析where
func (task *Task) parseWhere(session *xorm.Session, params CommonMap) {
	if len(params) == 0 {
		return
	}
	id, ok := params["Id"]
	if ok && id.(int) > 0 {
		session.And("id = ?", id)
	}
	hostId, ok := params["HostId"]
	if ok && hostId.(int) > 0 {
		session.And(taskHostFilter(), hostId)
	}
	name, ok := params["Name"]
	if ok && name.(string) != "" {
		session.And("name LIKE ?", "%"+name.(string)+"%")
	}
	protocol, ok := params["Protocol"]
	if ok && protocol.(int) > 0 {
		session.And("protocol = ?", protocol)
	}
	status, ok := params["Status"]
	if ok && status.(int) > -1 {
		session.And("status = ?", status)
	}

	tag, ok := params["Tag"]
	if ok && tag.(string) != "" {
		session.And("tag = ? ", tag)
	}
}
