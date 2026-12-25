package task

import (
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/go-macaron/binding"
	"github.com/ouqiang/gocron/internal/models"
	"github.com/ouqiang/gocron/internal/modules/logger"
	"github.com/ouqiang/gocron/internal/modules/utils"
	"github.com/ouqiang/gocron/internal/routers/base"
	"github.com/ouqiang/gocron/internal/service"
	"gopkg.in/macaron.v1"
)

type TaskForm struct {
	Id               int
	Level            models.TaskLevel `binding:"Required;In(1,2)"`
	DependencyStatus models.TaskDependencyStatus
	DependencyTaskId string
	Name             string `binding:"Required;MaxSize(32)"`
	Spec             string
	Protocol         models.TaskProtocol   `binding:"In(1,2)"`
	Command          string                `binding:"Required;MaxSize(256)"`
	HttpMethod       models.TaskHTTPMethod `binding:"In(1,2)"`
	Timeout          int                   `binding:"Range(0,86400)"`
	Multi            int8                  `binding:"In(1,2)"`
	RetryTimes       int
	RetryInterval    int
	HostId           string
	Tag              string
	Remark           string
	NotifyStatus     int8 `binding:"In(1,2,3,4)"`
	NotifyType       int8 `binding:"In(1,2,3,4)"`
	NotifyReceiverId string
	NotifyKeyword    string
}

func (f TaskForm) Error(ctx *macaron.Context, errs binding.Errors) {
	if len(errs) == 0 {
		return
	}
	json := utils.JsonResponse{}
	content := json.CommonFailure("表单验证失败, 请检测输入")

	ctx.Resp.Write([]byte(content))
}

// 首页
func Index(ctx *macaron.Context) string {
	taskModel := new(models.Task)
	queryParams := parseQueryParams(ctx)
	total, err := taskModel.Total(queryParams)
	if err != nil {
		return new(utils.JsonResponse).CommonFailure(utils.FailureContent, err)
	}
	tasks, err := taskModel.List(queryParams)
	if err != nil {
		return new(utils.JsonResponse).CommonFailure(utils.FailureContent, err)
	}
	if err := models.LatestRuns(tasks); err != nil {
		return new(utils.JsonResponse).CommonFailure(utils.FailureContent, err)
	}
	if len(tasks) > 0 {
		next := service.ServiceTask.NextRunTimes()
		for i, item := range tasks {
			if item.Status == models.Enabled && item.Level == models.TaskLevelParent {
				tasks[i].NextRunTime = next[item.Id]
			}
		}
	}
	jsonResp := utils.JsonResponse{}

	return jsonResp.Success(utils.SuccessContent, map[string]interface{}{
		"total": total,
		"data":  tasks,
	})
}

// Detail 任务详情
func Detail(ctx *macaron.Context) string {
	id := ctx.ParamsInt(":id")
	taskModel := new(models.Task)
	task, err := taskModel.Detail(id)
	jsonResp := utils.JsonResponse{}
	if err != nil || task.Id == 0 {
		logger.Errorf("编辑任务#获取任务详情失败#任务ID-%d", id)
		return jsonResp.CommonFailure("获取任务详情失败")
	}

	return jsonResp.Success(utils.SuccessContent, task)
}

