package main

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
	"nongma-drive/api"
)

// enterFiles is the shared success path for login, registration and password
// reset: persist the server address and session, then load the file browser.
func (a *app) enterFiles(email string) {
	a.screen = "files"
	a.email = email
	a.captchaID, a.captchaSVG, a.code = "", "", ""
	a.settings.BaseURL = strings.TrimSpace(a.base)
	_ = saveSettings(a.settingsPath, a.settings)
	a.loadAllFolders()
	if err := a.api.SaveSession(a.sessionFile); err != nil {
		a.setError("会话保存失败: " + err.Error())
	}
	a.reloadFirstPage()
	a.loadProfile()
}

func (a *app) requestCode(email, purpose string, errTarget *string) {
	if strings.TrimSpace(a.base) == "" {
		*errTarget = "请输入服务地址"
		return
	}
	if strings.TrimSpace(email) == "" {
		*errTarget = "请输入邮箱"
		return
	}
	a.async(func() {
		out, err := a.api.SendEmailCode(strings.TrimSpace(email), purpose)
		a.win.Update(func() {
			if err != nil {
				*errTarget = "发送验证码失败: " + err.Error()
				return
			}
			if !out.OK {
				msg := out.Message
				if out.Hint != "" {
					msg += "（" + out.Hint + "）"
				}
				*errTarget = msg
				if out.RetryAfter > 0 {
					a.codeSentAt = time.Now().Add(-time.Duration(60-out.RetryAfter) * time.Second)
				}
				return
			}
			a.codeSentAt = time.Now()
			a.codeSentMsg = "验证码已发送，10 分钟内有效"
			*errTarget = ""
		})
	})
}

func codeField(c *ui.Context, code *string, a *app, purpose string, errTarget *string) {
	t := c.Theme()
	ui.Column(c).Gap(4).Children(func() {
		ui.Text(c, "邮箱验证码").FontSize(11).TextColor(t.TextMuted)
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.TextInput(c, code).Placeholder("6 位验证码").Height(36).
				Radius(9).Material(glass.Glass{}).Grow(1)
			label := "发送验证码"
			remaining := 60 - int(time.Since(a.codeSentAt).Seconds())
			disabled := remaining > 0
			if disabled {
				label = fmt.Sprintf("%ds", remaining)
			}
			if ghost(c, label, 36).Disabled(disabled).Clicked() {
				email := a.regEmail
				if purpose == "reset" {
					email = a.resetEmail
				}
				a.requestCode(email, purpose, errTarget)
			}
		})
		if a.codeSentMsg != "" {
			ui.Text(c, a.codeSentMsg).FontSize(10).TextColor(t.TextMuted)
		}
	})
}

func authShell(c *ui.Context, title, subtitle string, body func()) {
	ui.Row(c).Fill().Justify(ui.Center).AlignItems(ui.Center).Padding(16, 24, 24).Children(func() {
		card := panel(c)
		card.Width(380).Padding(20).Gap(8).Children(func() {
			ui.Row(c).Gap(11).AlignItems(ui.Center).Children(func() {
				brandMark(c, 34)
				ui.Column(c).Gap(2).Children(func() {
					ui.Text(c, title).FontSize(19).Bold()
					ui.Text(c, subtitle).FontSize(11).TextColor(c.Theme().TextMuted)
				})
			})
			divider(c)
			body()
		})
	})
}

func errorBox(c *ui.Context, msg string) {
	if msg == "" {
		return
	}
	ui.Box(c).Padding(10, 12).Radius(9).
		Material(glass.Glass{Tint: ui.Hex("#e5484d").Alpha(0.28)}).Children(func() {
		ui.Text(c, msg).FontSize(12).TextColor(ui.Hex("#ff9095"))
	})
}

func (a *app) loginLink(c *ui.Context) {
	if ghost(c, "返回登录", 32).Clicked() {
		a.screen = "login"
		a.loginError, a.regErr, a.resetErr = "", "", ""
		a.codeSentAt, a.codeSentMsg = time.Time{}, ""
	}
}

