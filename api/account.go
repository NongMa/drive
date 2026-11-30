package api

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// EmailCodeOutcome mirrors POST /api/auth/email-code.
type EmailCodeOutcome struct {
	OK          bool
	Message     string
	Hint        string
	Code        string
	ResendAfter int
	RetryAfter  int
}

type emailCodeResponse struct {
	OK          bool   `json:"ok"`
	Error       string `json:"error"`
	Hint        string `json:"hint"`
	Code        string `json:"code"`
	ResendAfter int    `json:"resendAfter"`
	RetryAfter  int    `json:"retryAfter"`
}

// SendEmailCode requests a 6-digit code for registration or password reset.
func (c *Client) SendEmailCode(email, purpose string) (EmailCodeOutcome, error) {
	var res emailCodeResponse
	status, err := c.postJSON("/api/auth/email-code", map[string]any{
		"email": email, "purpose": purpose,
	}, &res)
	if err != nil {
		return EmailCodeOutcome{}, err
	}
	out := EmailCodeOutcome{
		OK:      status == http.StatusOK && res.OK,
		Message: res.Error, Hint: res.Hint, Code: res.Code,
		ResendAfter: res.ResendAfter, RetryAfter: res.RetryAfter,
	}
	if out.ResendAfter <= 0 {
		out.ResendAfter = 60
	}
	if !out.OK && out.Message == "" {
		out.Message = fmt.Sprintf("发送验证码失败 (%d)", status)
	}
	return out, nil
}

// RegisterOutcome reports the registration result including auto-login.
type RegisterOutcome struct {
	OK        bool
	Message   string
	AutoLogin bool
}

type registerResponse struct {
	ID         string `json:"id"`
	Email      string `json:"email"`
	Name       string `json:"name"`
	LoginToken string `json:"loginToken"`
	AutoLogin  bool   `json:"autoLogin"`
	Message    string `json:"message"`
	Error      string `json:"error"`
}

// Register creates an account with an invite code and email code. When the
// server issues a login ticket the same NextAuth credentials exchange as the
// login page is completed, so the user lands straight in the file browser.
func (c *Client) Register(name, email, password, inviteCode, emailCode string) (RegisterOutcome, error) {
	var res registerResponse
	status, err := c.postJSON("/api/auth/register", map[string]any{
		"name": name, "email": email, "password": password,
		"inviteCode": inviteCode, "emailCode": emailCode,
	}, &res)
	if err != nil {
		return RegisterOutcome{}, err
	}
	if status != http.StatusOK {
		msg := res.Error
		if status == http.StatusConflict {
			msg = "该邮箱已被注册，请直接登录，或使用「忘记密码」重置密码"
		}
		if msg == "" {
			msg = fmt.Sprintf("注册失败 (%d)", status)
		}
		return RegisterOutcome{Message: msg}, nil
	}
	if res.LoginToken == "" {
		msg := res.Message
		if msg == "" {
			msg = "账号已创建，请前往登录页登录"
		}
		return RegisterOutcome{Message: msg}, nil
	}
	if _, err := c.completeLogin(email, password, res.LoginToken); err != nil {
		return RegisterOutcome{Message: "账号已创建，但自动登录失败: " + err.Error()}, nil
	}
	return RegisterOutcome{OK: true, AutoLogin: true}, nil
}

// ResetPassword changes the password using an email code (no old password).
func (c *Client) ResetPassword(email, password, emailCode string) (string, error) {
	var res struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
	}
	status, err := c.postJSON("/api/auth/reset-password", map[string]any{
		"email": email, "password": password, "emailCode": emailCode,
	}, &res)
	if err != nil {
		return "", err
	}
	if status != http.StatusOK || !res.OK {
		if res.Error != "" {
			return res.Error, nil
		}
		return fmt.Sprintf("重置密码失败 (%d)", status), nil
	}
	return "", nil
}

// ChangePassword verifies the current password before setting a new one.
func (c *Client) ChangePassword(oldPassword, newPassword string) (string, error) {
	var res struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
	}
	status, err := c.postJSON("/api/user/password", map[string]any{
		"oldPassword": oldPassword, "newPassword": newPassword,
	}, &res)
	if err != nil {
		return "", err
	}
	if status != http.StatusOK || !res.OK {
		if res.Error != "" {
			return res.Error, nil
		}
		return fmt.Sprintf("修改密码失败 (%d)", status), nil
	}
	return "", nil
}

// UserProfile is the basic account information shown on the profile page.
type UserProfile struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Image     string `json:"image"`
	UpdatedAt string `json:"updatedAt"`
}

func (c *Client) Profile() (UserProfile, error) {
	var p UserProfile
	_, err := c.getJSON("/api/user", &p)
	return p, err
}

// UpdateProfile changes name and/or avatar. Empty image clears the avatar.
func (c *Client) UpdateProfile(name string, image *string) (UserProfile, error) {
	payload := map[string]any{}
	// An empty name means "do not change it" — sending "" would fail the
	// server's 1-40 character validation when only the avatar is updated.
	if strings.TrimSpace(name) != "" {
		payload["name"] = name
	}
	if image != nil {
		payload["image"] = *image
	}
	var p UserProfile
	status, err := c.patchJSON("/api/user", payload, &p)
	if err != nil {
		return UserProfile{}, err
	}
	if status != http.StatusOK {
		return UserProfile{}, fmt.Errorf("更新资料失败 (%d)", status)
	}
	return p, nil
}

type avatarTicket struct {
	Token     string `json:"token"`
	Key       string `json:"key"`
	UploadURL string `json:"uploadUrl"`
	URL       string `json:"url"`
}

// UploadAvatar sends an image to Qiniu and returns its storage key so the
// caller can persist it with UpdateProfile.
func (c *Client) UploadAvatar(path string, onPercent func(int)) (string, error) {
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(path)), ".")
	if ext == "" {
		return "", fmt.Errorf("请选择图片文件")
	}
	var ticket avatarTicket
	status, err := c.postJSON("/api/user/avatar", map[string]any{"ext": ext}, &ticket)
	if err != nil {
		return "", err
	}
	if status != http.StatusOK || ticket.Token == "" || ticket.Key == "" {
		return "", fmt.Errorf("获取头像上传凭证失败 (%d)", status)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	if err := c.UploadToQiniu(ticket.UploadURL, ticket.Token, ticket.Key, filepath.Base(path), data, onPercent); err != nil {
		return "", err
	}
	return ticket.Key, nil
}

// FetchAvatar returns the current user's avatar image bytes (session cookies
// are required for the signed redirect).
func (c *Client) FetchAvatar() ([]byte, error) {
	res, err := c.hc.Get(c.endpoint("/api/user/avatar"))
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode >= 400 {
		return nil, fmt.Errorf("加载头像失败 (%d)", res.StatusCode)
	}
	return io.ReadAll(res.Body)
}

// DiscardAvatar removes an uploaded avatar that was never saved.
func (c *Client) DiscardAvatar(key string) {
	if key == "" {
		return
	}
	_, _ = c.getJSON("/api/user/avatar?key="+url.QueryEscape(key), nil)
}
