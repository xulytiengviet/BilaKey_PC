package core

import (
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Match protected spans before individual words so a URL, address or identifier
// cannot be partially rewritten by a syllable converter.
var spans = regexp.MustCompile(`(?i:https?://|www\.)[^\s<>]+|[\pL\pM0-9._%+\-]+@[\pL0-9.\-]+\.[\pL]{2,}|[\pL\pM0-9_]+`)

func mapWords(input string, convert func(string) string) string {
	return spans.ReplaceAllStringFunc(norm.NFC.String(input), func(s string) string {
		if strings.ContainsAny(s, "_:@./") || mixedCaseIdentifier(s) {
			return s
		}
		return convert(s)
	})
}

func (e *Engine) TransformText(input string) string { return mapWords(input, e.Transform) }

// EncodeText renders canonical input sequences for the requested keyboard.
// Normalized Unicode is the interchange format between input and output.
func EncodeText(input, target string) string {
	return mapWords(input, func(s string) string {
		switch target {
		case MethodCVNSS:
			return encodeCVNSS(s)
		case MethodVNI, MethodTelex:
			return encodeKeyboard(s, target)
		default:
			return s
		}
	})
}

func encodeCVNSS(word string) string {
	lower := strings.ToLower(word)
	initial, rime := "", lower
	for _, p := range validInitials {
		if strings.HasPrefix(lower, p) {
			initial, rime = p, lower[len(p):]
			break
		}
	}
	if initial == "gi" && rime != "a" {
		if _, ok := cqnRimeCodes["i"+rime]; ok {
			rime = "i" + rime
		}
	}
	if initial == "qu" && firstBaseVowel(rime) == 'y' {
		rime = "u" + rime
	}
	if initial == "g" && firstBaseVowel(rime) == 'i' {
		initial = "gi"
	}
	code, ok := cqnRimeCodes[rime]
	if !ok {
		if !IsLikelyVietnameseSyllable(word) {
			return word
		}
		code = rime // Forward oracle retains an unlisted rime after mapping its onset.
	}
	return applyWordCase(word, cqnOnsetCodes[initial]+code)
}

func encodeKeyboard(word, method string) string {
	if !IsLikelyVietnameseSyllable(word) {
		return word
	}
	telex := method == MethodTelex
	var b strings.Builder
	mark := toneNone
	lower := []rune(strings.ToLower(word))
	for i, ch := range lower {
		if t := toneOf(ch); t != toneNone {
			mark = t
		}
		base := unicode.ToLower(plainVowel(ch))
		// A single final w/7 shapes both vowels of the ươ cluster.
		if base == 'ư' && i+1 < len(lower) && plainVowel(lower[i+1]) == 'ơ' {
			b.WriteByte('u')
			continue
		}
		var keys string
		switch base {
		case 'â':
			if telex {
				keys = "aa"
			} else {
				keys = "a6"
			}
		case 'ă':
			if telex {
				keys = "aw"
			} else {
				keys = "a8"
			}
		case 'ê':
			if telex {
				keys = "ee"
			} else {
				keys = "e6"
			}
		case 'ô':
			if telex {
				keys = "oo"
			} else {
				keys = "o6"
			}
		case 'ơ':
			if telex {
				keys = "ow"
			} else {
				keys = "o7"
			}
		case 'ư':
			if telex {
				keys = "uw"
			} else {
				keys = "u7"
			}
		case 'đ':
			if telex {
				keys = "dd"
			} else {
				keys = "d9"
			}
		default:
			b.WriteRune(base)
			continue
		}
		b.WriteString(keys)
	}
	if mark != toneNone {
		controls := " 21345"
		if telex {
			controls = " fsrxj"
		}
		b.WriteByte(controls[mark])
	}
	return applyWordCase(word, b.String())
}
