package host

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/go-macaron/binding"
	"github.com/ouqiang/gocron/internal/models"
	"github.com/ouqiang/gocron/internal/modules/logger"
	"github.com/ouqiang/gocron/internal/modules/rpc/client"
	"github.com/ouqiang/gocron/internal/modules/rpc/grpcpool"
	"github.com/ouqiang/gocron/internal/modules/rpc/proto"
	"github.com/ouqiang/gocron/internal/modules/utils"
	"github.com/ouqiang/gocron/internal/routers/base"
	"github.com/ouqiang/gocron/internal/service"
	macaron "gopkg.in/macaron.v1"
)

const testConnectionCommand = "echo hello"
const testConnectionTimeout = 5

func probeRequest() *rpc.TaskRequest {
	return &rpc.TaskRequest{Command: testConnectionCommand, Timeout: testConnectionTimeout}
}

// Local 仅探测调度器所在主机的默认节点，不接受外部指定地址或命令。
func Local(ctx *macaron.Context) string {
	return connectLocal(ctx.Req.Context(), client.ExecContext)
}

func connectLocal(ctx context.Context, exec func(context.Context, string, int, *rpc.TaskRequest) (string, error)) string {
	const name, port = "127.0.0.1", 5921
	json := utils.JsonResponse{}
	output, err := exec(ctx, name, port, probeRequest())
	if err != nil || strings.TrimSpace(output) != "hello" {
		return json.CommonFailure("无法连接本机节点，请确认调度器所在主机已启动 gocron-node（127.0.0.1:5921）")
	}

	// 连接检查不占用调度锁，成功后再与手动添加、修改和删除节点互斥。
	base.ScheduleMu.Lock()
	defer base.ScheduleMu.Unlock()
	local := new(models.Host)
	found, err := models.Db.Where("name = ?", name).Get(local)
	if err != nil {
		return json.CommonFailure("读取本机节点失败", err)
	}
	if found {
		if local.Port != port {
			return json.CommonFailure("127.0.0.1 已配置其他端口，请选择已有节点或在节点管理中修改端口")
		}
	} else {
		local.Name, local.Port, local.Alias = name, port, "Local"
		if _, err := local.Create(); err != nil {
			return json.CommonFailure("保存本机节点失败", err)
		}
	}
	return json.Success("连接成功", local)
}

// Index 主机列表
func Index(ctx *macaron.Context) string {
	hostModel := new(models.Host)
	queryParams := parseQueryParams(ctx)
	total, err := hostModel.Total(queryParams)
	if err != nil {
		return new(utils.JsonResponse).CommonFailure(utils.FailureContent, err)
	}
	hosts, err := hostModel.List(queryParams)
	if err != nil {
		return new(utils.JsonResponse).CommonFailure(utils.FailureContent, err)
	}

	jsonResp := utils.JsonResponse{}

	return jsonResp.Success(utils.SuccessContent, map[string]interface{}{
		"total": total,
		"data":  hosts,
	})
}

// All 获取所有主机
func All(ctx *macaron.Context) string {
	hostModel := new(models.Host)
	hostModel.PageSize = -1
	hosts, err := hostModel.List(models.CommonMap{})
	if err != nil {
		return new(utils.JsonResponse).CommonFailure(utils.FailureContent, err)
	}

	jsonResp := utils.JsonResponse{}

	return jsonResp.Success(utils.SuccessContent, hosts)
}

// Detail 主机详情
func Detail(ctx *macaron.Context) string {
	hostModel := new(models.Host)
	id := ctx.ParamsInt(":id")
	err := hostModel.Find(id)
	jsonResp := utils.JsonResponse{}
	if err != nil || hostModel.Id == 0 {
		logger.Errorf("获取主机详情失败#主机id-%d", id)
		return jsonResp.CommonFailure("主机不存在")
	}

	return jsonResp.Success(utils.SuccessContent, hostModel)
}

type HostForm struct {
	Id     int
	Name   string `binding:"Required;MaxSize(64)"`
	Alias  string `binding:"Required;MaxSize(32)"`
	Port   int    `binding:"Required;Range(1,65535)"`
	Remark string
}

