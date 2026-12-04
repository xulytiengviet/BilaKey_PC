//go:build windows

package win

import (
	"encoding/base64"
	"errors"
	"golang.org/x/sys/windows"
	"runtime"
	"unsafe"
)

func protectKey(key string) (string, error) {
	if key == "" {
		return "", errors.New("Khóa API trống.")
	}
	data := []byte(key)
	in := windows.DataBlob{Size: uint32(len(data)), Data: &data[0]}
	var out windows.DataBlob
	err := windows.CryptProtectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out)
	runtime.KeepAlive(data)
	clear(data)
	if err != nil {
		return "", err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	return base64.StdEncoding.EncodeToString(unsafe.Slice(out.Data, out.Size)), nil
}
func unprotectKey(cipher string) (string, error) {
	if cipher == "" {
		return "", nil
	}
	data, err := base64.StdEncoding.DecodeString(cipher)
	if err != nil || len(data) == 0 {
		return "", errors.New("Khóa đã lưu không hợp lệ. Hãy nhập lại khóa DeepSeek.")
	}
	in := windows.DataBlob{Size: uint32(len(data)), Data: &data[0]}
	var out windows.DataBlob
	err = windows.CryptUnprotectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out)
	runtime.KeepAlive(data)
	if err != nil {
		return "", errors.New("Tài khoản Windows hiện tại không mở được khóa. Hãy lưu lại khóa API.")
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	plain := unsafe.Slice(out.Data, out.Size)
	defer clear(plain)
	return string(plain), nil
}
