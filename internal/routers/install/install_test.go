package install

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-macaron/binding"
	"github.com/ouqiang/gocron/internal/models"
	"github.com/ouqiang/gocron/internal/modules/app"
	"github.com/ouqiang/gocron/internal/modules/setting"
	"github.com/ouqiang/gocron/internal/routers/user"
	"github.com/ouqiang/gocron/internal/service"
	"gopkg.in/ini.v1"
	"gopkg.in/macaron.v1"
)

type sessionResponse struct {
	Code    int
	Message string
	Data    struct {
		Token    string
		UID      int
		Username string
		IsAdmin  int `json:"is_admin"`
	}
}

func setupInstall(t *testing.T) *macaron.Macaron {
	t.Helper()
	t.Setenv("GOCRON_DATA_DIR", t.TempDir())
	app.InitEnv("2.1.0")
	t.Cleanup(func() {
		service.ServiceTask.WaitAndExit()
		service.ServiceTask = service.Task{}
		if models.Db != nil {
			models.Db.Close()
			models.Db = nil
		}
		app.Setting = nil
		app.Installed.Store(false)
	})
	m := macaron.New()
	m.Post("/install/store", binding.Bind(InstallForm{}), Store)
	m.Post("/user/login", user.ValidateLogin)
	return m
}

func postForm(t *testing.T, m *macaron.Macaron, path string, values url.Values, code int) sessionResponse {
	t.Helper()
	req := httptest.NewRequest("POST", path, strings.NewReader(values.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	m.ServeHTTP(w, req)
	var res sessionResponse
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if res.Code != code {
		t.Fatalf("%s got code %d, want %d: %s", path, res.Code, code, res.Message)
	}
	return res
}

func TestInstallAndLogin(t *testing.T) {
	for _, tc := range []struct {
		name, password string
	}{
		{"short", "x"},
		{"long", " " + strings.Repeat("长", 100) + " "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := setupInstall(t)
			form := url.Values{"admin_username": {" owner "}, "admin_password": {tc.password}}
			res := postForm(t, m, "/install/store", form, 0)
			if !app.Installed.Load() || !app.IsInstalled() || res.Data.UID < 1 || res.Data.Username != "owner" || res.Data.IsAdmin != 1 {
				t.Fatal("installation did not return an administrator")
			}
			if _, err := os.Stat(filepath.Join(app.AppDir, "data", "gocron.db")); err != nil {
				t.Fatal(err)
			}
			postForm(t, m, "/install/store", form, 1)
			file, err := ini.Load(app.AppConfig)
			if err != nil || len(file.Section(setting.DefaultSection).Keys()) != 2 {
				t.Fatalf("expected a minimal configuration: %v", err)
			}
			config, err := setting.Read(app.AppConfig)
			if err != nil || config.Db.Engine != "sqlite3" || config.Db.Database != "data/gocron.db" ||
				config.AuthSecret == "" || config.AuthSecret != app.Setting.AuthSecret || config.ConcurrencyQueue != 500 {
				t.Fatalf("unexpected configuration after reload: %v", err)
			}
			req := httptest.NewRequest("GET", "/", nil)
			req.Header.Set("Auth-Token", res.Data.Token)
			ctx := &macaron.Context{Req: macaron.Request{Request: req}, Data: make(map[string]interface{})}
			if err := user.RestoreToken(ctx); err != nil || !user.IsAdmin(ctx) || user.Uid(ctx) != res.Data.UID || user.Username(ctx) != "owner" {
				t.Fatalf("cannot use installation token: %v", err)
			}
			account := new(models.User)
			if err := account.Find(res.Data.UID); err != nil || account.Email != "" || account.Password == tc.password {
				t.Fatalf("unexpected administrator record: %v", err)
			}
			login := postForm(t, m, "/user/login", url.Values{"username": {"owner"}, "password": {tc.password}}, 0)
			if login.Data.Token == "" || login.Data.UID != res.Data.UID || login.Data.IsAdmin != 1 || login.Data.Username != "owner" {
				t.Fatal("login did not return the installed administrator")
			}
			if count, err := models.Db.Count(new(models.LoginLog)); err != nil || count != 2 {
				t.Fatalf("expected two login records, got %d: %v", count, err)
			}
		})
	}
}

func TestInvalidInstall(t *testing.T) {
	m := setupInstall(t)
	for _, invalid := range []url.Values{
		{"admin_username": {" "}, "admin_password": {"x"}},
		{"admin_username": {"owner"}, "admin_password": {""}},
	} {
		postForm(t, m, "/install/store", invalid, 1)
	}
	if _, err := os.Stat(app.AppConfig); !os.IsNotExist(err) || app.Installed.Load() || app.IsInstalled() {
		t.Fatal("invalid input created configuration or installation lock")
	}
}

func TestInstallProtectsExistingData(t *testing.T) {
	m := setupInstall(t)
	form := url.Values{"admin_username": {"replacement"}, "admin_password": {"x"}}
	// 模拟缺失安装标记的旧配置，以及配置文件丢失但数据库仍保留的场景。
	if err := setting.Create([]string{"auth_secret", "keep"}, app.AppConfig); err != nil {
		t.Fatal(err)
	}
	postForm(t, m, "/install/store", form, 1)
	config, err := setting.Read(app.AppConfig)
	if err != nil || config.AuthSecret != "keep" {
		t.Fatalf("existing config changed: %v", err)
	}
	if err := os.Remove(app.AppConfig); err != nil {
		t.Fatal(err)
	}
	db, err := models.CreateTmpDb(config)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Sync(new(models.User)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Insert(&models.User{Name: "existing"}); err != nil {
		t.Fatal(err)
	}
	postForm(t, m, "/install/store", form, 1)
	var users []models.User
	if err := db.Find(&users); err != nil || len(users) != 1 || users[0].Name != "existing" {
		t.Fatalf("existing database changed: %v", err)
	}
	if _, err := os.Stat(app.AppConfig); !os.IsNotExist(err) || app.Installed.Load() || app.IsInstalled() || models.Db != nil {
		t.Fatal("failed installation left partial state")
	}
}
