package models

import (
	"errors"
	"strings"
	"testing"

	"github.com/ouqiang/gocron/internal/modules/utils"
)

func TestLastActiveAdmin(t *testing.T) {
	openTestDB(t)
	owner := &User{Name: "owner", Password: "x", IsAdmin: 1}
	if err := new(Migration).InstallAdmin(owner); err != nil {
		t.Fatal(err)
	}
	backup := &User{Name: "backup", Password: "y", IsAdmin: 1, Status: Disabled}
	if _, err := backup.Create(); err != nil {
		t.Fatal(err)
	}
	if new(User).Match("backup", "y") {
		t.Fatal("disabled user can log in")
	}

	user := new(User)
	if _, err := user.Delete(owner.Id); err == nil {
		t.Fatal("deleted the last active admin")
	}
	if _, err := user.Disable(owner.Id); err == nil {
		t.Fatal("disabled the last active admin")
	}
	if _, err := user.Update(owner.Id, CommonMap{"name": "changed", "is_admin": 0}); err == nil {
		t.Fatal("demoted the last active admin")
	}
	if err := user.Find(owner.Id); err != nil || user.Name != owner.Name || user.Status != Enabled || user.IsAdmin != 1 {
		t.Fatalf("admin changes were not rolled back: %v", err)
	}
	if _, err := user.Enable(backup.Id); err != nil {
		t.Fatal(err)
	}
	// 两名管理员同时被禁用时，仅允许一次修改成功。
	results := make(chan error, 2)
	for _, id := range []int{owner.Id, backup.Id} {
		go func(id int) {
			_, err := new(User).Disable(id)
			results <- err
		}(id)
	}
	first, second := <-results, <-results
	if !(first == nil && errors.Is(second, ErrLastAdmin) || second == nil && errors.Is(first, ErrLastAdmin)) {
		t.Fatalf("expected one successful change, got %v and %v", first, second)
	}
}

func TestPasswordResetWinsOverStaleChange(t *testing.T) {
	openTestDB(t)
	owner := &User{Name: "owner", Password: "x", IsAdmin: 1}
	if err := new(Migration).InstallAdmin(owner); err != nil {
		t.Fatal(err)
	}
	// 模拟本人验密后、改密写入前，管理员已重置密码。
	current := new(User)
	if !current.Match(owner.Name, "x") {
		t.Fatal("cannot sign in")
	}
	if n, err := new(User).UpdatePassword(owner.Id, "y"); err != nil || n != 1 {
		t.Fatalf("reset failed: %d %v", n, err)
	}
	if n, err := current.UpdateOwnPassword("z"); err != nil || n != 0 {
		t.Fatalf("stale change updated %d rows: %v", n, err)
	}
	if !new(User).Match(owner.Name, "y") {
		t.Fatal("admin reset did not persist")
	}
}

func TestLegacyLoginUpgrade(t *testing.T) {
	openTestDB(t)
	if err := Db.Sync2(&User{}); err != nil {
		t.Fatal(err)
	}
	password := " " + strings.Repeat("中文", 70) + " "
	legacy := &User{Name: "legacy", Email: "legacy@example.test", Salt: "abcd12", Status: Enabled}
	legacy.Password = utils.Md5(password + legacy.Salt)
	if _, err := Db.Insert(legacy); err != nil {
		t.Fatal(err)
	}
	if new(User).Match(legacy.Name, strings.TrimSpace(password)) {
		t.Fatal("password whitespace was ignored")
	}
	if !new(User).Match(legacy.Email, password) {
		t.Fatal("email login failed")
	}
	current := new(User)
	if !current.Match(legacy.Name, password) || !strings.HasPrefix(current.Password, "$argon2id$") || current.Salt != "" {
		t.Fatal("account login after password upgrade failed")
	}
}
