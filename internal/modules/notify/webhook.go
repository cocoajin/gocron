package notify

import (
	"github.com/ouqiang/gocron/internal/models"
	"github.com/ouqiang/gocron/internal/modules/logger"
)

type WebHook struct{}

func (webHook *WebHook) Send(msg Message) {
	model := new(models.Setting)
	webHookSetting, err := model.Webhook()
	if err != nil {
		logger.Error("#webHook#从数据库获取webHook配置失败", err)
		return
	}
	if webHookSetting.Url == "" {
		logger.Error("#webHook#webhook-url为空")
		return
	}
	content, err := renderTemplate(webHookSetting.Template, msg, webhookJSON)
	if err != nil {
		logger.Error("#webHook#通知模板渲染失败")
		return
	}
	sendJSON("webHook", webHookSetting.Url, content)
}
