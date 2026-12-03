package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"nongma-drive/api"
)

func viewTexts(t *testing.T, screen string) []string {
	t.Helper()
	a := &app{screen: screen, base: defaultBaseURL, downloads: map[string]*downloadTask{}, expanded: map[string]bool{}}
	a.setAPI()
	tt := ui.NewTester(a.view, 1100, 760)
	return tt.Texts()
}

func hasAll(texts []string, want ...string) bool {
	set := map[string]bool{}
	for _, x := range texts {
		set[x] = true
	}
	for _, w := range want {
		if !set[w] {
			return false
		}
	}
	return true
}

func TestRegisterAndResetViews(t *testing.T) {
	if got := viewTexts(t, "register"); !hasAll(got, "服务地址", "授权码", "昵称（可选）", "邮箱验证码", "确认密码", "注册", "返回登录") {
		t.Fatalf("register view missing fields: %q", got)
	}
	if got := viewTexts(t, "reset"); !hasAll(got, "服务地址", "邮箱验证码", "新密码", "确认新密码", "重置密码", "返回登录") {
		t.Fatalf("reset view missing fields: %q", got)
	}
}

func TestProfileView(t *testing.T) {
	a := &app{
		screen: "profile", base: defaultBaseURL,
		email: "test@example.com", profileName: "测试用户",
		profile:   api.UserProfile{ID: "1", Name: "测试用户", Email: "test@example.com", Image: "avatars/1/a.jpg"},
		downloads: map[string]*downloadTask{}, expanded: map[string]bool{},
	}
	tt := ui.NewTester(a.view, 1100, 760)
	for _, label := range []string{"个人资料", "移除头像", "昵称", "保存资料", "修改密码", "当前密码", "确认新密码"} {
		if _, ok := tt.Find(label); !ok {
			t.Errorf("profile view missing %q", label)
		}
	}
}

func TestRegisterValidation(t *testing.T) {
	a := &app{base: defaultBaseURL}
	a.doRegister()
	if a.regErr != "请输入授权码" {
		t.Fatalf("empty invite: %q", a.regErr)
	}
	a.inviteCode, a.regEmail, a.regCode = "code", "a@b.com", "123456"
	a.regPass, a.regConfirm = "12345", "12345"
	a.doRegister()
	if a.regErr != "密码长度至少为6位" {
		t.Fatalf("short password: %q", a.regErr)
	}
	a.regPass, a.regConfirm = "123456", "654321"
	a.doRegister()
	if a.regErr != "两次输入的密码不一致" {
		t.Fatalf("mismatch: %q", a.regErr)
	}
}

func TestToastVisibleOnProfile(t *testing.T) {
	a := &app{
		screen: "profile", email: "test@example.com",
		notice: "当前密码不正确", noticeKind: "error", noticeAt: time.Now(),
		profile:   api.UserProfile{ID: "1", Name: "测试用户", Email: "test@example.com"},
		downloads: map[string]*downloadTask{}, expanded: map[string]bool{},
	}
	tt := ui.NewTester(a.view, 1100, 760)
	if _, ok := tt.Find("当前密码不正确"); !ok {
		t.Fatal("toast not visible on profile screen")
	}
}

func TestChangePasswordValidation(t *testing.T) {
	a := &app{}
	a.changePassword()
	if a.passErr != "请输入当前密码" {
		t.Fatalf("empty old password: %q", a.passErr)
	}
	a.passOld = "oldpass"
	a.passNew, a.passConfirm = "12345", "12345"
	a.changePassword()
	if a.passErr != "新密码长度至少为6位" {
		t.Fatalf("short password: %q", a.passErr)
	}
	a.passNew, a.passConfirm = "123456", "654321"
	a.changePassword()
	if a.passErr != "两次输入的新密码不一致" {
		t.Fatalf("mismatch: %q", a.passErr)
	}
}

func TestResetValidation(t *testing.T) {
	a := &app{base: defaultBaseURL}
	a.resetCode = "123456"
	a.resetPass, a.resetConfirm = "12345", "12345"
	a.doResetPassword()
	if a.resetErr != "密码长度至少为6位" {
		t.Fatalf("short password: %q", a.resetErr)
	}
	a.resetPass, a.resetConfirm = "123456", "000000"
	a.doResetPassword()
	if a.resetErr != "两次输入的密码不一致" {
		t.Fatalf("mismatch: %q", a.resetErr)
	}
}

// Every auth flow must refuse to run without a server address and tell the
// user which field to fill, instead of firing a request at an empty base URL.
func TestServerAddressValidation(t *testing.T) {
	a := &app{}
	a.doRegister()
	if a.regErr != "请输入服务地址" {
		t.Fatalf("register: %q", a.regErr)
	}

	b := &app{}
	b.doResetPassword()
	if b.resetErr != "请输入服务地址" {
		t.Fatalf("reset: %q", b.resetErr)
	}

	c := &app{}
	c.doLogin()
	if c.loginError != "请输入服务地址" {
		t.Fatalf("login: %q", c.loginError)
	}

	errMsg := ""
	d := &app{}
	d.requestCode("a@b.com", "register", &errMsg)
	if errMsg != "请输入服务地址" {
		t.Fatalf("code: %q", errMsg)
	}
}
