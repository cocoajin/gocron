package service

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jakecoffman/cron"
	"github.com/ouqiang/gocron/internal/models"
	"github.com/ouqiang/gocron/internal/modules/app"
	"github.com/ouqiang/gocron/internal/modules/httpclient"
	"github.com/ouqiang/gocron/internal/modules/logger"
	"github.com/ouqiang/gocron/internal/modules/notify"
	rpcClient "github.com/ouqiang/gocron/internal/modules/rpc/client"
	pb "github.com/ouqiang/gocron/internal/modules/rpc/proto"
)

var ServiceTask Task

type Task struct {
	// cron 的快照、增删和停止操作必须串行，停止后不再接收新任务。
	mu        sync.Mutex
	cron      *cron.Cron
	wg        sync.WaitGroup
	queue     chan struct{}
	instances Instance

	// 停止操作按本次运行的日志记录定位，不依赖当前的主机配置。
	stopMu sync.Mutex
	stops  map[runKey]context.CancelFunc
}

type runKey struct {
	taskID int
	logID  int64
}

// 任务ID作为Key
type Instance struct {
	m sync.Map
}

// 原子地占用单实例任务。
func (i *Instance) tryStart(key int) bool {
	_, loaded := i.m.LoadOrStore(key, struct{}{})
	return !loaded
}

func (i *Instance) done(key int) {
	i.m.Delete(key)
}

type TaskResult struct {
	Result     string
	Err        error
	RetryTimes int8
}

// 初始化任务, 从数据库取出所有任务, 添加到定时任务并运行
func (task *Task) Initialize() {
	task.mu.Lock()
	defer task.mu.Unlock()
	if task.queue != nil {
		return
	}
	task.cron = cron.New()
	task.queue = make(chan struct{}, app.Setting.ConcurrencyQueue)
	task.stops = make(map[runKey]context.CancelFunc)
	task.cron.Start()

	logger.Info("开始初始化定时任务")
	taskModel := new(models.Task)
	taskNum := 0
	for page := 1; ; page++ {
		taskList, err := taskModel.ActiveList(page, models.MaxPageSize)
		if err != nil {
			logger.Fatalf("定时任务初始化#获取任务列表错误: %s", err)
		}
		for _, item := range taskList {
			if task.schedule(item) {
				taskNum++
			}
		}
		if len(taskList) < models.MaxPageSize {
			break
		}
	}
	logger.Infof("定时任务初始化完成, 共%d个定时任务添加到调度器", taskNum)
}

// 批量添加任务
func (task *Task) BatchAdd(tasks []models.Task) {
	for _, item := range tasks {
		task.RemoveAndAdd(item)
	}
}

// 替换任务时，移除和重新添加要一次完成。
func (task *Task) RemoveAndAdd(taskModel models.Task) {
	task.mu.Lock()
	defer task.mu.Unlock()
	if task.cron == nil {
		return
	}
	task.cron.RemoveJob(strconv.Itoa(taskModel.Id))
	task.schedule(taskModel)
}

// ParseSchedule 在调用 cron 解析器前拦截会导致死循环的零步长和空字段。
func ParseSchedule(spec string) (schedule cron.Schedule, err error) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return nil, errors.New("定时表达式为空")
	}
	for _, field := range strings.Fields(spec) {
		for part := range strings.SplitSeq(field, ",") {
			if part == "" {
				return nil, errors.New("定时表达式包含空字段")
			}
			if _, step, ok := strings.Cut(part, "/"); ok {
				if n, err := strconv.Atoi(step); err != nil || n <= 0 {
					return nil, errors.New("定时表达式步长必须为正整数")
				}
			}
		}
	}
	defer func() {
		if e := recover(); e != nil {
			err = fmt.Errorf("定时表达式无效: %v", e)
		}
	}()
	return cron.Parse(spec), nil
}