func (a *app) registerContent(c *ui.Context) {
	authShell(c, "注册账号", "使用授权码和邮箱验证码创建账号", func() {
		field(c, "服务地址", &a.base, "https://your-app.vercel.app", false, func() { a.setBase(a.base) })
		field(c, "授权码", &a.inviteCode, "管理员提供的授权码", false)
		field(c, "昵称（可选）", &a.regName, "你的显示名称", false)
		field(c, "邮箱", &a.regEmail, "name@example.com", false)
		codeField(c, &a.regCode, a, "register", &a.regErr)
		field(c, "密码", &a.regPass, "至少 6 位", true)
		field(c, "确认密码", &a.regConfirm, "再次输入密码", true)
		errorBox(c, a.regErr)
		if primary(c, "注册", 0).FillWidth().Disabled(a.regBusy).Clicked() {
			a.doRegister()
		}
		a.loginLink(c)
	})
}

func (a *app) resetContent(c *ui.Context) {
	authShell(c, "重置密码", "通过邮箱验证码设置新密码", func() {
		if a.resetDone {
			ui.Text(c, "密码已重置，请使用新密码登录").FontSize(12).TextColor(c.Theme().Accent).Justify(ui.Center)
			if primary(c, "返回登录", 0).FillWidth().Clicked() {
				a.screen = "login"
				a.resetDone = false
			}
			return
		}
		field(c, "服务地址", &a.base, "https://your-app.vercel.app", false, func() { a.setBase(a.base) })
		field(c, "邮箱", &a.resetEmail, "name@example.com", false)
		codeField(c, &a.resetCode, a, "reset", &a.resetErr)
		field(c, "新密码", &a.resetPass, "至少 6 位", true)
		field(c, "确认新密码", &a.resetConfirm, "再次输入新密码", true)
		errorBox(c, a.resetErr)
		if primary(c, "重置密码", 0).FillWidth().Disabled(a.resetBusy).Clicked() {
			a.doResetPassword()
		}
		a.loginLink(c)
	})
}

func (a *app) doRegister() {
	if strings.TrimSpace(a.base) == "" {
		a.regErr = "请输入服务地址"
		return
	}
	if strings.TrimSpace(a.inviteCode) == "" {
		a.regErr = "请输入授权码"
		return
	}
	if strings.TrimSpace(a.regEmail) == "" {
		a.regErr = "请输入邮箱"
		return
	}
	if strings.TrimSpace(a.regCode) == "" {
		a.regErr = "请输入邮箱验证码"
		return
	}
	if len(a.regPass) < 6 {
		a.regErr = "密码长度至少为6位"
		return
	}
	if a.regPass != a.regConfirm {
		a.regErr = "两次输入的密码不一致"
		return
	}
	a.regErr, a.regBusy = "", true
	a.async(func() {
		out, err := a.api.Register(
			strings.TrimSpace(a.regName), strings.TrimSpace(a.regEmail),
			a.regPass, strings.TrimSpace(a.inviteCode), strings.TrimSpace(a.regCode),
		)
		a.win.Update(func() {
			a.regBusy = false
			if err != nil {
				a.regErr = "注册失败: " + err.Error()
				return
			}
			if !out.OK {
				a.regErr = out.Message
				return
			}
			a.enterFiles(strings.TrimSpace(a.regEmail))
		})
	})
}

func (a *app) doResetPassword() {
	if strings.TrimSpace(a.base) == "" {
		a.resetErr = "请输入服务地址"
		return
	}
	if strings.TrimSpace(a.resetCode) == "" {
		a.resetErr = "请输入邮箱验证码"
		return
	}
	if len(a.resetPass) < 6 {
		a.resetErr = "密码长度至少为6位"
		return
	}
	if a.resetPass != a.resetConfirm {
		a.resetErr = "两次输入的密码不一致"
		return
	}
	a.resetErr, a.resetBusy = "", true
	a.async(func() {
		msg, err := a.api.ResetPassword(
			strings.TrimSpace(a.resetEmail), a.resetPass, strings.TrimSpace(a.resetCode),
		)
		a.win.Update(func() {
			a.resetBusy = false
			if err != nil {
				a.resetErr = "重置密码失败: " + err.Error()
				return
			}
			if msg != "" {
				a.resetErr = msg
				return
			}
			a.resetDone, a.resetErr = true, ""
		})
	})
}

