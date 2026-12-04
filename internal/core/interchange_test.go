package core

import "testing"

func TestInterchange(t *testing.T) {
	e := New(MethodAuto, Options{SpellCheck: true, AutoRestoreWrongKey: true})
	input := "Tieengs, viet65\tqyl tizb d9oongf! Vie\u0323\u0302t; A123 user_7 https://x.vn/qyl mail+qyl@ví.vn"
	want := "Tiếng, việt\tquỳ tiếng đồng! Việt; A123 user_7 https://x.vn/qyl mail+qyl@ví.vn"
	if got := e.TransformText(input); got != want {
		t.Errorf("auto: %q", got)
	}
	if got := New(MethodVNITelex, Options{}).TransformText("tieng61 2026"); got != "tiếng 2026" {
		t.Fatal(got)
	}
	choices := e.Alternatives("ses")
	if !containsString(choices, "sé") || !containsString(choices, "sẽ") || !containsString(choices, "ses") {
		t.Fatal(choices)
	}
	for _, tc := range []struct{ qn, cv string }{{"Tiếng Việt", "Tizb Vidf"}, {"quỳ", "qyl"}, {"yêu", "iwy"}, {"tôi", "toiy"}, {"nghiêng", "wizy"}} {
		if got := EncodeText(tc.qn, MethodCVNSS); got != tc.cv {
			t.Errorf("%s -> %s; want %s", tc.qn, got, tc.cv)
		}
	}
	qn := "Tiếng Việt, đường trường đồng quê, gìn giữ!"
	for _, format := range []string{MethodVNI, MethodTelex} {
		keys := EncodeText(qn, format)
		decoded := New(MethodVNITelex, Options{}).TransformText(keys)
		if decoded != qn {
			t.Errorf("%s: %s -> %s", format, keys, decoded)
		}
	}
}