// 调用时需持有 task.mu。
func (task *Task) schedule(taskModel models.Task) bool {
	if taskModel.Level != models.TaskLevelParent || taskModel.Status != models.Enabled {
		return false
	}
	if createHandler(taskModel) == nil {
		logger.Error("创建任务处理Job失败,不支持的任务协议#", taskModel.Protocol)
		return false
	}
	schedule, err := ParseSchedule(taskModel.Spec)
	if err != nil {
		logger.Error("添加任务到调度器失败#", err)
		return false
	}
	task.cron.Schedule(schedule, cron.FuncJob(func() { task.Run(taskModel) }), strconv.Itoa(taskModel.Id))
	return true
}

// NextRunTimes 只向调度器请求一次快照。
func (task *Task) NextRunTimes() map[int]time.Time {
	task.mu.Lock()
	defer task.mu.Unlock()
	if task.cron == nil {
		return nil
	}
	entries := task.cron.Entries()
	times := make(map[int]time.Time, len(entries))
	for _, entry := range entries {
		if id, err := strconv.Atoi(entry.Name); err == nil {
			times[id] = entry.Next
		}
	}
	return times
}

// 停止排队、执行或等待重试中的 SHELL 任务。
func (task *Task) Stop(taskID int, logID int64) bool {
	task.stopMu.Lock()
	defer task.stopMu.Unlock()
	key := runKey{taskID, logID}
	cancel, ok := task.stops[key]
	if ok {
		delete(task.stops, key)
		cancel()
	}
	return ok
}

func (task *Task) Remove(id int) {
	task.mu.Lock()
	defer task.mu.Unlock()
	if task.cron != nil {
		task.cron.RemoveJob(strconv.Itoa(id))
	}
}

// 先关闭新任务入口，再等待已接受的任务及其子任务结束。
func (task *Task) WaitAndExit() {
	task.mu.Lock()
	if task.cron != nil {
		task.cron.Stop()
		task.cron = nil
	}
	task.mu.Unlock()
	task.wg.Wait()
}

func (task *Task) Run(taskModel models.Task) bool {
	task.mu.Lock()
	defer task.mu.Unlock()
	return task.cron != nil && task.start(taskModel)
}

// 调用时需持有 task.mu，或由仍在运行的父任务启动子任务。
func (task *Task) start(taskModel models.Task) bool {
	handler := createHandler(taskModel)
	if handler == nil {
		return false
	}
	task.wg.Go(func() { task.runJob(handler, taskModel) })
	return true
}

type Handler interface {
	Run(ctx context.Context, taskModel models.Task, taskUniqueId int64) (string, error)
}

// HTTP任务
type HTTPHandler struct{}

// http任务执行时间不超过300秒
const HttpExecTimeout = 300

func (h *HTTPHandler) Run(_ context.Context, taskModel models.Task, taskUniqueId int64) (result string, err error) {
	if taskModel.Timeout <= 0 || taskModel.Timeout > HttpExecTimeout {
		taskModel.Timeout = HttpExecTimeout
	}
	var resp httpclient.ResponseWrapper
	if taskModel.HttpMethod == models.TaskHTTPMethodGet {
		resp = httpclient.Get(taskModel.Command, taskModel.Timeout)
	} else {
		url, params, _ := strings.Cut(taskModel.Command, "?")
		resp = httpclient.PostParams(url, params, taskModel.Timeout)
	}
	// 返回状态码非200，均为失败
	if resp.StatusCode != http.StatusOK {
		return resp.Body, fmt.Errorf("HTTP状态码非200-->%d", resp.StatusCode)
	}

	return resp.Body, err
}

// RPC调用执行任务
type RPCHandler struct{}

