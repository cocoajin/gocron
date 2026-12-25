package notify

import (
	"bytes"
	"encoding/json"
	"html/template"
	"net/http"
	texttemplate "text/template"
	"time"

	"github.com/ouqiang/gocron/internal/modules/httpclient"
	"github.com/ouqiang/gocron/internal/modules/logger"
)

type Message map[string]interface{}

var queue = make(chan Message, 100)

func init() {
	go run()
}

// 把消息推入队列
func Push(msg Message) {
	queue <- msg
}

func run() {
	for msg := range queue {
		taskType, ok := msg["task_type"].(int8)
		_, hasReceivers := msg["task_receiver_id"].(string)
		if !ok || !hasReceivers || msg["name"] == nil || msg["output"] == nil || msg["status"] == nil {
			logger.Error("#notify#参数不完整")
			continue
		}
		switch taskType {
		case 1:
			go new(Mail).Send(msg)
		case 2:
			go new(Slack).Send(msg)
		case 3:
			go new(WebHook).Send(msg)
		}
		time.Sleep(time.Second)
	}
}

type templateFormat int

const (
	mailHTML templateFormat = iota
	slackText
	webhookJSON
)

// 邮件保留 HTML 上下文转义，Slack 使用纯文本，Webhook 模板中的字符串占位符自带引号。
func renderTemplate(source string, msg Message, format templateFormat) (string, error) {
	fields := map[string]any{
		"TaskId":   msg["task_id"],
		"TaskName": msg["name"],
		"Status":   msg["status"],
		"Result":   msg["output"],
		"Remark":   msg["remark"],
	}
	var buf bytes.Buffer
	if format == mailHTML {
		tmpl, err := template.New("mail").Parse(source)
		if err != nil {
			return "", err
		}
		if err := tmpl.Execute(&buf, fields); err != nil {
			return "", err
		}
		return buf.String(), nil
	}

	if format == webhookJSON {
		for key, value := range fields {
			if s, ok := value.(string); ok {
				// 仅移除编码器添加的首尾引号，保留 JSON 字符串内的转义。
				encoded, err := json.Marshal(s)
				if err != nil {
					return "", err
				}
				fields[key] = string(encoded[1 : len(encoded)-1])
			}
		}
	}
	tmpl, err := texttemplate.New("notify").Parse(source)
	if err != nil {
		return "", err
	}
	if err := tmpl.Execute(&buf, fields); err != nil {
		return "", err
	}
	return buf.String(), nil
}

const (
	maxAttempts = 3
	retryDelay  = 2 * time.Second
)

// 只重试连接错误、超时、限流和服务端故障，避免成功通知被重复发送。
func sendJSON(channel, url, body string) {
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		status := httpclient.PostJson(url, body, 30).StatusCode
		if status >= 200 && status < 300 {
			return
		}
		retry := status == 0 || status == http.StatusRequestTimeout || status == http.StatusTooManyRequests || status >= 500
		if !retry || attempt == maxAttempts {
			// 响应和错误信息可能包含接收地址、令牌或原始内容。
			logger.Errorf("%s#发送消息失败#HTTP状态码-%d#尝试次数-%d", channel, status, attempt)
			return
		}
		time.Sleep(retryDelay)
	}
}
