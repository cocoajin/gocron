package host

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ouqiang/gocron/internal/models"
	"github.com/ouqiang/gocron/internal/modules/rpc/proto"
	"github.com/ouqiang/gocron/internal/modules/setting"
)

func TestConnectLocal(t *testing.T) {
	s := new(setting.Setting)
	s.Db.Engine = "sqlite3"
	s.Db.Database = filepath.Join(t.TempDir(), "hosts.db")
	db, err := models.CreateTmpDb(s)
	if err != nil {
		t.Fatal(err)
	}
	oldDB := models.Db
	models.Db = db
	t.Cleanup(func() {
		models.Db = oldDB
		db.Close()
	})
	if err := db.Sync(new(models.Host)); err != nil {
		t.Fatal(err)
	}

	// 用替身模拟远程调用，测试不连接本机已启动的节点。
	probe := func(output string, err error) string {
		return connectLocal(t.Context(), func(ctx context.Context, name string, port int, req *rpc.TaskRequest) (string, error) {
			if ctx != t.Context() || name != "127.0.0.1" || port != 5921 || req.Command != "echo hello" || req.Timeout != 5 {
				t.Error("unexpected local probe")
			}
			return output, err
		})
	}
	check := func(body string, code int) models.Host {
		t.Helper()
		var res struct {
			Code int
			Data models.Host
		}
		if err := json.Unmarshal([]byte(body), &res); err != nil || res.Code != code {
			t.Fatalf("unexpected response %q, want code %d", body, code)
		}
		return res.Data
	}
	offline := errors.New("offline")
	failure := probe("", offline)
	check(failure, 1)
	if !strings.Contains(failure, "gocron-node") {
		t.Error("missing node startup hint")
	}
	check(probe("unexpected", nil), 1)
	if n, err := db.Count(new(models.Host)); err != nil || n != 0 {
		t.Fatalf("failed probe left %d hosts, err %v", n, err)
	}

	results := make(chan string, 8)
	for range cap(results) {
		go func() { results <- probe("hello\r\n", nil) }()
	}
	var id int
	for range cap(results) {
		h := check(<-results, 0)
		if h.Id <= 0 || (id != 0 && h.Id != id) || h.Name != "127.0.0.1" || h.Port != 5921 || h.Alias != "Local" {
			t.Errorf("unexpected local host: %+v", h)
		}
		id = h.Id
	}
	if _, err := new(models.Host).Update(id, models.CommonMap{"alias": "Mac", "remark": "keep"}); err != nil {
		t.Fatal(err)
	}
	check(probe("", offline), 1)
	if h := check(probe("hello\n", nil), 0); h.Id != id || h.Alias != "Mac" || h.Remark != "keep" {
		t.Fatalf("existing host was replaced: %+v", h)
	}
	if _, err := new(models.Host).Update(id, models.CommonMap{"port": 6000}); err != nil {
		t.Fatal(err)
	}
	check(probe("hello\n", nil), 1)
	var hosts []models.Host
	if err := db.Find(&hosts); err != nil || len(hosts) != 1 || hosts[0].Port != 6000 {
		t.Fatalf("existing host port was overwritten or duplicated: %+v, err %v", hosts, err)
	}
}
