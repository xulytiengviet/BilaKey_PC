package office

import (
	"net/url"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestMail(t *testing.T) {
	s, err := MailDraft("to+tag@example.org", "Họp & dạy", "Dòng 1\nA+B")
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(s)
	if err != nil || u.Scheme != "mailto" || u.Query().Get("subject") != "Họp & dạy" || u.Query().Get("body") != "Dòng 1\r\nA+B" {
		t.Fatal(s, err)
	}
	for _, a := range []string{"bad", "a@example.org\r\nBcc:x@y.z"} {
		if _, err := MailDraft(a, "họp", ""); err == nil {
			t.Fatal(a)
		}
	}
}
func TestWeeklyEvent(t *testing.T) {
	start := time.Date(2026, 12, 7, 8, 0, 0, 0, time.FixedZone("VN", 7*3600))
	e := Event{Title: strings.Repeat("Tiếng Việt, ", 12), Start: start, End: start.Add(time.Hour), Description: "A;\nB", Weeks: 12}
	data, err := e.Calendar(start)
	if err != nil {
		t.Fatal(err)
	}
	s := string(data)
	for _, needle := range []string{"DTSTART:20261207T080000", "DTSTAMP:20261207T010000Z", "RRULE:FREQ=WEEKLY;COUNT=12", "DESCRIPTION:A\\;\\nB", "END:VCALENDAR\r\n"} {
		if !strings.Contains(s, needle) {
			t.Error(needle)
		}
	}
	for _, line := range strings.Split(s, "\r\n") {
		if len(line) > 75 || !utf8.ValidString(line) {
			t.Fatal(line)
		}
	}
	e.Weeks = 1
	d, _ := e.Calendar(start)
	if strings.Contains(string(d), "RRULE") {
		t.Fatal("single event repeats")
	}
	e.End = e.Start
	if _, err := e.Calendar(start); err == nil {
		t.Fatal("invalid end accepted")
	}
}
