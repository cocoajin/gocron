package user

import (
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/ouqiang/gocron/internal/models"
	"github.com/ouqiang/gocron/internal/modules/app"
	"github.com/ouqiang/gocron/internal/modules/logger"
	"github.com/ouqiang/gocron/internal/modules/utils"
	"github.com/ouqiang/gocron/internal/routers/base"
	"gopkg.in/macaron.v1"
)

const tokenDuration = 4 * time.Hour

// UserForm 用户表单
type UserForm struct {
	Id              int
	Name            string `binding:"Required;MaxSize(32)"` // 用户名
	Password        string // 密码
	ConfirmPassword string // 确认密码
	Email           string `binding:"MaxSize(50)"` // 邮箱
	IsAdmin         int    // 是否是管理员 1:管理员 0:普通用户
	Status          int
}

// Index 用户列表页
func Index(ctx *macaron.Context) string {
	queryParams := parseQueryParams(ctx)
	userModel := new(models.User)
	users, err := userModel.List(queryParams)
	if err != nil {
		return new(utils.JsonResponse).CommonFailure(utils.FailureContent, err)
	}
	total, err := userModel.Total()
	if err != nil {
		return new(utils.JsonResponse).CommonFailure(utils.FailureContent, err)
	}

	jsonResp := utils.JsonResponse{}

	return jsonResp.Success(utils.SuccessContent, map[string]interface{}{
		"total": total,
		"data":  users,
	})
}

// 解析查询参数
func parseQueryParams(ctx *macaron.Context) models.CommonMap {
	params := models.CommonMap{}
	base.ParsePageAndPageSize(ctx, params)

	return params
}

// Detail 用户详情
func Detail(ctx *macaron.Context) string {
	userModel := new(models.User)
	id := ctx.ParamsInt(":id")
	err := userModel.Find(id)
	if err != nil {
		return new(utils.JsonResponse).CommonFailure(utils.FailureContent, err)
	}
	jsonResp := utils.JsonResponse{}
	if userModel.Id == 0 {
		return jsonResp.Success(utils.SuccessContent, nil)
	}

	return jsonResp.Success(utils.SuccessContent, userModel)
}

// 保存用户
func Store(ctx *macaron.Context, form UserForm) string {
	form.Name = strings.TrimSpace(form.Name)
	form.Email = strings.TrimSpace(form.Email)
	json := utils.JsonResponse{}
	if form.Name == "" {
		return json.CommonFailure("请输入用户名")
	}
	if form.IsAdmin != 0 && form.IsAdmin != 1 || form.Status != 0 && form.Status != 1 {
		return json.CommonFailure("用户角色或状态无效")
	}
	userModel := models.User{}
	nameExists, err := userModel.UsernameExists(form.Name, form.Id)
	if err != nil {
		return json.CommonFailure(utils.FailureContent, err)
	}
	if nameExists > 0 {
		return json.CommonFailure("用户名已存在")
	}

	emailExists, err := userModel.EmailExists(form.Email, form.Id)
	if err != nil {
		return json.CommonFailure(utils.FailureContent, err)
	}
	if emailExists > 0 {
		return json.CommonFailure("邮箱已存在")
	}

	if form.Id == 0 {
		if form.Password == "" {
			return json.CommonFailure("请输入密码")
		}
		if form.ConfirmPassword == "" {
			return json.CommonFailure("请再次输入密码")
		}
		if form.Password != form.ConfirmPassword {
			return json.CommonFailure("两次密码输入不一致")
		}
		// 兼容未提交状态的旧表单，同时保留显式禁用的选择。
		if ctx.Req.Form != nil && !ctx.Req.Form.Has("status") {
			form.Status = int(models.Enabled)
		}
		userModel.Name = form.Name
		userModel.Email = form.Email
		userModel.Password = form.Password
		userModel.IsAdmin = int8(form.IsAdmin)
		userModel.Status = models.Status(form.Status)

		_, err = userModel.Create()
		if err != nil {
			return json.CommonFailure("添加失败", err)
		}
	} else {
		_, err = userModel.Update(form.Id, models.CommonMap{
			"name":     form.Name,
			"email":    form.Email,
			"status":   form.Status,
			"is_admin": form.IsAdmin,
		})
		if err != nil {
			return userChangeFailure(err)
		}
	}

	return json.Success("保存成功", nil)
}

