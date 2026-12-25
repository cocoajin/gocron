package manage

import (
	"strings"

	"github.com/go-macaron/binding"
	"github.com/ouqiang/gocron/internal/models"
	"github.com/ouqiang/gocron/internal/modules/utils"
	"gopkg.in/macaron.v1"
)

func Slack(ctx *macaron.Context) string {
	settingModel := new(models.Setting)
	slack, err := settingModel.Slack()
	jsonResp := utils.JsonResponse{}
	if err != nil {
		return jsonResp.CommonFailure(utils.FailureContent, err)
	}

	return jsonResp.Success(utils.SuccessContent, slack)
}

func UpdateSlack(ctx *macaron.Context) string {
	url := ctx.QueryTrim("url")
	template := ctx.QueryTrim("template")
	settingModel := new(models.Setting)
	err := settingModel.UpdateSlack(url, template)

	return utils.JsonResponseByErr(err)
}

func CreateSlackChannel(ctx *macaron.Context) string {
	channel := ctx.QueryTrim("channel")
	settingModel := new(models.Setting)
	if settingModel.IsChannelExist(channel) {
		jsonResp := utils.JsonResponse{}

		return jsonResp.CommonFailure("Channel已存在")
	}
	_, err := settingModel.CreateChannel(channel)

	return utils.JsonResponseByErr(err)
}

func RemoveSlackChannel(ctx *macaron.Context) string {
	id := ctx.ParamsInt(":id")
	settingModel := new(models.Setting)
	_, err := settingModel.RemoveChannel(id)

	return utils.JsonResponseByErr(err)
}

// endregion

// region 邮件
func Mail(ctx *macaron.Context) string {
	settingModel := new(models.Setting)
	mail, err := settingModel.Mail()
	jsonResp := utils.JsonResponse{}
	if err != nil {
		return jsonResp.CommonFailure(utils.FailureContent, err)
	}

	// 管理页面仅需要知道是否已配置密码。
	return jsonResp.Success("", struct {
		models.Mail
		PasswordSet bool `json:"password_set"`
	}{mail, mail.Password != ""})
}

type MailServerForm struct {
	Host     string `binding:"Required;MaxSize(100)"`
	Port     int    `binding:"Required;Range(1,65535)"`
	User     string `binding:"Required;MaxSize(64);Email"`
	Password string
}

func (MailServerForm) Error(ctx *macaron.Context, errs binding.Errors) {
	if len(errs) != 0 {
		ctx.Write([]byte(new(utils.JsonResponse).CommonFailure("请检查邮件服务器地址、端口和用户名")))
	}
}

func UpdateMail(ctx *macaron.Context, form MailServerForm) string {
	form.Host = strings.TrimSpace(form.Host)
	if form.Host == "" {
		return new(utils.JsonResponse).CommonFailure("请输入邮件服务器地址")
	}
	err := new(models.Setting).UpdateMail(models.Mail{
		Host: form.Host, Port: form.Port, User: form.User, Password: form.Password,
	}, ctx.QueryTrim("template"))
	if err == models.ErrMailPasswordRequired {
		return new(utils.JsonResponse).CommonFailure(err.Error())
	}

	return utils.JsonResponseByErr(err)
}

func CreateMailUser(ctx *macaron.Context) string {
	username := ctx.QueryTrim("username")
	email := ctx.QueryTrim("email")
	settingModel := new(models.Setting)
	if username == "" || email == "" {
		jsonResp := utils.JsonResponse{}

		return jsonResp.CommonFailure("用户名、邮箱均不能为空")
	}
	_, err := settingModel.CreateMailUser(username, email)

	return utils.JsonResponseByErr(err)
}

func RemoveMailUser(ctx *macaron.Context) string {
	id := ctx.ParamsInt(":id")
	settingModel := new(models.Setting)
	_, err := settingModel.RemoveMailUser(id)

	return utils.JsonResponseByErr(err)
}

func WebHook(ctx *macaron.Context) string {
	settingModel := new(models.Setting)
	webHook, err := settingModel.Webhook()
	jsonResp := utils.JsonResponse{}
	if err != nil {
		return jsonResp.CommonFailure(utils.FailureContent, err)
	}

	return jsonResp.Success("", webHook)
}

func UpdateWebHook(ctx *macaron.Context) string {
	url := ctx.QueryTrim("url")
	template := ctx.QueryTrim("template")
	settingModel := new(models.Setting)
	err := settingModel.UpdateWebHook(url, template)

	return utils.JsonResponseByErr(err)
}

// endregion
