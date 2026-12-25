package models

import (
	"crypto/subtle"
	"errors"
	"strings"
	"time"

	"github.com/ouqiang/gocron/internal/modules/utils"
	"xorm.io/xorm"
)

var (
	ErrLastAdmin    = errors.New("请至少保留一名启用的管理员")
	ErrUserNotFound = errors.New("用户不存在")
)

// 用户model
type User struct {
	Id        int       `json:"id" xorm:"pk autoincr notnull "`
	Name      string    `json:"name" xorm:"varchar(32) notnull unique"`       // 用户名
	Password  string    `json:"-" xorm:"varchar(255) notnull "`               // 密码
	Salt      string    `json:"-" xorm:"char(6) notnull "`                    // 密码盐值
	Email     string    `json:"email" xorm:"varchar(50) notnull default '' "` // 邮箱
	Created   time.Time `json:"created" xorm:"datetime notnull created"`
	Updated   time.Time `json:"updated" xorm:"datetime updated"`
	IsAdmin   int8      `json:"is_admin" xorm:"tinyint notnull default 0"` // 是否是管理员 1:管理员 0:普通用户
	Status    Status    `json:"status" xorm:"tinyint notnull default 1"`   // 1: 正常 0:禁用
	BaseModel `json:"-" xorm:"-"`
}

// 新增
func (user *User) Create() (insertId int, err error) {
	user.Salt = ""
	user.Password, err = hashPassword(user.Password)
	if err != nil {
		return 0, err
	}

	_, err = Db.Insert(user)
	if err == nil {
		insertId = user.Id
	}

	return
}

// 更新
func (user *User) Update(id int, data CommonMap) (int64, error) {
	return changeUser(func(session *xorm.Session) (int64, error) {
		return session.Table(user).ID(id).Update(data)
	})
}

// 编辑、停用和删除共用事务检查，避免并发修改让所有管理员失去访问权限。
func changeUser(change func(*xorm.Session) (int64, error)) (int64, error) {
	session := Db.NewSession()
	defer session.Close()
	if err := session.Begin(); err != nil {
		return 0, err
	}
	defer session.Rollback()
	n, err := change(session)
	if err != nil {
		return 0, err
	}
	if n == 0 {
		return 0, ErrUserNotFound
	}
	active, err := session.Where("is_admin = ? AND status = ?", 1, Enabled).Exist(new(User))
	if err != nil {
		return 0, err
	}
	if !active {
		return 0, ErrLastAdmin
	}
	return n, session.Commit()
}

func (user *User) UpdatePassword(id int, password string) (int64, error) {
	return updatePassword(id, password, "")
}

// 本人改密时，确保验密后没有其他请求重置密码。
func (user *User) UpdateOwnPassword(password string) (int64, error) {
	if user.Id <= 0 || user.Password == "" {
		return 0, ErrUserNotFound
	}
	return updatePassword(user.Id, password, user.Password)
}

func updatePassword(id int, password string, previousHash string) (int64, error) {
	safePassword, err := hashPassword(password)
	if err != nil {
		return 0, err
	}
	session := Db.Table(new(User)).ID(id)
	if previousHash != "" {
		session = session.Where("password = ? AND status = ?", previousHash, Enabled)
	}
	return session.Update(CommonMap{"password": safePassword, "salt": ""})
}

// 删除
func (user *User) Delete(id int) (int64, error) {
	return changeUser(func(session *xorm.Session) (int64, error) {
		return session.ID(id).Delete(new(User))
	})
}

// 禁用
func (user *User) Disable(id int) (int64, error) {
	return user.Update(id, CommonMap{"status": Disabled})
}

// 激活
func (user *User) Enable(id int) (int64, error) {
	return user.Update(id, CommonMap{"status": Enabled})
}

// 验证用户名和密码
func (user *User) Match(username, password string) bool {
	found, err := Db.Where("name = ? AND status = ?", username, Enabled).Get(user)
	if err != nil {
		return false
	}
	if !found && username != "" {
		found, err = Db.Where("email = ? AND status = ?", username, Enabled).Get(user)
	}
	if err != nil || !found {
		return false
	}
	if strings.HasPrefix(user.Password, "$argon2id$") {
		return verifyPassword(password, user.Password)
	}
	// 旧账号首次成功登录后自动升级密码哈希。
	legacy := utils.Md5(password + user.Salt)
	if len(user.Password) != 32 || subtle.ConstantTimeCompare([]byte(legacy), []byte(user.Password)) != 1 {
		return false
	}
	hash, err := hashPassword(password)
	if err != nil {
		return false
	}
	changed, err := Db.Table(user).Where("id = ? AND password = ?", user.Id, user.Password).Update(CommonMap{"password": hash, "salt": ""})
	if err != nil || changed != 1 {
		return false
	}
	user.Password, user.Salt = hash, ""
	return true
}

// 获取用户详情
func (user *User) Find(id int) error {
	_, err := Db.ID(id).Get(user)

	return err
}

// 用户名是否存在
func (user *User) UsernameExists(username string, uid int) (int64, error) {
	if uid > 0 {
		return Db.Where("name = ? AND id != ?", username, uid).Count(user)
	}

	return Db.Where("name = ?", username).Count(user)
}

// 邮箱地址是否存在
func (user *User) EmailExists(email string, uid int) (int64, error) {
	if email == "" {
		return 0, nil
	}
	if uid > 0 {
		return Db.Where("email = ? AND id != ?", email, uid).Count(user)
	}

	return Db.Where("email = ?", email).Count(user)
}

func (user *User) List(params CommonMap) ([]User, error) {
	user.parsePageAndPageSize(params)
	list := make([]User, 0)
	err := Db.Desc("id").Limit(user.PageSize, user.pageLimitOffset()).Find(&list)

	return list, err
}

func (user *User) Total() (int64, error) {
	return Db.Count(user)
}
