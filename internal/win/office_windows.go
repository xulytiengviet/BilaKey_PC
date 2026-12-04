//go:build windows

package win

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"

	"github.com/xulytiengviet/BilaKey_PC/internal/office"
)

const (
	ofRecipient = 600 + iota
	ofTitle
	ofBody
	ofStart
	ofEnd
	ofWeeks
	ofPlace
	ofDraft
	ofSave
	ofStatus
)

func (a *App) showOffice() {
	a.officeHwnd = openTool(a.mainHwnd, a.officeHwnd, classOffice, "Văn phòng · Email, lịch công tác và thời khóa biểu", 680, 600)
}

func saveCalendarFile(hwnd uintptr, data []byte) (string, error) {
	buf := make([]uint16, 32768)
	copy(buf, syscall.StringToUTF16("Lich-cong-tac.ics"))
	filter := utf16.Encode([]rune("Lịch iCalendar (*.ics)\x00*.ics\x00\x00"))
	dialog := openFileName{HwndOwner: hwnd, LpstrFilter: &filter[0], LpstrFile: &buf[0], NMaxFile: uint32(len(buf)), LpstrDefExt: utf16Ptr("ics"), LpstrTitle: utf16Ptr("Lưu sự kiện hoặc thời khóa biểu"), Flags: OFN_PATHMUSTEXIST | OFN_EXPLORER | 0x2 | 0x800}
	dialog.LStructSize = uint32(unsafe.Sizeof(dialog))
	ok, _, _ := comdlg32.NewProc("GetSaveFileNameW").Call(uintptr(unsafe.Pointer(&dialog)))
	if ok == 0 {
		code, _, _ := comdlg32.NewProc("CommDlgExtendedError").Call()
		if code != 0 {
			return "", fmt.Errorf("Hộp thoại lưu lịch: %x", code)
		}
		return "", nil
	}
	path := syscall.UTF16ToString(buf)
	return path, os.WriteFile(path, data, 0o600)
}
func officeEvent(hwnd uintptr) ([]byte, error) {
	const format = "2006-01-02 15:04"
	start, err := time.ParseInLocation(format, strings.TrimSpace(field(hwnd, ofStart)), time.Local)
	if err != nil {
		return nil, fmt.Errorf("Giờ bắt đầu cần có dạng 2026-12-07 08:00.")
	}
	end, err := time.ParseInLocation(format, strings.TrimSpace(field(hwnd, ofEnd)), time.Local)
	if err != nil {
		return nil, fmt.Errorf("Giờ kết thúc cần có dạng 2026-12-07 09:30.")
	}
	weeks, err := strconv.Atoi(strings.TrimSpace(field(hwnd, ofWeeks)))
	if err != nil {
		return nil, fmt.Errorf("Số tuần phải là số nguyên.")
	}
	e := office.Event{Title: field(hwnd, ofTitle), Location: field(hwnd, ofPlace), Description: field(hwnd, ofBody), Start: start, End: end, Weeks: weeks}
	return e.Calendar(time.Now())
}
func officeProc(hwnd uintptr, msg uint32, wp, lp uintptr) uintptr {
	a := currentApp
	switch msg {
	case WM_CREATE:
		label(hwnd, "Tiêu đề thư hoặc sự kiện", 20, 15, 600)
		edit(hwnd, ofTitle, "", 20, 42, 610, 30, ES_AUTOHSCROLL, 240)
		label(hwnd, "Nội dung", 20, 84, 600)
		edit(hwnd, ofBody, "", 20, 111, 610, 91, esMulti|WS_VSCROLL, 16000)
		label(hwnd, "Người nhận email", 20, 216, 350)
		recipient := edit(hwnd, ofRecipient, "", 20, 243, 371, 30, ES_AUTOHSCROLL, 384)
		createDOSButton(hwnd, "Mở thư để gửi", 404, 241, 225, 35, ofDraft)
		label(hwnd, "Bắt đầu (giờ địa phương)", 20, 296, 238)
		label(hwnd, "Kết thúc", 267, 296, 225)
		label(hwnd, "Số tuần", 512, 296, 114)
		start := time.Now().Truncate(time.Hour).Add(time.Hour)
		startCtrl := edit(hwnd, ofStart, start.Format("2006-01-02 15:04"), 20, 322, 232, 30, ES_AUTOHSCROLL, 16)
		endCtrl := edit(hwnd, ofEnd, start.Add(time.Hour).Format("2006-01-02 15:04"), 267, 322, 228, 30, ES_AUTOHSCROLL, 16)
		weeks := edit(hwnd, ofWeeks, "1", 512, 322, 117, 30, ES_AUTOHSCROLL, 3)
		for _, h := range []uintptr{recipient, startCtrl, endCtrl, weeks} {
			a.literalInputs[h] = true
		}
		label(hwnd, "Địa điểm / phòng học", 20, 369, 350)
		edit(hwnd, ofPlace, "", 20, 396, 371, 30, ES_AUTOHSCROLL, 240)
		createDOSButton(hwnd, "Lưu lịch .ics", 404, 392, 225, 38, ofSave)
		createControl(hwnd, "STATIC", "Một tuần tạo một sự kiện. Từ hai tuần trở lên tạo lịch lặp vào cùng thứ và giờ.", 0, 20, 453, 610, 64, ofStatus)
		return 0
	case WM_COMMAND:
		if hiword(wp) == BN_CLICKED {
			switch int(loword(wp)) {
			case ofDraft:
				uri, err := office.MailDraft(field(hwnd, ofRecipient), field(hwnd, ofTitle), field(hwnd, ofBody))
				if err == nil {
					err = openWithWindows(uri)
				}
				if err == nil {
					showText(hwnd, ofStatus, "Đã mở thư nháp. Kiểm tra người nhận và bấm Gửi trong ứng dụng thư.")
				}
				errorBox(hwnd, err)
			case ofSave:
				data, err := officeEvent(hwnd)
				if err == nil {
					var path string
					path, err = saveCalendarFile(hwnd, data)
					if err == nil && path != "" {
						showText(hwnd, ofStatus, "Đã lưu "+path+". Mở tệp trong ứng dụng lịch để nhập.")
					}
				}
				errorBox(hwnd, err)
			}
			return 0
		}
	case WM_DESTROY:
		for _, id := range []int{ofRecipient, ofStart, ofEnd, ofWeeks} {
			delete(a.literalInputs, item(hwnd, id))
		}
		a.officeHwnd = 0
		return 0
	}
	return toolWindowProc(hwnd, msg, wp, lp)
}
