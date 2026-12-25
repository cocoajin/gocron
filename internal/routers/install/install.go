package install

import (
	"os"
	"path/filepath"
	"strings"
	"sync"

	macaron "gopkg.in/macaron.v1"

	"github.com/go-macaron/binding"
	"github.com/ouqiang/gocron/internal/models"
	"github.com/ouqiang/gocron/internal/modules/app"
	"github.com/ouqiang/gocron/internal/modules/setting"
	"github.com/ouqiang/gocron/internal/modules/utils"
	"github.com/ouqiang/gocron/internal/service"
	"xorm.io/xorm"
)

// 系统安装

type InstallForm struct {
	DbType               string `binding:"In(sqlite,sqlite3)"`
	AdminUsername        string `binding:"Required;MaxSize(32)"`
	AdminPassword        string `binding:"Required"`
	ConfirmAdminPassword string `binding:"Required"`
	AdminEmail           string `binding:"MaxSize(50)"`
}

func (f InstallForm) Error(ctx *macaron.Context, errs binding.Errors) {
	if len(errs) == 0 {
		return
	}
	json := utils.JsonResponse{}
	content := json.CommonFailure("表单验证失败, 请检测输入")
	ctx.Write([]byte(content))
}

var installMu sync.Mutex

// 安装
func Store(ctx *macaron.Context, form InstallForm) string {
	installMu.Lock()
	defer installMu.Unlock()
	json := utils.JsonResponse{}
	if app.Installed.Load() || app.IsInstalled() {
		return json.CommonFailure("系统已安装!")
	}
	if form.AdminPassword != form.ConfirmAdminPassword {
		return json.CommonFailure("两次输入密码不匹配")
	}
	form.AdminUsername = strings.TrimSpace(form.AdminUsername)
	if form.AdminUsername == "" {
		return json.CommonFailure("请输入用户名")
	}
	if err := writeConfig(); err != nil {
		if os.IsExist(err) {
			return json.CommonFailure("已存在应用配置，请检查原安装目录和安装标记")
		}
		return json.CommonFailure("数据库配置写入文件失败", err)
	}
	// 安装未完成时只移除本次创建的配置，不修改既有数据库和配置。
	committed, lockCreated := false, false
	defer func() {
		if !committed {
			if lockCreated {
				os.Remove(filepath.Join(app.ConfDir, "install.lock"))
			}
			os.Remove(app.AppConfig)
		}
	}()
	config, err := setting.Read(app.AppConfig)
	if err != nil {
		return json.CommonFailure("读取应用配置失败", err)
	}
	db, err := models.CreateTmpDb(config)
	if err != nil {
		return json.CommonFailure("打开 SQLite 数据库失败", err)
	}
	defer func() {
		if !app.Installed.Load() {
			db.Close()
		}
	}()
	models.Db, models.TablePrefix = db, config.Db.Prefix
	admin := &models.User{Name: form.AdminUsername, Password: form.AdminPassword, Email: strings.TrimSpace(form.AdminEmail), IsAdmin: 1}
	// 文件写入失败时回滚数据库，修复目录权限后可直接重试。
	failure := "创建数据库表失败，请检查数据目录"
	_, err = db.Transaction(func(session *xorm.Session) (any, error) {
		if err := new(models.Migration).InstallInSession(session, admin); err != nil {
			return nil, err
		}
		if err := app.UpdateVersionFile(); err != nil {
			failure = "更新版本号文件失败"
			return nil, err
		}
		if err := app.CreateInstallLock(); err != nil {
			failure = "创建文件安装锁失败"
			return nil, err
		}
		lockCreated = true
		return nil, nil
	})
	if err != nil {
		return json.CommonFailure(failure, err)
	}
	committed = true

	app.Setting = config
	service.ServiceTask.Initialize()
	// 调度器就绪后，再允许其他请求读取本次安装的全局配置与数据库连接。
	app.Installed.Store(true)

	return json.Success("安装成功", nil)
}

// 配置写入文件
func writeConfig() error {
	dbConfig := []string{
		"db.engine", "sqlite3",
		"db.database", "data/gocron.db",
		"db.max.idle.conns", "1",
		"db.max.open.conns", "1",
		"allow_ips", "",
		"app.name", "定时任务管理系统", // 应用名称
		"api.key", "",
		"api.secret", "",
		"enable_tls", "false",
		"concurrency.queue", "500",
		"auth_secret", utils.RandAuthToken(),
		"ca_file", "",
		"cert_file", "",
		"key_file", "",
	}

	return setting.Create(dbConfig, app.AppConfig)
}
