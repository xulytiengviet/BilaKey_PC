package office

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/mail"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

func MailDraft(to, subject, body string) (string, error) {
	if strings.ContainsAny(to+subject, "\r\n\x00") {
		return "", errors.New("Người nhận và tiêu đề phải nằm trên một dòng.")
	}
	a, err := mail.ParseAddress(strings.TrimSpace(to))
	if err != nil {
		return "", errors.New("Nhập một địa chỉ email hợp lệ.")
	}
	// Encode addr-spec reserved characters and query values per RFC 6068.
	part := func(s string) string { return strings.ReplaceAll(url.QueryEscape(s), "+", "%20") }
	addr := strings.ReplaceAll(part(a.Address), "%40", "@")
	body = strings.ReplaceAll(strings.ReplaceAll(body, "\r\n", "\n"), "\r", "\n")
	return "mailto:" + addr + "?subject=" + part(norm.NFC.String(subject)) + "&body=" + part(strings.ReplaceAll(norm.NFC.String(body), "\n", "\r\n")), nil
}

type Event struct {
	Title, Location, Description string
	Start, End                   time.Time
	Weeks                        int
}

func (e Event) Calendar(now time.Time) ([]byte, error) {
	if strings.TrimSpace(e.Title) == "" || !e.End.After(e.Start) || e.Start.IsZero() || e.Weeks < 1 || e.Weeks > 520 {
		return nil, errors.New("Cần tiêu đề, giờ kết thúc sau giờ bắt đầu và số tuần từ 1 đến 520.")
	}
	var uid [16]byte
	if _, err := rand.Read(uid[:]); err != nil {
		return nil, err
	}
	escape := func(s string) string {
		s = strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
		return strings.NewReplacer("\\", "\\\\", "\n", "\\n", ",", "\\,", ";", "\\;").Replace(norm.NFC.String(s))
	}
	// Floating local times preserve the wall-clock hour of a weekly class.
	const wall = "20060102T150405"
	lines := []string{"BEGIN:VCALENDAR", "VERSION:2.0", "PRODID:-//BilaKey PC//Office//VI", "CALSCALE:GREGORIAN", "BEGIN:VEVENT", "UID:" + hex.EncodeToString(uid[:]) + "@bilakey", "DTSTAMP:" + now.UTC().Format("20060102T150405Z"), "DTSTART:" + e.Start.Format(wall), "DTEND:" + e.End.Format(wall), "SUMMARY:" + escape(e.Title), "LOCATION:" + escape(e.Location), "DESCRIPTION:" + escape(e.Description)}
	if e.Weeks > 1 {
		lines = append(lines, fmt.Sprintf("RRULE:FREQ=WEEKLY;COUNT=%d", e.Weeks))
	}
	lines = append(lines, "END:VEVENT", "END:VCALENDAR")
	var result strings.Builder
	for _, line := range lines {
		n := 0
		for _, r := range line {
			if n+utf8.RuneLen(r) > 75 {
				result.WriteString("\r\n ")
				n = 1
			}
			result.WriteRune(r)
			n += utf8.RuneLen(r)
		}
		result.WriteString("\r\n")
	}
	return []byte(result.String()), nil
}