func userChangeFailure(err error) string {
	json := utils.JsonResponse{}
	if errors.Is(err, models.ErrLastAdmin) || errors.Is(err, models.ErrUserNotFound) {
		return json.CommonFailure(err.Error())
	}
	return json.CommonFailure(utils.FailureContent, err)
}

// 删除用户
func Remove(ctx *macaron.Context) string {
	id := ctx.ParamsInt(":id")
	json := utils.JsonResponse{}

	userModel := new(models.User)
	_, err := userModel.Delete(id)
	if err != nil {
		return userChangeFailure(err)
	}

	return json.Success(utils.SuccessContent, nil)
}

// 激活用户
func Enable(ctx *macaron.Context) string {
	return changeStatus(ctx, models.Enabled)
}

// 禁用用户
func Disable(ctx *macaron.Context) string {
	return changeStatus(ctx, models.Disabled)
}

// 改变用户状态
func changeStatus(ctx *macaron.Context, status models.Status) string {
	id := ctx.ParamsInt(":id")
	json := utils.JsonResponse{}
	userModel := new(models.User)
	_, err := userModel.Update(id, models.CommonMap{
		"status": status,
	})
	if err != nil {
		return userChangeFailure(err)
	}

	return json.Success(utils.SuccessContent, nil)
}

// UpdatePassword 更新密码
func UpdatePassword(ctx *macaron.Context) string {
	id := ctx.ParamsInt(":id")
	newPassword := ctx.Query("new_password")
	confirmNewPassword := ctx.Query("confirm_new_password")
	json := utils.JsonResponse{}
	if newPassword == "" || confirmNewPassword == "" {
		return json.CommonFailure("请输入密码")
	}
	if newPassword != confirmNewPassword {
		return json.CommonFailure("两次输入密码不一致")
	}
	userModel := new(models.User)
	n, err := userModel.UpdatePassword(id, newPassword)
	if err != nil || n != 1 {
		return json.CommonFailure("修改失败")
	}

	return json.Success("修改成功", nil)
}

// UpdateMyPassword 更新我的密码
func UpdateMyPassword(ctx *macaron.Context) string {
	oldPassword := ctx.Query("old_password")
	newPassword := ctx.Query("new_password")
	confirmNewPassword := ctx.Query("confirm_new_password")
	json := utils.JsonResponse{}
	if oldPassword == "" || newPassword == "" || confirmNewPassword == "" {
		return json.CommonFailure("原密码和新密码均不能为空")
	}
	if newPassword != confirmNewPassword {
		return json.CommonFailure("两次输入密码不一致")
	}
	if oldPassword == newPassword {
		return json.CommonFailure("原密码与新密码不能相同")
	}
	userModel := new(models.User)
	if !userModel.Match(Username(ctx), oldPassword) || userModel.Id != Uid(ctx) {
		return json.CommonFailure("原密码输入错误")
	}
	n, err := userModel.UpdateOwnPassword(newPassword)
	if err != nil || n != 1 {
		return json.CommonFailure("修改失败")
	}

	return json.Success("修改成功", nil)
}

// ValidateLogin 验证用户登录
func ValidateLogin(ctx *macaron.Context) string {
	username := ctx.QueryTrim("username")
	password := ctx.Query("password")
	json := utils.JsonResponse{}
	if username == "" || password == "" {
		return json.CommonFailure("用户名、密码不能为空")
	}
	userModel := new(models.User)
	if !userModel.Match(username, password) {
		return json.CommonFailure("用户名或密码错误")
	}
	return StartSession(ctx, userModel, utils.SuccessContent)
}