func (a *app) openProfile() {
	a.screen = "profile"
	a.profileErr, a.profileLoading = "", true
	a.resetEmail, a.resetPass, a.resetConfirm, a.resetCode, a.resetErr = a.email, "", "", "", ""
	a.loadProfile()
}

func (a *app) loadProfile() {
	a.profileLoading = true
	a.async(func() {
		p, err := a.api.Profile()
		var img []byte
		if err == nil && p.Image != "" {
			var cached bool
			img, cached = a.readCachedAvatarBytes(p)
			if !cached {
				img, err = a.api.FetchAvatar()
				if err == nil {
					a.writeAvatarCache(p, img)
				}
			}
		}
		a.win.Update(func() {
			a.profileLoading = false
			if err != nil {
				a.profileErr = "加载个人资料失败: " + err.Error()
				return
			}
			a.profile = p
			a.profileName = p.Name
			a.profileImage = nil
			if len(img) > 0 {
				if decoded, derr := ui.DecodeImage(img); derr == nil {
					a.profileImage = decoded
				}
			}
		})
	})
}

func (a *app) saveProfile() {
	name := strings.TrimSpace(a.profileName)
	if name == "" {
		a.profileErr = "昵称不能为空"
		return
	}
	a.profileErr, a.profileBusy = "", true
	a.async(func() {
		p, err := a.api.UpdateProfile(name, nil)
		a.win.Update(func() {
			a.profileBusy = false
			if err != nil {
				a.profileErr = "保存资料失败: " + err.Error()
				return
			}
			a.profile = p
			a.profileName = p.Name
			a.setSuccess("资料已保存")
		})
	})
}

func (a *app) pickAvatar() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Title:  "选择头像",
		Parent: a.win,
		Filters: []mygo.FileFilter{{
			Name: "图片", Extensions: []string{"png", "jpg", "jpeg", "gif"},
		}},
	})
	if err != nil || len(paths) == 0 {
		return
	}
	path := paths[0]
	data, err := os.ReadFile(path)
	if err != nil {
		a.profileErr = "读取图片失败: " + err.Error()
		return
	}
	original, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		a.profileErr = "不支持的图片格式: " + err.Error()
		return
	}
	bitmap, err := ui.DecodeBitmap(data)
	if err != nil {
		a.profileErr = "解析图片失败: " + err.Error()
		return
	}
	a.cropOriginal, a.cropBitmap, a.cropPath = original, bitmap, path
	a.cropZoom, a.cropLastZoom, a.cropOffset, a.cropErr = 1, 1, ui.Point{}, ""
	a.profileErr, a.cropOpen = "", true
}

// uploadAvatarPath uploads the already-cropped file and saves its key.
func (a *app) uploadAvatarPath(path string) {
	a.profileErr, a.avatarUploading, a.avatarPercent = "", true, 0
	a.async(func() {
		key, err := a.api.UploadAvatar(path, func(pct int) {
			a.win.Update(func() { a.avatarPercent = pct })
		})
		var profile api.UserProfile
		if err == nil {
			profile, err = a.api.UpdateProfile("", &key)
			if err == nil {
				a.win.Update(func() { a.profile = profile })
			}
		}
		if err == nil {
			data, rerr := os.ReadFile(path)
			if rerr == nil {
				a.writeAvatarCache(profile, data)
				a.win.Update(func() {
					if img, derr := ui.DecodeImage(data); derr == nil {
						a.profileImage = img
					}
				})
			}
		}
		a.win.Update(func() {
			a.avatarUploading = false
			if err != nil {
				a.profileErr = "上传头像失败: " + err.Error()
				return
			}
			a.setSuccess("头像已更新")
		})
	})
}

func (a *app) removeAvatar() {
	old := a.profile.Image
	a.profileErr = ""
	a.async(func() {
		empty := ""
		p, err := a.api.UpdateProfile("", &empty)
		if err == nil && strings.HasPrefix(old, "avatars/") {
			a.api.DiscardAvatar(old)
		}
		a.win.Update(func() {
			if err != nil {
				a.profileErr = "移除头像失败: " + err.Error()
				return
			}
			a.profile, a.profileImage = p, nil
			a.clearAvatarCache()
			a.setSuccess("头像已移除")
		})
	})
}