// 保存任务
func Store(ctx *macaron.Context, form TaskForm) string {
	json := utils.JsonResponse{}
	taskModel := models.Task{Id: form.Id}
	form.Name = strings.TrimSpace(form.Name)
	form.Command = strings.TrimSpace(form.Command)
	if form.Id < 0 || form.Name == "" || form.Command == "" {
		return json.CommonFailure("任务参数错误")
	}

	var hostIDs []int
	if form.Protocol == models.TaskRPC {
		for _, raw := range strings.Split(form.HostId, ",") {
			hostID, err := strconv.Atoi(strings.TrimSpace(raw))
			if err != nil || hostID <= 0 {
				return json.CommonFailure("请选择有效主机")
			}
			hostIDs = append(hostIDs, hostID)
		}
	}

	taskModel.Name = form.Name
	taskModel.Protocol = form.Protocol
	taskModel.Command = form.Command
	taskModel.Timeout = form.Timeout
	taskModel.Tag = form.Tag
	taskModel.Remark = form.Remark
	taskModel.Multi = form.Multi
	if taskModel.Multi != 1 {
		taskModel.Multi = 0
	}
	taskModel.NotifyStatus = form.NotifyStatus - 1
	taskModel.NotifyType = form.NotifyType - 1
	taskModel.NotifyReceiverId = form.NotifyReceiverId
	taskModel.NotifyKeyword = form.NotifyKeyword
	taskModel.Spec = form.Spec
	taskModel.Level = form.Level
	taskModel.DependencyStatus = form.DependencyStatus
	taskModel.DependencyTaskId = strings.TrimSpace(form.DependencyTaskId)
	if taskModel.NotifyStatus > 0 && taskModel.NotifyType != 3 && taskModel.NotifyReceiverId == "" {
		return json.CommonFailure("至少选择一个通知接收者")
	}
	taskModel.HttpMethod = form.HttpMethod
	if taskModel.Protocol == models.TaskHTTP {
		u, err := url.Parse(taskModel.Command)
		if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") {
			return json.CommonFailure("请输入正确的URL地址")
		}
		if taskModel.Timeout > 300 {
			return json.CommonFailure("HTTP任务超时时间不能超过300秒")
		}
	}

	if form.RetryTimes > 10 || form.RetryTimes < 0 {
		return json.CommonFailure("任务重试次数取值0-10")
	}

	if form.RetryInterval > 3600 || form.RetryInterval < 0 {
		return json.CommonFailure("任务重试间隔时间取值0-3600")
	}

	taskModel.RetryTimes = int8(form.RetryTimes)
	taskModel.RetryInterval = int16(form.RetryInterval)
	if taskModel.DependencyStatus != models.TaskDependencyStatusStrong &&
		taskModel.DependencyStatus != models.TaskDependencyStatusWeak {
		return json.CommonFailure("请选择依赖关系")
	}

	if taskModel.Level == models.TaskLevelParent {
		if preview := previewAt(form.Spec, time.Now()); preview.Error != "" {
			return json.CommonFailure(preview.Error)
		}
	} else {
		taskModel.DependencyTaskId = ""
		taskModel.Spec = ""
	}

	if form.Id > 0 && taskModel.DependencyTaskId != "" {
		dependencyTaskIds := strings.Split(taskModel.DependencyTaskId, ",")
		if utils.InStringSlice(dependencyTaskIds, strconv.Itoa(form.Id)) {
			return json.CommonFailure("不允许设置当前任务为子任务")
		}
	}

	base.ScheduleMu.Lock()
	defer base.ScheduleMu.Unlock()
	if err := taskModel.SaveWithHosts(hostIDs); err != nil {
		if err == models.ErrTaskNameExists || err == models.ErrInvalidHosts {
			return json.CommonFailure(err.Error())
		}
		return json.CommonFailure("保存失败", err)
	}
	if taskModel.Status == models.Enabled && taskModel.Level == models.TaskLevelParent {
		service.ServiceTask.RemoveAndAdd(taskModel)
	}

	return json.Success("保存成功", nil)
}

// 删除任务
func Remove(ctx *macaron.Context) string {
	id := ctx.ParamsInt(":id")
	json := utils.JsonResponse{}
	taskModel := new(models.Task)
	base.ScheduleMu.Lock()
	defer base.ScheduleMu.Unlock()
	err := taskModel.Delete(id)
	if err != nil {
		return json.CommonFailure(utils.FailureContent, err)
	}

	service.ServiceTask.Remove(id)

	return json.Success(utils.SuccessContent, nil)
}

// 激活任务
func Enable(ctx *macaron.Context) string {
	return changeStatus(ctx, models.Enabled)
}

// 暂停任务
func Disable(ctx *macaron.Context) string {
	return changeStatus(ctx, models.Disabled)
}

// 手动运行任务
func Run(ctx *macaron.Context) string {
	id := ctx.ParamsInt(":id")
	json := utils.JsonResponse{}
	taskModel := new(models.Task)
	base.ScheduleMu.Lock()
	defer base.ScheduleMu.Unlock()
	task, err := taskModel.Detail(id)
	if err != nil || task.Id <= 0 {
		return json.CommonFailure("获取任务详情失败", err)
	}

	task.Spec = "手动运行"
	if !service.ServiceTask.Run(task) {
		return json.CommonFailure("任务未能启动")
	}

	return json.Success("任务已开始运行, 请到任务日志中查看结果", nil)
}

// 改变任务状态
func changeStatus(ctx *macaron.Context, status models.Status) string {
	id := ctx.ParamsInt(":id")
	json := utils.JsonResponse{}
	taskModel := new(models.Task)
	base.ScheduleMu.Lock()
	defer base.ScheduleMu.Unlock()
	task, err := taskModel.Detail(id)
	if err != nil {
		return json.CommonFailure("获取任务详情失败", err)
	}
	if err := taskModel.SetStatus(id, status); err != nil {
		return json.CommonFailure(utils.FailureContent, err)
	}
	task.Status = status
	if status == models.Enabled && task.Level == models.TaskLevelParent {
		service.ServiceTask.RemoveAndAdd(task)
	} else {
		service.ServiceTask.Remove(id)
	}
	return json.Success(utils.SuccessContent, nil)
}

// 解析查询参数
func parseQueryParams(ctx *macaron.Context) models.CommonMap {
	var params models.CommonMap = models.CommonMap{}
	params["Id"] = ctx.QueryInt("id")
	params["HostId"] = ctx.QueryInt("host_id")
	params["Name"] = ctx.QueryTrim("name")
	params["Protocol"] = ctx.QueryInt("protocol")
	params["Tag"] = ctx.QueryTrim("tag")
	status := ctx.QueryInt("status")
	if status >= 0 {
		status -= 1
	}
	params["Status"] = status
	base.ParsePageAndPageSize(ctx, params)

	return params
}
