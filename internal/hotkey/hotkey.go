package hotkey

type Action uint8

const (
	None Action = iota
	ToggleVietnamese
	SelectCVNSS
	SelectVNITelex
	CycleCandidate
	SelectAuto
	SelectPlain
	OpenAssistant
)

// Resolve keeps all global shortcuts behind Ctrl+Shift and never steals
// Ctrl+Tab, Alt combinations, or Windows-key combinations from applications.
func Resolve(vk uint32, ctrl, shift, alt, win bool) Action {
	if !ctrl || !shift || alt || win {
		return None
	}
	switch vk {
	case 0x20:
		return ToggleVietnamese
	case '1':
		return SelectCVNSS
	case '2':
		return SelectVNITelex
	case '3':
		return SelectAuto
	case '4':
		return SelectPlain
	case '5':
		return OpenAssistant
	case '0':
		return CycleCandidate
	default:
		return None
	}
}
