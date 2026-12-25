package service

import (
	"context"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jakecoffman/cron"
	"github.com/ouqiang/gocron/internal/models"
	"github.com/ouqiang/gocron/internal/modules/app"
	"github.com/ouqiang/gocron/internal/modules/logger"
	"github.com/ouqiang/gocron/internal/modules/setting"
)

func TestSingleInstanceAtomicClaim(t *testing.T) {
	var instance Instance
	var winners int32
	var wg sync.WaitGroup
	for j := 0; j < 100; j++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if instance.tryStart(42) {
				atomic.AddInt32(&winners, 1)
			}
		}()
	}
	wg.Wait()
	if winners != 1 {
		t.Fatalf("%d simultaneous winners", winners)
	}
	instance.done(42)
	if !instance.tryStart(42) {
		t.Fatal("claim not released")
	}
}

type panicHandler struct{}

func (panicHandler) Run(context.Context, models.Task, int64) (string, error) { panic("test panic") }

func TestPanicIsFailure(t *testing.T) {
	t.Chdir(t.TempDir())
	logger.InitLogger()
	result := execJob(t.Context(), panicHandler{}, models.Task{}, 1)
	if result.Err == nil {
		t.Fatal("panic reported as success")
	}
}

func TestParseSchedule(t *testing.T) {
	for _, spec := range []string{"", "*/0 * * * * *", "0,1-9/+00 * * * * *", "0 * * , * *", "@every 0s", "60 * * * * *"} {
		if _, err := ParseSchedule(spec); err == nil {
			t.Errorf("accepted invalid schedule %q", spec)
		}
	}
	for _, spec := range []string{"@every 30s", "@daily", "0 * * * *", "0,10-50/5 * * * * mon-fri"} {
		if schedule, err := ParseSchedule(spec); err != nil || schedule.Next(time.Now()).IsZero() {
			t.Errorf("rejected valid schedule %q: %v", spec, err)
		}
	}
}

func TestConcurrentScheduleReplacement(t *testing.T) {
	s := &Task{cron: cron.New()}
	s.cron.Start()
	defer s.WaitAndExit()
	job := models.Task{Id: 7, Spec: "@daily", Level: models.TaskLevelParent, Protocol: models.TaskHTTP, Status: models.Enabled}
	var wg sync.WaitGroup
	for range 12 {
		wg.Go(func() {
			for range 20 {
				s.RemoveAndAdd(job)
				if s.NextRunTimes()[job.Id].IsZero() {
					t.Error("missing schedule during replacement")
					return
				}
			}
		})
	}
	wg.Wait()
	if count := len(s.cron.Entries()); count != 1 {
		t.Fatalf("got %d schedules", count)
	}
	job.Status = models.Disabled
	s.RemoveAndAdd(job)
	if len(s.NextRunTimes()) != 0 {
		t.Fatal("disabled task still scheduled")
	}
	s.WaitAndExit()
	if s.Run(job) {
		t.Fatal("task accepted after shutdown")
	}
}

func testScheduler(t *testing.T) *Task {
	t.Helper()
	dir := t.TempDir()
	t.Chdir(dir)
	logger.InitLogger()
	config := &setting.Setting{ConcurrencyQueue: 1}
	config.Db.Engine = "sqlite3"
	config.Db.Database = filepath.Join(dir, "tasks.db")
	db, err := models.CreateTmpDb(config)
	if err != nil {
		t.Fatal(err)
	}
	oldDB, oldConfig := models.Db, app.Setting
	models.Db, app.Setting = db, config
	t.Cleanup(func() {
		db.Close()
		models.Db, app.Setting = oldDB, oldConfig
	})
	if err := db.Sync(new(models.Task), new(models.TaskLog), new(models.TaskHost), new(models.Host)); err != nil {
		t.Fatal(err)
	}
	s := &Task{}
	s.Initialize()
	t.Cleanup(s.WaitAndExit)
	return s
}

func TestStopQueuedTask(t *testing.T) {
	s := testScheduler(t)
	s.queue <- struct{}{}
	defer func() { <-s.queue }()
	job := models.Task{Id: 7, Protocol: models.TaskRPC}
	if !s.Run(job) {
		t.Fatal("task rejected")
	}
	var log models.TaskLog
	deadline := time.Now().Add(3 * time.Second)
	for {
		found, err := models.Db.Where("task_id = ?", job.Id).Get(&log)
		if err != nil {
			t.Fatal(err)
		}
		if found {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("task was not queued")
		}
		time.Sleep(time.Millisecond)
	}
	if s.Stop(job.Id+1, log.Id) || !s.Stop(job.Id, log.Id) || s.Stop(job.Id, log.Id) {
		t.Fatal("stop should match the original task and log exactly once")
	}

	done := make(chan struct{})
	go func() { s.WaitAndExit(); close(done) }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("stopped task blocked shutdown")
	}
	var final models.TaskLog
	if ok, err := models.Db.ID(log.Id).Get(&final); err != nil || !ok || final.Status != models.Cancel {
		t.Fatalf("cancellation not saved: %+v %v", final, err)
	}
}

type failHandler struct {
	attempts chan struct{}
}

func (h failHandler) Run(context.Context, models.Task, int64) (string, error) {
	h.attempts <- struct{}{}
	return "", errors.New("expected failure")
}

func TestStopDuringRetry(t *testing.T) {
	t.Chdir(t.TempDir())
	logger.InitLogger()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	h := failHandler{attempts: make(chan struct{}, 2)}
	done := make(chan TaskResult, 1)
	go func() {
		done <- execJob(ctx, h, models.Task{RetryTimes: 1, RetryInterval: 60}, 1)
	}()
	<-h.attempts
	cancel()
	select {
	case result := <-done:
		if !errors.Is(result.Err, context.Canceled) || result.RetryTimes != 0 || len(h.attempts) != 0 {
			t.Fatalf("unexpected retry result: %+v", result)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("retry delay ignored cancellation")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestShutdownWaitsForDependencies(t *testing.T) {
	s := testScheduler(t)
	child := models.Task{Name: "child", Level: models.TaskLevelChild, Protocol: models.TaskHTTP, Command: "http://example.test/?url=one?two", HttpMethod: models.TaskHttpMethodPost}
	if err := child.SaveWithHosts(nil); err != nil {
		t.Fatal(err)
	}

	transport := http.DefaultTransport
	defer func() { http.DefaultTransport = transport }()
	http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		body, err := io.ReadAll(r.Body)
		if err != nil || string(body) != "url=one?two" {
			t.Errorf("unexpected POST body %q: %v", body, err)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("ok"))}, nil
	})

	// 无可用节点的父任务应失败，弱依赖子任务仍应执行完再退出。
	parent := models.Task{Id: 10, Protocol: models.TaskRPC, Level: models.TaskLevelParent, DependencyStatus: models.TaskDependencyStatusWeak, DependencyTaskId: strconv.Itoa(child.Id)}
	if !s.Run(parent) {
		t.Fatal("task rejected")
	}
	s.WaitAndExit()
	logs, err := new(models.TaskLog).List(nil)
	if err != nil || len(logs) != 2 || logs[0].TaskId != child.Id || logs[0].Status != models.Finish || logs[1].Status != models.Failure {
		t.Fatalf("unexpected logs: %+v %v", logs, err)
	}
}
