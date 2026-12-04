//go:build windows

package win

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"github.com/xulytiengviet/BilaKey_PC/internal/core"
	"github.com/xulytiengviet/BilaKey_PC/internal/deepseek"
	"github.com/xulytiengviet/BilaKey_PC/internal/restore"
)

const (
	classAssistant = "BilaKeyAssistant"
	classServices  = "BilaKeyServices"
	classOffice    = "BilaKeyOffice"
	wmTimer        = 0x0113
	assistantTimer = 2
	harnessTimer   = 3
	esMulti        = 0x0004 | 0x0040 | 0x1000
	esReadOnly     = 0x0800
	emLimitText    = 0x00C5
)

var (
	assistantProcPtr = syscall.NewCallback(assistantProc)
	servicesProcPtr  = syscall.NewCallback(servicesProc)
	officeProcPtr    = syscall.NewCallback(officeProc)
	setTimer         = user32.NewProc("SetTimer")
	killTimer        = user32.NewProc("KillTimer")
	getItem          = user32.NewProc("GetDlgItem")
	isDialogMessage  = user32.NewProc("IsDialogMessageW")
	shellExecute     = shell32.NewProc("ShellExecuteW")
)

type jobResult struct {
	text, note string
	err        error
	done       bool
}
type backgroundJob struct {
	mu     sync.Mutex
	latest jobResult
	cancel context.CancelFunc
}

func launch(ctx context.Context, work func(context.Context, func(string)) (string, string, error)) *backgroundJob {
	child, cancel := context.WithCancel(ctx)
	j := &backgroundJob{cancel: cancel}
	go func() {
		defer cancel()
		update := func(s string) { j.mu.Lock(); j.latest.text = s; j.mu.Unlock() }
		text, note, err := work(child, update)
		j.mu.Lock()
		j.latest = jobResult{text, note, err, true}
		j.mu.Unlock()
	}()
	return j
}
func (j *backgroundJob) snapshot() jobResult { j.mu.Lock(); defer j.mu.Unlock(); return j.latest }

func item(hwnd uintptr, id int) uintptr       { h, _, _ := getItem.Call(hwnd, uintptr(id)); return h }
func field(hwnd uintptr, id int) string       { return getWindowText(item(hwnd, id)) }
func showText(hwnd uintptr, id int, s string) { setWindowText(item(hwnd, id), s) }
func enable(hwnd uintptr, id int, on bool) {
	v := uintptr(0)
	if on {
		v = 1
	}
	procEnableWindow.Call(item(hwnd, id), v)
}
func label(hwnd uintptr, s string, x, y, w int32) {
	createControl(hwnd, "STATIC", s, 0, x, y, w, 24, 0)
}
func edit(hwnd uintptr, id int, text string, x, y, w, h int32, style uint32, limit int) uintptr {
	ctrl := createControl(hwnd, "EDIT", text, style|WS_BORDER|WS_TABSTOP, x, y, w, h, id)
	sendMessage(ctrl, emLimitText, uintptr(limit), 0)
	return ctrl
}
func openTool(parent, existing uintptr, class, title string, w, h int32) uintptr {
	if existing != 0 {
		procShowWindow.Call(existing, SW_SHOW)
		procSetForegroundWindow.Call(existing)
		return existing
	}
	hwnd := createWindow(class, title, WS_OVERLAPPED|WS_CAPTION|WS_SYSMENU|WS_MINIMIZEBOX, 100, 50, w, h, parent, 0)
	if hwnd == 0 {
		messageBox(parent, "BilaKey PC", "Không mở được cửa sổ.", MB_OK|MB_ICONWARNING)
		return 0
	}
	procShowWindow.Call(hwnd, SW_SHOW)
	procUpdateWindow.Call(hwnd)
	return hwnd
}
func openWithWindows(target string) error {
	r, _, _ := shellExecute.Call(0, uintptr(unsafe.Pointer(utf16Ptr("open"))), uintptr(unsafe.Pointer(utf16Ptr(target))), 0, 0, SW_SHOW)
	if r <= 32 {
		return fmt.Errorf("Windows chưa mở được ứng dụng mặc định (mã %d).", r)
	}
	return nil
}
func errorBox(hwnd uintptr, err error) {
	if err != nil {
		messageBox(hwnd, "BilaKey PC", err.Error(), MB_OK|MB_ICONWARNING)
	}
}

