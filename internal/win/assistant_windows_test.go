//go:build windows

package win

import (
	"context"
	"runtime"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/xulytiengviet/BilaKey_PC/internal/settings"
)

func TestDPAPIRoundTrip(t *testing.T) {
	const key = "local-test-only-not-an-api-key"
	protected, err := protectKey(key)
	if err != nil {
		t.Fatal(err)
	}
	if protected == key || strings.Contains(protected, key) {
		t.Fatal("cleartext persisted")
	}
	got, err := unprotectKey(protected)
	if err != nil || got != key {
		t.Fatal("could not recover fixture", err)
	}
	if _, err := unprotectKey("broken"); err == nil {
		t.Fatal("invalid protected key accepted")
	}
}

func TestNativeWorkspace(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	t.Setenv("AppData", t.TempDir())
	store, err := settings.Open()
	if err != nil {
		t.Fatal(err)
	}
	app, err := NewApp(store)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { app.shutdown(); currentApp = nil }()
	wantSize := uintptr(40)
	if unsafe.Sizeof(uintptr(0)) == 4 {
		wantSize = 28
	}
	if size := unsafe.Sizeof(input{}); size != wantSize {
		t.Fatalf("SendInput ABI %d, want %d", size, wantSize)
	}
	if err = app.registerClasses(); err != nil {
		t.Fatal(err)
	}
	if err = app.createMainWindow(); err != nil {
		t.Fatal(err)
	}
	defer procDestroyWindow.Call(app.mainHwnd)
	app.showAssistant()
	h := app.assistant.hwnd
	if h == 0 || item(h, asInput) == 0 {
		t.Fatal("missing assistant edit control")
	}
	selectTask := func(task string) {
		for i, c := range choices {
			if c.action == task {
				sendMessage(item(h, asTask), CB_SETCURSEL, uintptr(i), 0)
				sendMessage(h, WM_COMMAND, uintptr(asTask|CBN_SELCHANGE<<16), 0)
				return
			}
		}
		t.Fatal("unknown task", task)
	}
	for _, tc := range []struct{ task, in, want string }{{"auto", "tieengs viet65 qyl", "tiếng việt quỳ"}, {"restore", "Hom nay troi dep qua", "Hôm nay trời đẹp quá"}} {
		selectTask(tc.task)
		showText(h, asInput, tc.in)
		sendMessage(h, WM_COMMAND, asSubmit, 0)
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		for app.assistant.job != nil && ctx.Err() == nil {
			app.finishAssistant(h)
			time.Sleep(time.Millisecond)
		}
		cancel()
		if got := field(h, asResult); got != tc.want {
			t.Fatalf("%s: %q", tc.task, got)
		}
	}
	sendMessage(h, WM_COMMAND, asServices, 0)
	if app.serviceHwnd == 0 || !app.literalInputs[item(app.serviceHwnd, svcKey)] {
		t.Fatal("missing protected key entry")
	}
	showText(app.serviceHwnd, svcKey, "native-test-fixture")
	if err = app.saveServices(app.serviceHwnd); err != nil {
		t.Fatal(err)
	}
	if key, err := unprotectKey(store.Get().ProtectedKey); err != nil || key != "native-test-fixture" {
		t.Fatal("configuration round trip", err)
	}
	sendMessage(h, WM_COMMAND, asOffice, 0)
	if app.officeHwnd == 0 {
		t.Fatal("missing office window")
	}
	showText(app.officeHwnd, ofTitle, "Lớp GIS")
	showText(app.officeHwnd, ofWeeks, "12")
	event, err := officeEvent(app.officeHwnd)
	if err != nil || !strings.Contains(string(event), "COUNT=12") {
		t.Fatal("weekly event", err)
	}
	for _, hwnd := range []uintptr{app.officeHwnd, app.serviceHwnd, h} {
		procDestroyWindow.Call(hwnd)
	}
}
