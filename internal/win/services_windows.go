//go:build windows

package win

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/xulytiengviet/BilaKey_PC/internal/harness"
	"github.com/xulytiengviet/BilaKey_PC/internal/settings"
)

const (
	svcKey = 500 + iota
	svcModel
	svcURL
	svcAuto
	svcSave
	svcForget
	svcOpen
	svcStart
	svcStatus
)

func (a *App) showServices() {
	a.serviceHwnd = openTool(a.mainHwnd, a.serviceHwnd, classServices, "Cấu hình DeepSeek và Harness", 645, 540)
}
func (a *App) saveServices(hwnd uintptr) error {
	address, err := harness.Address(field(hwnd, svcURL))
	if err != nil {
		return err
	}
	model := strings.TrimSpace(field(hwnd, svcModel))
	if model == "" {
		return errors.New("Nhập tên mô hình DeepSeek.")
	}
	key := strings.TrimSpace(field(hwnd, svcKey))
	cipher := ""
	if key != "" {
		if strings.ContainsAny(key, " \r\n\t") {
			return errors.New("Khóa API chứa khoảng trắng.")
		}
		cipher, err = protectKey(key)
		if err != nil {
			return fmt.Errorf("Windows DPAPI: %w", err)
		}
	}
	auto := isChecked(item(hwnd, svcAuto))
	if err = a.store.Update(func(cfg *settings.Config) {
		cfg.HarnessURL = address
		cfg.StartHarness = auto
		cfg.DeepSeekModel = model
		if cipher != "" {
			cfg.ProtectedKey = cipher
		}
	}); err != nil {
		return err
	}
	a.runtimeCfg.Store(a.store.Get())
	showText(hwnd, svcKey, "")
	showText(hwnd, svcStatus, "Đã lưu cấu hình.")
	return nil
}
func (a *App) startHarness(open bool) {
	if a.harnessJob != nil {
		return
	}
	a.harnessJob = launch(a.lifetime, func(parent context.Context, update func(string)) (string, string, error) {
		ctx, cancel := context.WithTimeout(parent, 4*time.Minute)
		defer cancel()
		if err := harness.Start(ctx); err != nil {
			return "", "", err
		}
		// Docker can report started before the web application accepts requests.
		client := &http.Client{Timeout: 2 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		ticker := time.NewTicker(500 * time.Millisecond)
		defer ticker.Stop()
		for {
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, harness.LocalURL, nil)
			if err != nil {
				return "", "", err
			}
			resp, err := client.Do(req)
			if err == nil {
				resp.Body.Close()
				if resp.StatusCode >= 200 && resp.StatusCode < 400 {
					address := ""
					if open {
						address = harness.LocalURL
					}
					return address, "Harness đã sẵn sàng tại " + harness.LocalURL, nil
				}
			}
			select {
			case <-ctx.Done():
				return "", "", errors.New("Chưa kết nối được Harness cục bộ. Kiểm tra Docker Desktop và cổng 3000.")
			case <-ticker.C:
			}
		}
	})
	setTimer.Call(a.mainHwnd, harnessTimer, 250, 0)
	if a.serviceHwnd != 0 {
		enable(a.serviceHwnd, svcStart, false)
		showText(a.serviceHwnd, svcStatus, "Docker đang khởi động Harness cục bộ…")
	}
}
func (a *App) finishHarness() {
	if a.harnessJob == nil {
		return
	}
	r := a.harnessJob.snapshot()
	if !r.done {
		return
	}
	killTimer.Call(a.mainHwnd, harnessTimer)
	a.harnessJob = nil
	if r.err == nil && r.text != "" {
		r.err = openWithWindows(r.text)
	}
	status := r.note
	if r.err != nil {
		status = r.err.Error()
	}
	if a.serviceHwnd != 0 {
		enable(a.serviceHwnd, svcStart, true)
		showText(a.serviceHwnd, svcStatus, status)
	} else {
		a.feedback(status)
	}
}
func servicesProc(hwnd uintptr, msg uint32, wp, lp uintptr) uintptr {
	a := currentApp
	switch msg {
	case WM_CREATE:
		cfg := a.runtimeConfig()
		label(hwnd, "Khóa API DeepSeek", 20, 15, 540)
		key := edit(hwnd, svcKey, "", 20, 41, 420, 30, ES_PASSWORD|ES_AUTOHSCROLL, 512)
		createDOSButton(hwnd, "Xóa khóa", 454, 40, 135, 32, svcForget)
		label(hwnd, "Mô hình DeepSeek", 20, 86, 540)
		model := edit(hwnd, svcModel, cfg.DeepSeekModel, 20, 114, 570, 30, ES_AUTOHSCROLL, 128)
		label(hwnd, "Địa chỉ máy chủ Harness", 20, 163, 540)
		address := edit(hwnd, svcURL, cfg.HarnessURL, 20, 192, 570, 30, ES_AUTOHSCROLL, 2048)
		for _, h := range []uintptr{key, model, address} {
			a.literalInputs[h] = true
		}
		checkHandle(hwnd, "Khởi động Harness cục bộ cùng BilaKey (cần Docker Desktop)", 20, 238, 585, svcAuto, cfg.StartHarness)
		createDOSButton(hwnd, "Lưu cấu hình", 20, 284, 170, 38, svcSave)
		createDOSButton(hwnd, "Mở địa chỉ", 201, 284, 150, 38, svcOpen)
		createDOSButton(hwnd, "Chạy Harness cục bộ", 362, 284, 229, 38, svcStart)
		status := "Nhập khóa để bật Chat, Dịch và Soát chính tả."
		if cfg.ProtectedKey != "" {
			status = "Đã lưu khóa cho tài khoản Windows này. Để trống ô khóa nếu chỉ đổi mô hình."
		}
		if a.harnessJob != nil {
			status = "Docker đang khởi động Harness…"
			enable(hwnd, svcStart, false)
		}
		createControl(hwnd, "STATIC", status, 0, 20, 348, 570, 105, svcStatus)
		return 0
	case WM_COMMAND:
		if hiword(wp) == BN_CLICKED {
			switch int(loword(wp)) {
			case svcSave:
				errorBox(hwnd, a.saveServices(hwnd))
			case svcForget:
				err := a.store.Update(func(c *settings.Config) { c.ProtectedKey = "" })
				if err != nil {
					errorBox(hwnd, err)
				} else {
					a.runtimeCfg.Store(a.store.Get())
					showText(hwnd, svcKey, "")
					showText(hwnd, svcStatus, "Đã xóa khóa DeepSeek đã lưu.")
				}
			case svcOpen:
				address, err := harness.Address(field(hwnd, svcURL))
				if err == nil {
					err = openWithWindows(address)
				}
				errorBox(hwnd, err)
			case svcStart:
				a.startHarness(true)
			}
			return 0
		}
	case WM_DESTROY:
		for _, id := range []int{svcKey, svcModel, svcURL} {
			delete(a.literalInputs, item(hwnd, id))
		}
		a.serviceHwnd = 0
		return 0
	}
	return toolWindowProc(hwnd, msg, wp, lp)
}