const (
	asTask = 400 + iota
	asLang
	asInput
	asResult
	asSubmit
	asStop
	asNew
	asOffice
	asServices
	asStatus
)

type taskChoice struct{ label, action string }

var choices = []taskChoice{
	{"Chat · DeepSeek", deepseek.Chat}, {"Dịch · DeepSeek", deepseek.Translate}, {"Soát chính tả · DeepSeek", deepseek.Proofread},
	{"Khôi phục dấu cả đoạn · cục bộ", "restore"}, {"VNI / Telex / CVNSS4.0 → Unicode", "auto"}, {"CVNSS4.0 → Unicode", "cvnss"}, {"VNI / Telex → Unicode", "vni-telex"},
	{"Unicode → CVNSS4.0", core.MethodCVNSS}, {"Unicode → Telex", core.MethodTelex}, {"Unicode → VNI", core.MethodVNI},
}

type assistantWindow struct {
	hwnd               uintptr
	job                *backgroundJob
	task, input, shown string
	history            []deepseek.Message
}

func (a *App) showAssistant() {
	a.assistant.hwnd = openTool(a.mainHwnd, a.assistant.hwnd, classAssistant, "Trợ lý & văn phòng · BilaKey PC", 790, 660)
}
func assistantTask(hwnd uintptr) string {
	index := int(sendMessage(item(hwnd, asTask), CB_GETCURSEL, 0, 0))
	if index < 0 || index >= len(choices) {
		return choices[0].action
	}
	return choices[index].action
}
func online(task string) bool {
	return task == deepseek.Chat || task == deepseek.Proofread || task == deepseek.Translate
}
func (a *App) setAssistantTask(hwnd uintptr) {
	t := assistantTask(hwnd)
	a.assistant.shown = ""
	enable(hwnd, asLang, t == deepseek.Translate)
	a.literalInputs[item(hwnd, asInput)] = !online(t)
	if online(t) {
		showText(hwnd, asSubmit, "Gửi DeepSeek")
		showText(hwnd, asStatus, "Nút Gửi chuyển nội dung sang DeepSeek bằng khóa đã cấu hình.")
	} else {
		showText(hwnd, asSubmit, "Chuyển cục bộ")
		showText(hwnd, asStatus, "Gõ hoặc dán nguyên văn bản nguồn. Kết quả xuất ở ô bên dưới.")
	}
	result := ""
	if t == deepseek.Chat {
		result = transcript(a.assistant.history)
	}
	showText(hwnd, asResult, result)
}
func transcript(messages []deepseek.Message) string {
	var b strings.Builder
	for _, m := range messages {
		if m.Role == "user" {
			b.WriteString("Bạn\r\n")
		} else {
			b.WriteString("DeepSeek\r\n")
		}
		b.WriteString(windowsLines(m.Content))
		b.WriteString("\r\n\r\n")
	}
	return b.String()
}
func windowsLines(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\n", "\r\n")
}
func (a *App) busyAssistant(hwnd uintptr, busy bool) {
	for _, id := range []int{asTask, asInput, asNew, asSubmit} {
		enable(hwnd, id, !busy)
	}
	enable(hwnd, asLang, !busy && assistantTask(hwnd) == deepseek.Translate)
	enable(hwnd, asStop, busy)
}
func (a *App) submitAssistant(hwnd uintptr) {
	w := &a.assistant
	if w.job != nil {
		return
	}
	input := field(hwnd, asInput)
	if strings.TrimSpace(input) == "" {
		showText(hwnd, asStatus, "Nhập nội dung cần xử lý.")
		return
	}
	task := assistantTask(hwnd)
	lang := field(hwnd, asLang)
	cfg := a.runtimeConfig()
	if online(task) && cfg.ProtectedKey == "" {
		showText(hwnd, asStatus, "Mở Cấu hình, nhập khóa API DeepSeek rồi chọn Lưu.")
		a.showServices()
		return
	}
	history := append([]deepseek.Message(nil), w.history...)
	run := func(ctx context.Context, update func(string)) (string, string, error) {
		if online(task) {
			key, err := unprotectKey(cfg.ProtectedKey)
			if err != nil {
				return "", "", err
			}
			s, err := deepseek.Stream(ctx, key, cfg.DeepSeekModel, task, strings.TrimSpace(lang), input, history, update)
			return s, "Đã nhận câu trả lời.", err
		}
		if task == "restore" {
			model, err := restore.Load()
			if err != nil {
				return "", "", err
			}
			found := model.Restore(input)
			note := "Đã phục hồi dấu theo ngữ cảnh."
			if len(found.Review) > 0 {
				note = "Từ cần xem lại: " + strings.Join(found.Review[:min(10, len(found.Review))], ", ")
			}
			return found.Text, note, nil
		}
		switch task {
		case core.MethodCVNSS, core.MethodTelex, core.MethodVNI:
			return core.EncodeText(input, task), "Đã chuyển sang " + task + ".", nil
		default:
			engine := core.New(task, core.Options{OldToneStyle: cfg.OldToneStyle, SpellCheck: cfg.SpellCheck, AutoRestoreWrongKey: cfg.AutoRestoreWrongKey})
			return engine.TransformText(input), "Đã chuyển sang Unicode NFC.", nil
		}
	}
	w.task, w.input, w.shown = task, input, ""
	w.job = launch(a.lifetime, run)
	a.busyAssistant(hwnd, true)
	if task == deepseek.Chat {
		showText(hwnd, asResult, transcript(history)+"Bạn\r\n"+input)
	} else {
		showText(hwnd, asResult, "")
	}
	showText(hwnd, asStatus, "Đang xử lý…")
	setTimer.Call(hwnd, assistantTimer, 100, 0)
}
func (a *App) finishAssistant(hwnd uintptr) {
	w := &a.assistant
	if w.job == nil {
		return
	}
	r := w.job.snapshot()
	if r.text != "" && w.shown != r.text {
		shown := windowsLines(r.text)
		if w.task == deepseek.Chat {
			shown = transcript(w.history) + "Bạn\r\n" + w.input + "\r\n\r\nDeepSeek\r\n" + shown
		}
		showText(hwnd, asResult, shown)
		w.shown = r.text
		edit := item(hwnd, asResult)
		sendMessage(edit, 0x00B1, ^uintptr(0), ^uintptr(0))
		sendMessage(edit, 0x00B7, 0, 0)
	}
	if !r.done {
		return
	}
	killTimer.Call(hwnd, assistantTimer)
	w.job = nil
	a.busyAssistant(hwnd, false)
	if r.err != nil {
		showText(hwnd, asStatus, r.err.Error())
		return
	}
	if w.task == deepseek.Chat {
		w.history = append(w.history, deepseek.Message{Role: "user", Content: w.input}, deepseek.Message{Role: "assistant", Content: r.text})
		if len(w.history) > 20 {
			w.history = append([]deepseek.Message(nil), w.history[len(w.history)-20:]...)
		}
		showText(hwnd, asInput, "")
		procSetFocus.Call(item(hwnd, asInput))
	}
	showText(hwnd, asStatus, r.note)
}
func (a *App) stopAssistant(hwnd uintptr) {
	w := &a.assistant
	if w.job != nil {
		w.job.cancel()
		w.job = nil
	}
	killTimer.Call(hwnd, assistantTimer)
}
func assistantProc(hwnd uintptr, msg uint32, wp, lp uintptr) uintptr {
	a := currentApp
	switch msg {
	case WM_CREATE:
		label(hwnd, "Tác vụ", 20, 14, 350)
		label(hwnd, "Ngôn ngữ đích", 500, 14, 255)
		combo := createControl(hwnd, "COMBOBOX", "", CBS_DROPDOWNLIST|WS_TABSTOP|WS_VSCROLL, 20, 40, 455, 310, asTask)
		for _, choice := range choices {
			sendMessage(combo, CB_ADDSTRING, 0, uintptr(unsafe.Pointer(utf16Ptr(choice.label))))
		}
		sendMessage(combo, CB_SETCURSEL, 0, 0)
		edit(hwnd, asLang, "Tiếng Anh", 500, 40, 245, 30, ES_AUTOHSCROLL, 80)
		label(hwnd, "Nội dung", 20, 82, 350)
		edit(hwnd, asInput, "", 20, 107, 725, 105, esMulti|WS_VSCROLL, 16000)
		createDOSButton(hwnd, "Gửi DeepSeek", 20, 222, 172, 36, asSubmit)
		createDOSButton(hwnd, "Dừng", 205, 222, 92, 36, asStop)
		createDOSButton(hwnd, "Chat mới", 310, 222, 125, 36, asNew)
		label(hwnd, "Kết quả", 20, 272, 300)
		edit(hwnd, asResult, "", 20, 300, 725, 200, esMulti|esReadOnly|WS_VSCROLL, 1<<20)
		createControl(hwnd, "STATIC", "", 0, 20, 510, 725, 38, asStatus)
		createDOSButton(hwnd, "Email và lịch", 20, 555, 175, 38, asOffice)
		createDOSButton(hwnd, "Cấu hình dịch vụ", 208, 555, 212, 38, asServices)
		a.setAssistantTask(hwnd)
		a.busyAssistant(hwnd, false)
		return 0
	case WM_COMMAND:
		id := int(loword(wp))
		if id == asTask && hiword(wp) == CBN_SELCHANGE {
			a.setAssistantTask(hwnd)
			return 0
		}
		if hiword(wp) == BN_CLICKED {
			switch id {
			case asSubmit:
				a.submitAssistant(hwnd)
			case asStop:
				a.stopAssistant(hwnd)
				a.busyAssistant(hwnd, false)
				showText(hwnd, asStatus, "Đã dừng. Có thể sửa nội dung và gửi lại.")
			case asNew:
				a.assistant.history = nil
				showText(hwnd, asInput, "")
				showText(hwnd, asResult, "")
				sendMessage(item(hwnd, asTask), CB_SETCURSEL, 0, 0)
				a.setAssistantTask(hwnd)
			case asOffice:
				fresh := a.officeHwnd == 0
				a.showOffice()
				if fresh && a.officeHwnd != 0 {
					body := a.assistant.shown
					if body == "" && assistantTask(hwnd) == deepseek.Chat && len(a.assistant.history) > 0 {
						body = a.assistant.history[len(a.assistant.history)-1].Content
					}
					if body == "" {
						body = field(hwnd, asInput)
					}
					showText(a.officeHwnd, ofBody, windowsLines(body))
				}
			case asServices:
				a.showServices()
			}
			return 0
		}
	case wmTimer:
		if wp == assistantTimer {
			a.finishAssistant(hwnd)
			return 0
		}
	case WM_DESTROY:
		a.stopAssistant(hwnd)
		delete(a.literalInputs, item(hwnd, asInput))
		a.assistant = assistantWindow{}
		return 0
	}
	return toolWindowProc(hwnd, msg, wp, lp)
}
func toolWindowProc(hwnd uintptr, msg uint32, wp, lp uintptr) uintptr {
	switch msg {
	case WM_DRAWITEM:
		if currentApp.drawDOSButton(lp) {
			return 1
		}
	case WM_CTLCOLORSTATIC, WM_CTLCOLORBTN, WM_CTLCOLOREDIT, WM_CTLCOLORLISTBOX:
		return currentApp.themeControlColor(msg, wp, lp)
	case WM_CLOSE:
		procDestroyWindow.Call(hwnd)
		return 0
	}
	v, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wp, lp)
	return v
}
