package user

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/go-macaron/binding"
	"github.com/ouqiang/gocron/internal/models"
	"github.com/ouqiang/gocron/internal/modules/app"
	"github.com/ouqiang/gocron/internal/modules/setting"
	"gopkg.in/macaron.v1"
)

func setupUserDB(t *testing.T) *models.User {
	t.Helper()
	s := &setting.Setting{AuthSecret: "test-only-secret"}
	s.Db.Engine = "sqlite3"
	s.Db.Database = filepath.Join(t.TempDir(), "users.db")
	db, err := models.CreateTmpDb(s)
	if err != nil {
		t.Fatal(err)
	}
	oldSettings, oldDB := app.Setting, models.Db
	app.Setting, models.Db = s, db
	t.Cleanup(func() {
		app.Setting, models.Db = oldSettings, oldDB
		db.Close()
	})
	admin := &models.User{Name: "owner", Password: "x", IsAdmin: 1}
	if err := new(models.Migration).InstallAdmin(admin); err != nil {
		t.Fatal(err)
	}
	return admin
}

func userContext(token string, form url.Values) *macaron.Context {
	req := httptest.NewRequest("POST", "/", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Auth-Token", token)
	return &macaron.Context{Req: macaron.Request{Request: req}, Data: make(map[string]interface{})}
}

func checkResponse(t *testing.T, body string, expected int) string {
	t.Helper()
	var response struct {
		Code    int
		Message string
		Data    struct{ Token string }
	}
	if err := json.Unmarshal([]byte(body), &response); err != nil {
		t.Fatal(err)
	}
	if response.Code != expected {
		t.Fatalf("got code %d, want %d: %s", response.Code, expected, response.Message)
	}
	return response.Data.Token
}

func TestPasswordChangeRevokesSession(t *testing.T) {
	admin := setupUserDB(t)
	login := func(password string) string {
		token := checkResponse(t, ValidateLogin(userContext("", url.Values{"username": {"owner"}, "password": {password}})), 0)
		if token == "" {
			t.Fatal("no token returned")
		}
		return token
	}
	checkRevoked := func(token string) {
		ctx := userContext(token, nil)
		if RestoreToken(ctx) == nil || IsLogin(ctx) {
			t.Fatal("old token still valid after password change")
		}
	}
	token := login("x")
	password := " " + strings.Repeat("长", 100) + " "
	ctx := userContext(token, url.Values{"old_password": {"x"}, "new_password": {password}, "confirm_new_password": {password}})
	if err := RestoreToken(ctx); err != nil || !IsAdmin(ctx) || Uid(ctx) != admin.Id {
		t.Fatalf("cannot restore session: %v", err)
	}
	checkResponse(t, UpdateMyPassword(ctx), 0)
	checkRevoked(token)
	token = login(password)
	ctx = userContext(token, url.Values{"new_password": {"y"}, "confirm_new_password": {"y"}})
	ctx.ReplaceAllParams(macaron.Params{":id": strconv.Itoa(admin.Id)})
	checkResponse(t, UpdatePassword(ctx), 0)
	checkRevoked(token)
	if err := RestoreToken(userContext(login("y"), nil)); err != nil {
		t.Fatal(err)
	}
}

func TestUserStoreValidation(t *testing.T) {
	admin := setupUserDB(t)
	ctx := userContext("", nil)
	checkResponse(t, Store(ctx, UserForm{Name: "   ", Password: "x", ConfirmPassword: "x"}), 1)
	checkResponse(t, Store(ctx, UserForm{Id: admin.Id, Name: admin.Name, IsAdmin: 2, Status: 1}), 1)
	checkResponse(t, Store(ctx, UserForm{Id: admin.Id, Name: admin.Name, IsAdmin: 1, Status: 0}), 1)
	checkResponse(t, Store(ctx, UserForm{Id: 999, Name: "not-found", Status: 1}), 1)
}

func TestUserFormStatusAndRole(t *testing.T) {
	setupUserDB(t)
	m := macaron.New()
	m.Post("/", binding.Bind(UserForm{}), Store)
	store := func(values url.Values, want int) {
		t.Helper()
		w := httptest.NewRecorder()
		m.ServeHTTP(w, userContext("", values).Req.Request)
		checkResponse(t, w.Body.String(), want)
	}
	values := url.Values{"name": {"backup"}, "password": {"y"}, "confirm_password": {"y"}, "is_admin": {"1"}, "status": {"0"}}
	store(values, 0)
	user := new(models.User)
	if user.Match("backup", "y") {
		t.Fatal("created a disabled account that could log in")
	}
	values.Set("name", "other")
	values.Set("is_admin", "257")
	store(values, 1)
	values.Set("is_admin", "1")
	values.Del("status")
	store(values, 0)
	if !user.Match("other", "y") || user.IsAdmin != 1 {
		t.Fatal("missing status should default to enabled")
	}

	token, err := generateToken(user)
	if err != nil {
		t.Fatal(err)
	}
	values.Set("id", strconv.Itoa(user.Id))
	values.Set("name", "renamed")
	values.Set("is_admin", "0")
	values.Set("status", "1")
	store(values, 0)
	ctx := userContext(token, nil)
	if err := RestoreToken(ctx); err != nil || !IsLogin(ctx) || IsAdmin(ctx) || Username(ctx) != "renamed" {
		t.Fatalf("session did not reflect the new name and role: %v", err)
	}
	values.Set("status", "0")
	store(values, 0)
	if err := RestoreToken(userContext(token, nil)); err == nil {
		t.Fatal("restored a disabled account")
	}
}