func (h *RPCHandler) Run(ctx context.Context, taskModel models.Task, taskUniqueId int64) (result string, err error) {
	if len(taskModel.Hosts) == 0 {
		return "任务节点列表为空", errors.New("任务节点列表为空")
	}
	taskRequest := new(pb.TaskRequest)
	taskRequest.Timeout = int32(taskModel.Timeout)
	taskRequest.Command = taskModel.Command
	taskRequest.Id = taskUniqueId
	resultChan := make(chan TaskResult, len(taskModel.Hosts))
	for _, taskHost := range taskModel.Hosts {
		go func(th models.TaskHostDetail) {
			output, err := rpcClient.ExecContext(ctx, th.Name, th.Port, taskRequest)
			errorMessage := ""
			if err != nil {
				errorMessage = err.Error()
			}
			outputMessage := fmt.Sprintf("主机: [%s-%s:%d]\n%s\n%s\n\n",
				th.Alias, th.Name, th.Port, errorMessage, output,
			)
			resultChan <- TaskResult{Err: err, Result: outputMessage}
		}(taskHost)
	}

	var aggregationErr error
	var aggregationResult strings.Builder
	for i := 0; i < len(taskModel.Hosts); i++ {
		taskResult := <-resultChan
		aggregationResult.WriteString(taskResult.Result)
		if taskResult.Err != nil {
			aggregationErr = taskResult.Err
		}
	}

	return aggregationResult.String(), aggregationErr
}

// 创建任务日志
func createTaskLog(taskModel models.Task, status models.Status) (int64, error) {
	taskLogModel := new(models.TaskLog)
	taskLogModel.TaskId = taskModel.Id
	taskLogModel.Name = taskModel.Name
	taskLogModel.Spec = taskModel.Spec
	taskLogModel.Protocol = taskModel.Protocol
	taskLogModel.Command = taskModel.Command
	taskLogModel.Timeout = taskModel.Timeout
	if taskModel.Protocol == models.TaskRPC {
		aggregationHost := ""
		for _, host := range taskModel.Hosts {
			aggregationHost += fmt.Sprintf("%s - %s<br>", host.Alias, host.Name)
		}
		taskLogModel.Hostname = aggregationHost
	}
	taskLogModel.StartTime = time.Now()
	taskLogModel.Status = status
	insertId, err := taskLogModel.Create()

	return insertId, err
}

// 更新任务日志
func updateTaskLog(taskLogId int64, taskResult TaskResult) (int64, error) {
	taskLogModel := new(models.TaskLog)
	var status models.Status
	result := taskResult.Result
	if errors.Is(taskResult.Err, context.Canceled) {
		status = models.Cancel
	} else if taskResult.Err != nil {
		status = models.Failure
	} else {
		status = models.Finish
	}
	return taskLogModel.Update(taskLogId, models.CommonMap{
		"retry_times": taskResult.RetryTimes,
		"status":      status,
		"result":      result,
	})

}

func (task *Task) runJob(handler Handler, taskModel models.Task) {
	if taskModel.Multi == 0 {
		if !task.instances.tryStart(taskModel.Id) {
			createTaskLog(taskModel, models.Cancel)
			return
		}
		defer task.instances.done(taskModel.Id)
	}

	ctx := context.Background()
	var cancel context.CancelFunc
	if taskModel.Protocol == models.TaskRPC {
		ctx, cancel = context.WithCancel(ctx)
		defer cancel()
		// 日志可见后，停止请求须等待取消函数登记完成。
		task.stopMu.Lock()
	}
	logID, err := createTaskLog(taskModel, models.Running)
	key := runKey{taskModel.Id, logID}
	if cancel != nil {
		if err == nil {
			task.stops[key] = cancel
		}
		task.stopMu.Unlock()
	}
	if err != nil {
		logger.Error("任务开始执行#写入任务日志失败-", err)
		return
	}

	var result TaskResult
	select {
	case task.queue <- struct{}{}:
		logger.Infof("开始执行任务#%s", taskModel.Name)
		result = execJob(ctx, handler, taskModel, logID)
		<-task.queue
		logger.Infof("任务完成#%s", taskModel.Name)
	case <-ctx.Done():
	}

	if cancel != nil {
		task.stopMu.Lock()
		delete(task.stops, key)
		task.stopMu.Unlock()
		if ctx.Err() != nil {
			result.Err = ctx.Err()
			result.Result = "手动停止"
		}
	}
	if _, err := updateTaskLog(logID, result); err != nil {
		logger.Error("任务结束#更新任务日志失败-", err)
	}
	if !errors.Is(result.Err, context.Canceled) {
		go SendNotification(taskModel, result)
		task.execDependencyTask(taskModel, result)
	}
}

