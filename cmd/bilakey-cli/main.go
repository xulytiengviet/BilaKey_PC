package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"github.com/xulytiengviet/BilaKey_PC/internal/restore"
	"golang.org/x/text/unicode/norm"
	"os"
	"strings"

	"github.com/xulytiengviet/BilaKey_PC/internal/core"
)

func main() {
	method := flag.String("method", "cvnss", "cvnss, vni-telex, auto, plain hoặc unicode")
	target := flag.String("to", "unicode", "unicode, telex, vni hoặc cvnss")
	inspect := flag.Bool("inspect", false, "in chi tiết candidate graph CVNSS dạng JSON")
	audit := flag.Bool("audit", false, "in audit lõi CVNSS dạng JSON")
	text := flag.Bool("text", false, "chuyển toàn bộ văn bản, giữ nguyên nội dung hỗn hợp")
	flag.Parse()

	if *audit {
		writeJSON(core.AuditCVNSS())
		return
	}
	input := strings.Join(flag.Args(), " ")
	if input == "" {
		fmt.Fprintln(os.Stderr, "usage: bilakey-cli [-method cvnss|vni-telex|auto|plain|unicode] [-to unicode|telex|vni|cvnss] [-text|-inspect|-audit] <input>")
		os.Exit(2)
	}
	if *inspect {
		writeJSON(core.InspectCVNSS(input))
		return
	}
	var result string
	switch strings.ToLower(strings.TrimSpace(*method)) {
	case "plain":
		m, err := restore.Load()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		result = m.Restore(input).Text
	case "unicode":
		result = norm.NFC.String(input)
	case "vni-telex", "vni/telex", "telex/vni", "vni", "telex", "cvnss", "cvnss4.0", "auto":
		e := core.New(*method, core.Options{SpellCheck: true, AutoRestoreWrongKey: true})
		if *text {
			result = e.TransformText(input)
		} else {
			result = e.Transform(input)
		}
	default:
		fmt.Fprintln(os.Stderr, "Kiểu nhập không hợp lệ:", *method)
		os.Exit(2)
	}
	targets := map[string]string{"unicode": "Unicode", "telex": core.MethodTelex, "vni": core.MethodVNI, "cvnss": core.MethodCVNSS}
	out, ok := targets[strings.ToLower(*target)]
	if !ok {
		fmt.Fprintln(os.Stderr, "Định dạng xuất không hợp lệ:", *target)
		os.Exit(2)
	}
	fmt.Println(core.EncodeText(result, out))
}

func writeJSON(value any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(value); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
