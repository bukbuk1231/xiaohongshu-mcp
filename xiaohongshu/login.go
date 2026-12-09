package xiaohongshu

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/pkg/errors"
)

type LoginAction struct {
	page *rod.Page
}

func NewLogin(page *rod.Page) *LoginAction {
	return &LoginAction{page: page}
}

func (a *LoginAction) CheckLoginStatus(ctx context.Context) (bool, error) {
	// 加超时保护：只是查登录态的快速检查，不应无限挂（登录扫码的等待在 Login/WaitForLogin 里）
	pp := a.page.Context(ctx).Timeout(30 * time.Second)
	pp.MustNavigate(webBaseURL() + "/explore").MustWaitLoad()

	time.Sleep(1 * time.Second)

	exists, _, err := pp.Has(`.main-container .user .link-wrapper .channel`)
	if err != nil {
		return false, errors.Wrap(err, "check login status failed")
	}

	if !exists {
		return false, errors.Wrap(err, "login status element not found")
	}

	return true, nil
}

// CurrentUser 当前登录用户的基础信息。
type CurrentUser struct {
	Nickname string `json:"nickname"`
	UserID   string `json:"userId"`
}

// CurrentUser 从当前页面的 __INITIAL_STATE__ 读取登录用户信息。
// 需在 CheckLoginStatus 之后调用：复用已加载的 explore 页，不做额外导航。
func (a *LoginAction) CurrentUser(ctx context.Context) (*CurrentUser, error) {
	pp := a.page.Context(ctx).Timeout(10 * time.Second)

	res, err := pp.Eval(`() => {
		const u = window.__INITIAL_STATE__ && window.__INITIAL_STATE__.user;
		const info = u && u.userInfo && u.userInfo.value !== undefined ? u.userInfo.value : (u && u.userInfo);
		if (!info || info.guest) return "";
		return JSON.stringify({nickname: info.nickname, userId: info.userId || info.user_id});
	}`)
	if err != nil {
		return nil, errors.Wrap(err, "read current user state failed")
	}

	raw := res.Value.String()
	if raw == "" {
		return nil, errors.New("current user not found in page state")
	}

	var user CurrentUser
	if err := json.Unmarshal([]byte(raw), &user); err != nil {
		return nil, errors.Wrap(err, "unmarshal current user failed")
	}

	return &user, nil
}

func (a *LoginAction) Login(ctx context.Context) error {
	pp := a.page.Context(ctx)

	// 导航到小红书首页，这会触发二维码弹窗
	pp.MustNavigate(webBaseURL() + "/explore").MustWaitLoad()

	time.Sleep(2 * time.Second)

	if exists, _, _ := pp.Has(".main-container .user .link-wrapper .channel"); exists {
		return nil
	}

	pp.MustElement(".main-container .user .link-wrapper .channel")

	return nil
}

func (a *LoginAction) FetchQrcodeImage(ctx context.Context) (string, bool, error) {
	pp := a.page.Context(ctx)

	// 导航到小红书首页，这会触发二维码弹窗
	pp.MustNavigate(webBaseURL() + "/explore").MustWaitLoad()

	time.Sleep(2 * time.Second)

	if exists, _, _ := pp.Has(".main-container .user .link-wrapper .channel"); exists {
		return "", true, nil
	}

	// rednote.com 首页不会自动弹出二维码，需点侧边栏登录 -> 手机号或扫码登录 -> 二维码标签。
	if err := ensureQrcodeModalOpen(pp); err != nil {
		return "", false, errors.Wrap(err, "open qrcode modal failed")
	}

	el, err := pp.Timeout(20 * time.Second).Element(".login-container .qrcode-img, .xhs-login-modal .qrcode-img")
	if err != nil {
		return "", false, errors.Wrap(err, "find qrcode img failed")
	}
	src, err := el.Attribute("src")
	if err != nil {
		return "", false, errors.Wrap(err, "get qrcode src failed")
	}
	if src == nil || len(*src) == 0 {
		return "", false, errors.New("qrcode src is empty")
	}

	return *src, false, nil
}

// ensureQrcodeModalOpen 兼容 xiaohongshu.com（自动弹框）与 rednote.com（需依次点击登录、扫码入口和二维码 tab）。
func ensureQrcodeModalOpen(pp *rod.Page) error {
	const qrSelector = ".login-container .qrcode-img, .xhs-login-modal .qrcode-img"
	if exists, _, _ := pp.Has(qrSelector); exists {
		return nil
	}

	// 1. 若未弹登录框，点侧边栏登录按钮
	if hasModal, _, _ := pp.Has(".xhs-login-modal"); !hasModal {
		if hasBtn, btn, _ := pp.Has(".side-bar-component.login-btn, a.login-btn"); hasBtn && btn != nil {
			if err := btn.Click("left", 1); err != nil {
				return err
			}
			time.Sleep(1500 * time.Millisecond)
		}
	}

	if exists, _, _ := pp.Has(qrSelector); exists {
		return nil
	}

	// 2. 海外站先出第三方登录（Google/Apple/手机号或扫码），点「手机号或扫码登录」
	if btns, err := pp.Elements(".xhs-login-modal button"); err == nil {
		for _, b := range btns {
			txt, _ := b.Text()
			low := strings.ToLower(txt)
			if strings.Contains(txt, "扫码") || strings.Contains(low, "qr") || strings.Contains(low, "phone") {
				_ = b.Click("left", 1)
				time.Sleep(1500 * time.Millisecond)
				break
			}
		}
	}

	if exists, _, _ := pp.Has(qrSelector); exists {
		return nil
	}

	// 3. 切到「二维码」tab
	if tabs, err := pp.Elements(".xhs-login-tabs button"); err == nil {
		for _, tab := range tabs {
			txt, _ := tab.Text()
			low := strings.ToLower(txt)
			if strings.Contains(txt, "二维码") || strings.Contains(low, "qr") {
				_ = tab.Click("left", 1)
				time.Sleep(1500 * time.Millisecond)
				break
			}
		}
	}

	return nil
}

func (a *LoginAction) WaitForLogin(ctx context.Context) bool {
	pp := a.page.Context(ctx)
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return false
		case <-ticker.C:
			el, err := pp.Element(".main-container .user .link-wrapper .channel")
			if err == nil && el != nil {
				return true
			}
		}
	}
}