// StartSession 仅接受已验证或刚创建的用户，首次安装和普通登录共用会话与登录记录。
func StartSession(ctx *macaron.Context, userModel *models.User, message string) string {
	json := utils.JsonResponse{}
	token, err := generateToken(userModel)
	if err != nil {
		logger.Errorf("生成jwt失败: %s", err)
		return json.Failure(utils.AuthError, "认证失败")
	}
	loginLogModel := new(models.LoginLog)
	loginLogModel.Username = userModel.Name
	loginLogModel.Ip = ctx.RemoteAddr()
	if _, err := loginLogModel.Create(); err != nil {
		logger.Error("记录用户登录日志失败", err)
	}

	return json.Success(message, map[string]interface{}{
		"token":    token,
		"uid":      userModel.Id,
		"username": userModel.Name,
		"is_admin": userModel.IsAdmin,
	})
}

// Username 获取session中的用户名
func Username(ctx *macaron.Context) string {
	usernameInterface, ok := ctx.Data["username"]
	if !ok {
		return ""
	}
	if username, ok := usernameInterface.(string); ok {
		return username
	} else {
		return ""
	}
}

// Uid 获取session中的Uid
func Uid(ctx *macaron.Context) int {
	uidInterface, ok := ctx.Data["uid"]
	if !ok {
		return 0
	}
	if uid, ok := uidInterface.(int); ok {
		return uid
	} else {
		return 0
	}
}

// IsLogin 判断用户是否已登录
func IsLogin(ctx *macaron.Context) bool {
	return Uid(ctx) > 0
}

// IsAdmin 判断当前用户是否是管理员
func IsAdmin(ctx *macaron.Context) bool {
	isAdmin, ok := ctx.Data["is_admin"]
	if !ok {
		return false
	}
	if v, ok := isAdmin.(int); ok {
		return v == 1
	} else {
		return false
	}
}

type sessionClaims struct {
	jwt.RegisteredClaims
	UID        int    `json:"uid"`
	Username   string `json:"username"`
	IsAdmin    int8   `json:"is_admin"`
	Credential []byte `json:"credential"`
}

// 将会话绑定到本次密码设置，令牌中不存放密码哈希。
func credentialTag(user *models.User) []byte {
	mac := hmac.New(sha256.New, []byte(app.Setting.AuthSecret))
	mac.Write([]byte("gocron/session/" + user.Password))
	return mac.Sum(nil)
}

// 生成jwt
func generateToken(user *models.User) (string, error) {
	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, sessionClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(tokenDuration)),
			IssuedAt:  jwt.NewNumericDate(now),
			Issuer:    "gocron",
		},
		UID:        user.Id,
		Username:   user.Name,
		IsAdmin:    user.IsAdmin,
		Credential: credentialTag(user),
	})
	return token.SignedString([]byte(app.Setting.AuthSecret))
}

// 还原jwt
func RestoreToken(ctx *macaron.Context) error {
	authToken := ctx.Req.Header.Get("Auth-Token")
	if authToken == "" {
		return nil
	}
	claims := new(sessionClaims)
	token, err := jwt.ParseWithClaims(authToken, claims, func(*jwt.Token) (interface{}, error) {
		return []byte(app.Setting.AuthSecret), nil
	}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer("gocron"), jwt.WithExpirationRequired())
	if err != nil {
		return err
	}

	if !token.Valid || claims.UID <= 0 {
		return errors.New("invalid claims")
	}
	// 以数据库中的账号状态、名称和权限为准。
	current := new(models.User)
	if err := current.Find(claims.UID); err != nil {
		return err
	}
	if current.Id == 0 || current.Status != models.Enabled {
		return errors.New("account disabled")
	}
	if !hmac.Equal(claims.Credential, credentialTag(current)) {
		return errors.New("session expired")
	}
	ctx.Data["uid"] = current.Id
	ctx.Data["username"] = current.Name
	ctx.Data["is_admin"] = int(current.IsAdmin)

	return nil
}