// Error 表单验证错误处理
func (f HostForm) Error(ctx *macaron.Context, errs binding.Errors) {
	if len(errs) == 0 {
		return
	}
	json := utils.JsonResponse{}
	content := json.CommonFailure("表单验证失败, 请检测输入")
	ctx.Resp.Write([]byte(content))
}

// Store 保存、修改主机信息
func Store(ctx *macaron.Context, form HostForm) string {
	json := utils.JsonResponse{}
	hostModel := new(models.Host)
	id := form.Id
	form.Name = strings.TrimSpace(form.Name)
	form.Alias = strings.TrimSpace(form.Alias)
	if id < 0 || form.Name == "" || form.Alias == "" {
		return json.CommonFailure("参数错误")
	}
	base.ScheduleMu.Lock()
	defer base.ScheduleMu.Unlock()
	nameExist, err := hostModel.NameExists(form.Name, form.Id)
	if err != nil {
		return json.CommonFailure("操作失败", err)
	}
	if nameExist {
		return json.CommonFailure("主机名已存在")
	}

	hostModel.Name = form.Name
	hostModel.Alias = form.Alias
	hostModel.Port = form.Port
	hostModel.Remark = strings.TrimSpace(form.Remark)
	oldHostModel := new(models.Host)
	if id > 0 {
		if err = oldHostModel.Find(id); err != nil {
			return json.CommonFailure("主机不存在", err)
		}
		_, err = hostModel.UpdateBean(id)
	} else {
		_, err = hostModel.Create()
	}
	if err != nil {
		return json.CommonFailure("保存失败", err)
	}

	if id > 0 {
		oldAddr := fmt.Sprintf("%s:%d", oldHostModel.Name, oldHostModel.Port)
		newAddr := fmt.Sprintf("%s:%d", hostModel.Name, hostModel.Port)
		if oldAddr != newAddr {
			grpcpool.Pool.Release(oldAddr)
		}

		taskModel := new(models.Task)
		tasks, err := taskModel.ActiveListByHostId(id)
		if err != nil {
			return json.CommonFailure("刷新任务主机信息失败", err)
		}
		service.ServiceTask.BatchAdd(tasks)
	}

	return json.Success("保存成功", nil)
}

// Remove 删除主机
func Remove(ctx *macaron.Context) string {
	id, err := strconv.Atoi(ctx.Params(":id"))
	json := utils.JsonResponse{}
	if err != nil || id <= 0 {
		return json.CommonFailure("参数错误")
	}
	base.ScheduleMu.Lock()
	defer base.ScheduleMu.Unlock()
	taskHostModel := new(models.TaskHost)
	exist, err := taskHostModel.HostIdExist(id)
	if err != nil {
		return json.CommonFailure("操作失败", err)
	}
	if exist {
		return json.CommonFailure("有任务引用此主机，不能删除")
	}

	hostModel := new(models.Host)
	err = hostModel.Find(id)
	if err != nil {
		return json.CommonFailure("主机不存在")
	}

	_, err = hostModel.Delete(id)
	if err != nil {
		return json.CommonFailure("操作失败", err)
	}

	addr := fmt.Sprintf("%s:%d", hostModel.Name, hostModel.Port)
	grpcpool.Pool.Release(addr)

	return json.Success("操作成功", nil)
}

// Ping 测试主机是否可连接
func Ping(ctx *macaron.Context) string {
	id := ctx.ParamsInt(":id")
	hostModel := new(models.Host)
	err := hostModel.Find(id)
	json := utils.JsonResponse{}
	if err != nil || hostModel.Id <= 0 {
		return json.CommonFailure("主机不存在", err)
	}

	output, err := client.ExecContext(ctx.Req.Context(), hostModel.Name, hostModel.Port, probeRequest())
	if err != nil {
		return json.CommonFailure("连接失败-"+err.Error()+" "+output, err)
	}

	return json.Success("连接成功", nil)
}

// 解析查询参数
func parseQueryParams(ctx *macaron.Context) models.CommonMap {
	var params = models.CommonMap{}
	params["Id"] = ctx.QueryInt("id")
	params["Name"] = ctx.QueryTrim("name")
	base.ParsePageAndPageSize(ctx, params)

	return params
}
