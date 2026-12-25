package notify

import (
	"errors"
	"net/textproto"
	"strconv"
	"strings"
	"time"

	"github.com/go-gomail/gomail"
	"github.com/ouqiang/gocron/internal/models"
	"github.com/ouqiang/gocron/internal/modules/logger"
	"github.com/ouqiang/gocron/internal/modules/utils"
)

// @author qiang.ou<qingqianludao@gmail.com>
// @date 2017/5/1-00:19

type Mail struct {
}

func (mail *Mail) Send(msg Message) {
	model := new(models.Setting)
	mailSetting, err := model.Mail()
	if err != nil {
		logger.Error("#mail#从数据库获取mail配置失败", err)
		return
	}
	if mailSetting.Host == "" {
		logger.Error("#mail#Host为空")
		return
	}
	if mailSetting.Port == 0 {
		logger.Error("#mail#Port为空")
		return
	}
	if mailSetting.User == "" {
		logger.Error("#mail#User为空")
		return
	}
	if mailSetting.Password == "" {
		logger.Error("#mail#Password为空")
		return
	}
	toUsers := mail.getActiveMailUsers(mailSetting, msg)
	if len(toUsers) == 0 {
		logger.Error("#mail#没有匹配的收件人")
		return
	}
	body, err := renderTemplate(mailSetting.Template, msg, mailHTML)
	if err != nil {
		logger.Error("#mail#通知模板渲染失败")
		return
	}
	mail.send(mailSetting, toUsers, body)
}

func (mail *Mail) send(mailSetting models.Mail, toUsers []string, body string) {
	body = strings.ReplaceAll(body, "\n", "<br>")
	gomailMessage := gomail.NewMessage()
	gomailMessage.SetHeader("From", mailSetting.User)
	gomailMessage.SetHeader("To", toUsers...)
	gomailMessage.SetHeader("Subject", "gocron-定时任务通知")
	gomailMessage.SetBody("text/html", body)
	mailer := gomail.NewDialer(mailSetting.Host, mailSetting.Port,
		mailSetting.User, mailSetting.Password)
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		err := mailer.DialAndSend(gomailMessage)
		if err == nil {
			return
		}
		// SMTP 永久性错误不重试，服务器返回的出错正文可能含有敏感信息。
		var smtpErr *textproto.Error
		if errors.As(err, &smtpErr) && smtpErr.Code >= 500 {
			logger.Errorf("mail#发送消息失败#SMTP状态码-%d", smtpErr.Code)
			return
		}
		if attempt == maxAttempts {
			logger.Errorf("mail#发送消息失败#错误类型-%T#尝试次数-%d", err, attempt)
			return
		}
		time.Sleep(retryDelay)
	}
}

func (mail *Mail) getActiveMailUsers(mailSetting models.Mail, msg Message) []string {
	taskReceiverIds := strings.Split(msg["task_receiver_id"].(string), ",")
	users := []string{}
	for _, v := range mailSetting.MailUsers {
		if utils.InStringSlice(taskReceiverIds, strconv.Itoa(v.Id)) {
			users = append(users, v.Email)
		}
	}

	return users
}
