package notify

// 发送消息到slack

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/ouqiang/gocron/internal/models"
	"github.com/ouqiang/gocron/internal/modules/logger"
	"github.com/ouqiang/gocron/internal/modules/utils"
)

type Slack struct{}

func (slack *Slack) Send(msg Message) {
	model := new(models.Setting)
	slackSetting, err := model.Slack()
	if err != nil {
		logger.Error("#slack#从数据库获取slack配置失败", err)
		return
	}
	if slackSetting.Url == "" {
		logger.Error("#slack#webhook-url为空")
		return
	}
	if len(slackSetting.Channels) == 0 {
		logger.Error("#slack#channels配置为空")
		return
	}
	channels := slack.getActiveSlackChannels(slackSetting, msg)
	content, err := renderTemplate(slackSetting.Template, msg, slackText)
	if err != nil {
		logger.Error("#slack#通知模板渲染失败")
		return
	}
	for _, channel := range channels {
		sendJSON("slack", slackSetting.Url, slack.format(content, channel))
	}
}

func (slack *Slack) getActiveSlackChannels(slackSetting models.Slack, msg Message) []string {
	taskReceiverIds := strings.Split(msg["task_receiver_id"].(string), ",")
	channels := []string{}
	for _, v := range slackSetting.Channels {
		if utils.InStringSlice(taskReceiverIds, strconv.Itoa(v.Id)) {
			channels = append(channels, v.Name)
		}
	}

	return channels
}

// Slack 只要求转义这三个标记字符，剩余内容由 JSON 编码器处理。
var slackEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

func (slack *Slack) format(content, channel string) string {
	body, _ := json.Marshal(map[string]string{
		"text":     slackEscaper.Replace(content),
		"username": "gocron",
		"channel":  channel,
	})
	return string(body)
}