func createHandler(taskModel models.Task) Handler {
	var handler Handler = nil
	switch taskModel.Protocol {
	case models.TaskHTTP:
		handler = new(HTTPHandler)
	case models.TaskRPC:
		handler = new(RPCHandler)
	}

	return handler
}

// 执行依赖任务, 多个任务并发执行
func (task *Task) execDependencyTask(taskModel models.Task, taskResult TaskResult) {
	// 父任务才能执行子任务
	if taskModel.Level != models.TaskLevelParent {
		return
	}

	// 是否存在子任务
	dependencyTaskId := strings.TrimSpace(taskModel.DependencyTaskId)
	if dependencyTaskId == "" {
		return
	}

	// 父子任务关系为强依赖, 父任务执行失败, 不执行依赖任务
	if taskModel.DependencyStatus == models.TaskDependencyStatusStrong && taskResult.Err != nil {
		logger.Infof("父子任务为强依赖关系, 父任务执行失败, 不运行依赖任务#主任务ID-%d", taskModel.Id)
		return
	}

	// 获取子任务
	model := new(models.Task)
	tasks, err := model.GetDependencyTaskList(dependencyTaskId)
	if err != nil {
		logger.Errorf("获取依赖任务失败#主任务ID-%d#%s", taskModel.Id, err.Error())
		return
	}
	if len(tasks) == 0 {
		logger.Errorf("依赖任务列表为空#主任务ID-%d", taskModel.Id)
	}
	for _, child := range tasks {
		child.Spec = fmt.Sprintf("依赖任务(主任务ID-%d)", taskModel.Id)
		task.start(child)
	}
}

// 发送任务结果通知
func SendNotification(taskModel models.Task, taskResult TaskResult) {
	var statusName string
	// 未开启通知
	if taskModel.NotifyStatus == 0 {
		return
	}
	if taskModel.NotifyStatus == 3 {
		// 关键字匹配通知
		if !strings.Contains(taskResult.Result, taskModel.NotifyKeyword) {
			return
		}
	}
	if taskModel.NotifyStatus == 1 && taskResult.Err == nil {
		// 执行失败才发送通知
		return
	}
	if taskModel.NotifyType != 3 && taskModel.NotifyReceiverId == "" {
		return
	}
	if taskResult.Err != nil {
		statusName = "失败"
	} else {
		statusName = "成功"
	}
	// 发送通知
	msg := notify.Message{
		"task_type":        taskModel.NotifyType,
		"task_receiver_id": taskModel.NotifyReceiverId,
		"name":             taskModel.Name,
		"output":           taskResult.Result,
		"status":           statusName,
		"task_id":          taskModel.Id,
		"remark":           taskModel.Remark,
	}
	notify.Push(msg)
}

// 执行具体任务
func execJob(ctx context.Context, handler Handler, taskModel models.Task, taskUniqueId int64) (result TaskResult) {
	defer func() {
		if err := recover(); err != nil {
			logger.Error("panic#service/task.go:execJob#", err)
			result.Err = fmt.Errorf("任务执行异常: %v", err)
			result.Result = result.Err.Error()
		}
	}()
	for {
		if ctx.Err() != nil {
			result.Err = ctx.Err()
			return result
		}
		result.Result, result.Err = handler.Run(ctx, taskModel, taskUniqueId)
		if result.Err == nil || result.RetryTimes >= taskModel.RetryTimes {
			return result
		}
		nextRetry := result.RetryTimes + 1
		logger.Warnf("任务执行失败#任务id-%d#重试第%d次#错误-%s", taskModel.Id, nextRetry, result.Err)
		delay := time.Duration(taskModel.RetryInterval) * time.Second
		if delay <= 0 {
			// 默认重试间隔时间，每次递增1分钟
			delay = time.Duration(nextRetry) * time.Minute
		}
		select {
		case <-ctx.Done():
			result.Err = ctx.Err()
			return result
		case <-time.After(delay):
			result.RetryTimes = nextRetry
		}
	}
}
