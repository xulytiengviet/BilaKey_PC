package core

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

const (
	MethodCVNSS    = "CVNSS4.0"
	MethodVNITelex = "VNI/Telex"
	MethodTelex    = "Telex" // legacy configuration alias
	MethodVNI      = "VNI"   // legacy configuration alias
	MethodAuto     = "Tự động"
	MethodPlain    = "Không dấu"
)

type Options struct {
	OldToneStyle        bool
	FreeToneMarking     bool
	SpellCheck          bool
	AutoRestoreWrongKey bool
}
type Engine struct {
	Method  string
	Options Options
}

func NormalizeMethod(method string) string {
	switch strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(method), " ", "")) {
	case "VNI/TELEX", "TELEX/VNI", "VNI", "TELEX", "VNITELEX", "TELEXVNI", "VNI-TELEX":
		return MethodVNITelex
	case "AUTO", "TỰĐỘNG":
		return MethodAuto
	case "PLAIN", "KHÔNGDẤU":
		return MethodPlain
	default:
		return MethodCVNSS
	}
}
func New(method string, opts Options) *Engine {
	return &Engine{Method: NormalizeMethod(method), Options: opts}
}

// The Win32 hook supplies a single ASCII keystroke at a time. Pasted Unicode
// reaches this same engine through the document conversion entry point.
func (e *Engine) Transform(raw string) string {
	if len(raw) != utf8.RuneCountInString(raw) {
		return norm.NFC.String(raw)
	}
	var out string
	switch NormalizeMethod(e.Method) {
	case MethodPlain:
		return raw
	case MethodAuto:
		return e.auto(raw)
	case MethodVNITelex:
		out = transformVNITelex(raw, e.Options.OldToneStyle)
	default:
		out = DecodeCVNSS(raw)
	}
	if e.Options.SpellCheck && e.Options.AutoRestoreWrongKey && out != raw && !IsLikelyVietnameseSyllable(out) {
		return raw
	}
	return out
}

func (e *Engine) auto(raw string) string {
	if raw == "" || len(raw) > 32 || mixedCaseIdentifier(raw) {
		return raw
	}
	// Two distinct adjacent tone digits indicate an identifier such as A123.
	// VNI shape+tone pairs (61, 75) and doubling to escape remain available.
	for i := 1; i < len(raw); i++ {
		if raw[i] >= '0' && raw[i] <= '5' && raw[i-1] >= '0' && raw[i-1] <= '5' && raw[i] != raw[i-1] {
			return raw
		}
	}
	typed := transformVNITelex(raw, e.Options.OldToneStyle)
	if typed != raw && IsLikelyVietnameseSyllable(typed) {
		return typed
	}
	if IsLikelyVietnameseSyllable(raw) {
		return raw
	}
	_, rime := splitCodeWord(strings.ToLower(raw), cvnssToCQN)
	if _, known := cvnssToCQN[rime]; known {
		if word := DecodeCVNSS(raw); IsLikelyVietnameseSyllable(word) {
			return word
		}
	}
	return raw
}

func mixedCaseIdentifier(word string) bool {
	first := true
	upper, lower := false, false
	for _, r := range word {
		if !first && unicode.IsUpper(r) {
			upper = true
		}
		if unicode.IsLower(r) {
			lower = true
		}
		first = false
	}
	return upper && lower
}

// Alternatives keeps the displayed choice first and includes the literal input
// in mixed mode. Ambiguity across input conventions is resolved by the writer.
func (e *Engine) Alternatives(raw string) []string {
	if e.Method == MethodCVNSS {
		return CVNSSCandidates(raw)
	}
	if e.Method != MethodAuto || raw == "" {
		return nil
	}
	choices := []string{e.Transform(raw)}
	_, rime := splitCodeWord(strings.ToLower(raw), cvnssToCQN)
	if _, ok := cvnssToCQN[rime]; ok {
		for _, word := range CVNSSCandidates(raw) {
			if !containsString(choices, word) && IsLikelyVietnameseSyllable(word) {
				choices = append(choices, word)
			}
		}
	}
	if !containsString(choices, raw) {
		choices = append(choices, raw)
	}
	return choices
}