func (a *app) changePassword() {
	if a.passOld == "" {
		a.passErr = "请输入当前密码"
		return
	}
	if len(a.passNew) < 6 {
		a.passErr = "新密码长度至少为6位"
		return
	}
	if a.passNew != a.passConfirm {
		a.passErr = "两次输入的新密码不一致"
		return
	}
	a.passErr, a.passBusy = "", true
	a.async(func() {
		msg, err := a.api.ChangePassword(a.passOld, a.passNew)
		a.win.Update(func() {
			a.passBusy = false
			if err != nil {
				a.passErr = "修改密码失败: " + err.Error()
				return
			}
			if msg != "" {
				a.passErr = msg
				return
			}
			a.passOld, a.passNew, a.passConfirm, a.passErr = "", "", "", ""
			a.setSuccess("密码已修改")
		})
	})
}

func (a *app) profileContent(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Fill().Padding(12, 20, 20).Gap(12).Children(func() {
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			if iconOnlyButton(c, iconChevronLeft, 30).Clicked() {
				a.screen = "files"
			}
			ui.Text(c, "个人资料").FontSize(16).Bold().TextColor(t.Text).Grow(1)
		})
		ui.Row(c).Fill().Justify(ui.Center).AlignItems(ui.Center).Children(func() {
			card := panel(c)
			card.Width(460).Padding(22).Gap(12).Children(func() {
				if a.profileLoading {
					ui.Row(c).Fill().Center().Gap(8).Children(func() {
						ui.Spinner(c)
						ui.Text(c, "加载中…").FontSize(12).TextColor(t.TextMuted)
					})
					return
				}
				// Avatar with a camera badge: clicking the avatar opens the picker.
				ui.Row(c).Gap(14).AlignItems(ui.Center).Children(func() {
					avatar := ui.Box(c).Width(64).Height(64).Radius(32).
						Background(t.Accent.Alpha(0.12)).AlignItems(ui.Center).Justify(ui.Center)
					avatar.Children(func() {
						if a.profileImage != nil {
							ui.Image(c, a.profileImage).Width(64).Height(64).Radius(32).Fit(ui.Contain)
						} else {
							initial := "?"
							if len(a.profile.Email) > 0 {
								initial = strings.ToUpper(a.profile.Email[:1])
							}
							ui.Text(c, initial).FontSize(24).Bold().TextColor(t.AccentText)
						}
						ui.Row(c).Absolute().Bottom(-3).Right(-3).Width(22).Height(22).Radius(11).
							Background(t.Accent).Border(2, t.Surface).
							AlignItems(ui.Center).Justify(ui.Center).Children(func() {
							ui.Icon(c, iconCamera).FontSize(12).TextColor(t.AccentText)
						})
					})
					if avatar.Clicked() {
						a.pickAvatar()
					}
					ui.Column(c).Gap(4).Grow(1).Children(func() {
						ui.Text(c, a.profileName).FontSize(15).Bold()
						ui.Text(c, a.profile.Email).FontSize(11).TextColor(t.TextMuted)
						if a.avatarUploading {
							ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
								progressRing(c, 20, a.avatarPercent)
								ui.Text(c, "上传中…").FontSize(10).TextColor(t.TextMuted)
							})
						}
						if a.profile.Image != "" {
							ui.Row(c).Children(func() {
								if ghost(c, "移除头像", 28).Clicked() {
									a.removeAvatar()
								}
							})
						}
					})
				})
				field(c, "昵称", &a.profileName, "你的显示名称", false)
				if ui.Button(c, "保存资料").Height(34).Radius(9).
					Material(glass.Glass{Tint: t.Accent, Interactive: true}).
					TextColor(t.AccentText).Disabled(a.profileBusy).Clicked() {
					a.saveProfile()
				}
				divider(c)
				ui.Text(c, "修改密码").FontSize(12).Bold()
				field(c, "当前密码", &a.passOld, "请输入当前密码", true)
				field(c, "新密码", &a.passNew, "至少 6 位", true)
				field(c, "确认新密码", &a.passConfirm, "再次输入新密码", true)
				errorBox(c, a.passErr)
				if primary(c, "修改密码", 0).FillWidth().Disabled(a.passBusy).Clicked() {
					a.changePassword()
				}
				errorBox(c, a.profileErr)
			})
		})
	})
}
